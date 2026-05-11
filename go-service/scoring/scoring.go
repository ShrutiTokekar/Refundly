package scoring

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/ShrutiTokekar/refundly/db"
)

type Signals struct {
	ReturnCount30Days   int
	PurchaseCount30Days int
	TotalReturnCount    int
	TotalPurchaseCount  int
	DaysSincePurchase   int
	PurchaseAmount      float64
	AccountAgeDays      int
	PrevFlaggedReturns  int
}

func FetchSignals(ctx context.Context, userID, purchaseID int, amount float64) (*Signals, error) {
	signals := &Signals{PurchaseAmount: amount}

	type result struct {
		key string
		val int
		err error
	}

	ch := make(chan result, 6)

	go func() {
		var count int
		err := db.DB.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM return_requests 
			WHERE user_id = $1 AND requested_at > NOW() - INTERVAL '30 days'
		`, userID).Scan(&count)
		ch <- result{"returns30", count, err}
	}()

	go func() {
		var count int
		err := db.DB.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM purchases 
			WHERE user_id = $1 AND purchased_at > NOW() - INTERVAL '30 days'
		`, userID).Scan(&count)
		ch <- result{"purchases30", count, err}
	}()

	go func() {
		var count int
		err := db.DB.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM return_requests WHERE user_id = $1
		`, userID).Scan(&count)
		ch <- result{"totalReturns", count, err}
	}()

	go func() {
		var count int
		err := db.DB.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM purchases WHERE user_id = $1
		`, userID).Scan(&count)
		ch <- result{"totalPurchases", count, err}
	}()

	go func() {
		var purchasedAt time.Time
		err := db.DB.QueryRowContext(ctx, `
			SELECT purchased_at FROM purchases WHERE id = $1
		`, purchaseID).Scan(&purchasedAt)
		days := 0
		if err == nil {
			days = int(time.Since(purchasedAt).Hours() / 24)
		}
		ch <- result{"daysSince", days, err}
	}()

	go func() {
		var accountAge int
		err := db.DB.QueryRowContext(ctx, `
			SELECT account_age FROM users WHERE id = $1
		`, userID).Scan(&accountAge)
		ch <- result{"accountAge", accountAge, err}
	}()

	for i := 0; i < 6; i++ {
		r := <-ch
		if r.err != nil && r.err != sql.ErrNoRows {
			return nil, fmt.Errorf("signal fetch error [%s]: %w", r.key, r.err)
		}
		switch r.key {
		case "returns30":
			signals.ReturnCount30Days = r.val
		case "purchases30":
			signals.PurchaseCount30Days = r.val
		case "totalReturns":
			signals.TotalReturnCount = r.val
		case "totalPurchases":
			signals.TotalPurchaseCount = r.val
		case "daysSince":
			signals.DaysSincePurchase = r.val
		case "accountAge":
			signals.AccountAgeDays = r.val
		}
	}

	err := db.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM return_requests
		WHERE user_id = $1 AND decision = 'flagged'
	`, userID).Scan(&signals.PrevFlaggedReturns)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	return signals, nil
}

func Calculate(s *Signals) (score int, reason string) {
	score = 0

	if s.PurchaseCount30Days > 0 {
		ratio30 := float64(s.ReturnCount30Days) / float64(s.PurchaseCount30Days)
		if ratio30 > 0.75 {
			score += 30
			reason = "High return-to-purchase ratio in last 30 days"
		} else if ratio30 > 0.5 {
			score += 15
		}
	}

	if s.TotalPurchaseCount > 0 {
		lifetimeRatio := float64(s.TotalReturnCount) / float64(s.TotalPurchaseCount)
		if lifetimeRatio > 0.6 {
			score += 20
			if reason == "" {
				reason = "Unusually high lifetime return rate"
			}
		} else if lifetimeRatio > 0.4 {
			score += 10
		}
	}

	if s.DaysSincePurchase < 2 {
		score += 20
		if reason == "" {
			reason = "Return requested within 48 hours of purchase"
		}
	} else if s.DaysSincePurchase > 90 {
		// Very late return also suspicious
		score += 10
		if reason == "" {
			reason = "Return requested over 90 days after purchase"
		}
	}

	if s.PurchaseAmount > 500 {
		score += 15
		if reason == "" {
			reason = "High-value item return"
		}
	} else if s.PurchaseAmount > 200 {
		score += 5
	}

	if s.AccountAgeDays < 30 && s.TotalReturnCount > 0 {
		score += 20
		if reason == "" {
			reason = "New account with existing return history"
		}
	} else if s.AccountAgeDays < 90 && s.ReturnCount30Days > 1 {
		score += 10
	}

	if s.PrevFlaggedReturns > 0 {
		score += s.PrevFlaggedReturns * 10
		if reason == "" {
			reason = "User has prior flagged return history"
		}
	}

	if score > 100 {
		score = 100
	}

	if reason == "" {
		reason = "No significant fraud signals detected"
	}

	return score, reason
}

func Decide(score int) string {
	switch {
	case score >= 75:
		return "rejected"
	case score >= 45:
		return "flagged"
	default:
		return "approved"
	}
}

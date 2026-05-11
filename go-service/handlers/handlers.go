package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ShrutiTokekar/refundly/db"
	"github.com/ShrutiTokekar/refundly/models"
	"github.com/ShrutiTokekar/refundly/scoring"
	"github.com/gin-gonic/gin"
)

func ScoreReturn(c *gin.Context) {
	var req models.ScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be greater than zero"})
		return
	}
	if req.Amount > 100000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount exceeds maximum allowed value"})
		return
	}
	if req.UserID <= 0 || req.PurchaseID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user or purchase ID"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// IDOR fix: verify purchase belongs to this user
	var ownerID int
	err := db.DB.QueryRowContext(ctx,
		`SELECT user_id FROM purchases WHERE id = $1`, req.PurchaseID,
	).Scan(&ownerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Purchase not found"})
		return
	}
	if ownerID != req.UserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Purchase does not belong to this user"})
		return
	}

	// IDOR fix: verify user exists
	var exists bool
	err = db.DB.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, req.UserID,
	).Scan(&exists)
	if err != nil || !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	cacheKey := fmt.Sprintf("score:user:%d:purchase:%d", req.UserID, req.PurchaseID)
	cached, err := db.Redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var cachedResp models.ScoreResponse
		if json.Unmarshal([]byte(cached), &cachedResp) == nil {
			c.JSON(http.StatusOK, gin.H{"data": cachedResp, "cached": true})
			return
		}
	}

	signals, err := scoring.FetchSignals(ctx, req.UserID, req.PurchaseID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch signals"})
		return
	}

	fraudScore, reason := scoring.Calculate(signals)
	decision := scoring.Decide(fraudScore)

	var returnID int
	err = db.DB.QueryRowContext(ctx, `
		INSERT INTO return_requests (user_id, purchase_id, reason, fraud_score, decision)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, req.UserID, req.PurchaseID, req.Reason, fraudScore, decision).Scan(&returnID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store return request"})
		return
	}

	resp := models.ScoreResponse{
		ReturnID:   returnID,
		FraudScore: fraudScore,
		Decision:   decision,
		Reason:     reason,
	}

	if data, err := json.Marshal(resp); err == nil {
		db.Redis.Set(ctx, cacheKey, data, 10*time.Minute)
	}

	c.JSON(http.StatusCreated, gin.H{"data": resp})
}

func GetUserHistory(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	err = db.DB.QueryRowContext(ctx,
		`SELECT id, email, account_age, created_at FROM users WHERE id = $1`, userID,
	).Scan(&user.ID, &user.Email, &user.AccountAge, &user.CreatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	rows, err := db.DB.QueryContext(ctx, `
		SELECT id, user_id, purchase_id, reason, fraud_score, decision, requested_at, resolved_at
		FROM return_requests
		WHERE user_id = $1
		ORDER BY requested_at DESC
		LIMIT 100
	`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history"})
		return
	}
	defer rows.Close()

	var returns []models.ReturnRequest
	flaggedCount := 0
	for rows.Next() {
		var r models.ReturnRequest
		rows.Scan(&r.ID, &r.UserID, &r.PurchaseID, &r.Reason,
			&r.FraudScore, &r.Decision, &r.RequestedAt, &r.ResolvedAt)
		if r.Decision == "flagged" || r.Decision == "rejected" {
			flaggedCount++
		}
		returns = append(returns, r)
	}

	var totalPurchases int
	db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM purchases WHERE user_id = $1`, userID,
	).Scan(&totalPurchases)

	returnRate := 0.0
	if totalPurchases > 0 {
		returnRate = float64(len(returns)) / float64(totalPurchases) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"data": models.UserHistory{
			User:           user,
			TotalPurchases: totalPurchases,
			TotalReturns:   len(returns),
			FlaggedReturns: flaggedCount,
			ReturnRate:     returnRate,
			Returns:        returns,
		},
	})
}

func GetFlaggedReturns(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			if parsed > 0 && parsed <= 100 {
				limit = parsed
			}
		}
	}

	rows, err := db.DB.QueryContext(ctx, `
		SELECT r.id, r.user_id, u.email, r.purchase_id, r.reason,
		       r.fraud_score, r.decision, r.requested_at
		FROM return_requests r
		JOIN users u ON u.id = r.user_id
		WHERE r.decision IN ('flagged', 'rejected')
		ORDER BY r.fraud_score DESC, r.requested_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch flagged returns"})
		return
	}
	defer rows.Close()

	type FlaggedReturn struct {
		ID          int       `json:"id"`
		UserID      int       `json:"user_id"`
		UserEmail   string    `json:"user_email"`
		PurchaseID  int       `json:"purchase_id"`
		Reason      string    `json:"reason"`
		FraudScore  int       `json:"fraud_score"`
		Decision    string    `json:"decision"`
		RequestedAt time.Time `json:"requested_at"`
	}

	var results []FlaggedReturn
	for rows.Next() {
		var fr FlaggedReturn
		rows.Scan(&fr.ID, &fr.UserID, &fr.UserEmail, &fr.PurchaseID,
			&fr.Reason, &fr.FraudScore, &fr.Decision, &fr.RequestedAt)
		results = append(results, fr)
	}

	c.JSON(http.StatusOK, gin.H{"data": results, "count": len(results)})
}

func GetAnalyticsSummary(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var summary models.AnalyticsSummary
	err := db.DB.QueryRowContext(ctx, `
		SELECT
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE decision = 'flagged' OR decision = 'rejected') as flagged,
			COUNT(*) FILTER (WHERE decision = 'approved') as approved,
			COUNT(*) FILTER (WHERE decision = 'rejected') as rejected,
			COALESCE(AVG(fraud_score), 0) as avg_score
		FROM return_requests
	`).Scan(
		&summary.TotalReturns,
		&summary.FlaggedCount,
		&summary.ApprovedCount,
		&summary.RejectedCount,
		&summary.AvgFraudScore,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch summary"})
		return
	}

	if summary.TotalReturns > 0 {
		summary.FraudRate = float64(summary.FlaggedCount) / float64(summary.TotalReturns) * 100
	}

	c.JSON(http.StatusOK, gin.H{"data": summary})
}

func ApproveReturn(c *gin.Context) {
	updateReturnDecision(c, "approved")
}

func RejectReturn(c *gin.Context) {
	updateReturnDecision(c, "rejected")
}

func updateReturnDecision(c *gin.Context, decision string) {
	returnID, err := strconv.Atoi(c.Param("id"))
	if err != nil || returnID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid return ID"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// IDOR fix: verify return exists and check current state
	var currentDecision string
	err = db.DB.QueryRowContext(ctx,
		`SELECT decision FROM return_requests WHERE id = $1`, returnID,
	).Scan(&currentDecision)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Return request not found"})
		return
	}

	if currentDecision == "approved" || currentDecision == "rejected" {
		c.JSON(http.StatusConflict, gin.H{
			"error": fmt.Sprintf("Return has already been %s", currentDecision),
		})
		return
	}

	_, err = db.DB.ExecContext(ctx, `
		UPDATE return_requests
		SET decision = $1, resolved_at = NOW()
		WHERE id = $2
	`, decision, returnID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update decision"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Return %s successfully", decision),
	})
}

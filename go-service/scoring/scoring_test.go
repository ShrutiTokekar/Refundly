package scoring

import (
	"testing"
)

func TestCalculate_LowRisk(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   0,
		PurchaseCount30Days: 5,
		TotalReturnCount:    1,
		TotalPurchaseCount:  10,
		DaysSincePurchase:   14,
		PurchaseAmount:      49.99,
		AccountAgeDays:      365,
		PrevFlaggedReturns:  0,
	}

	score, reason := Calculate(signals)

	if score > 20 {
		t.Errorf("Expected low risk score under 20, got %d", score)
	}
	if reason == "" {
		t.Error("Expected a reason, got empty string")
	}
}

func TestCalculate_HighReturnRatio(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   4,
		PurchaseCount30Days: 5,
		TotalReturnCount:    8,
		TotalPurchaseCount:  10,
		DaysSincePurchase:   14,
		PurchaseAmount:      99.99,
		AccountAgeDays:      200,
		PrevFlaggedReturns:  0,
	}

	score, _ := Calculate(signals)

	if score < 45 {
		t.Errorf("Expected high ratio to produce score over 45, got %d", score)
	}
}

func TestCalculate_QuickReturn(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   1,
		PurchaseCount30Days: 5,
		TotalReturnCount:    1,
		TotalPurchaseCount:  5,
		DaysSincePurchase:   1, // returned within 24hrs
		PurchaseAmount:      99.99,
		AccountAgeDays:      300,
		PrevFlaggedReturns:  0,
	}

	score, reason := Calculate(signals)

	if score < 20 {
		t.Errorf("Expected quick return to add at least 20 points, got %d", score)
	}
	if reason != "Return requested within 48 hours of purchase" {
		t.Errorf("Expected quick return reason, got: %s", reason)
	}
}

func TestCalculate_HighValueItem(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   0,
		PurchaseCount30Days: 3,
		TotalReturnCount:    1,
		TotalPurchaseCount:  10,
		DaysSincePurchase:   10,
		PurchaseAmount:      750.00, // over $500
		AccountAgeDays:      400,
		PrevFlaggedReturns:  0,
	}

	score, _ := Calculate(signals)

	if score < 15 {
		t.Errorf("Expected high value item to add 15 points, got %d", score)
	}
}

func TestCalculate_NewAccountWithReturns(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   2,
		PurchaseCount30Days: 3,
		TotalReturnCount:    2,
		TotalPurchaseCount:  3,
		DaysSincePurchase:   5,
		PurchaseAmount:      199.99,
		AccountAgeDays:      14, // new account
		PrevFlaggedReturns:  0,
	}

	score, _ := Calculate(signals)

	if score < 20 {
		t.Errorf("Expected new account penalty of at least 20, got %d", score)
	}
}

func TestCalculate_PriorFlaggedHistory(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   1,
		PurchaseCount30Days: 5,
		TotalReturnCount:    3,
		TotalPurchaseCount:  10,
		DaysSincePurchase:   10,
		PurchaseAmount:      99.99,
		AccountAgeDays:      300,
		PrevFlaggedReturns:  3, // 3 prior flags = +30 points
	}

	score, _ := Calculate(signals)

	if score < 30 {
		t.Errorf("Expected prior flags to add at least 30 points, got %d", score)
	}
}

func TestCalculate_ScoreCapAt100(t *testing.T) {
	signals := &Signals{
		ReturnCount30Days:   10,
		PurchaseCount30Days: 10,
		TotalReturnCount:    20,
		TotalPurchaseCount:  20,
		DaysSincePurchase:   1,
		PurchaseAmount:      999.99,
		AccountAgeDays:      7,
		PrevFlaggedReturns:  5,
	}

	score, _ := Calculate(signals)

	if score > 100 {
		t.Errorf("Score should never exceed 100, got %d", score)
	}
}

func TestDecide_Thresholds(t *testing.T) {
	tests := []struct {
		score    int
		expected string
	}{
		{0, "approved"},
		{44, "approved"},
		{45, "flagged"},
		{74, "flagged"},
		{75, "rejected"},
		{100, "rejected"},
	}

	for _, tt := range tests {
		result := Decide(tt.score)
		if result != tt.expected {
			t.Errorf("Decide(%d) = %s, want %s", tt.score, result, tt.expected)
		}
	}
}

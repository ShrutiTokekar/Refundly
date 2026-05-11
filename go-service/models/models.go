package models

import "time"

type User struct {
	ID         int       `json:"id"`
	Email      string    `json:"email"`
	AccountAge int       `json:"account_age"`
	CreatedAt  time.Time `json:"created_at"`
}

type Purchase struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	ItemName    string    `json:"item_name"`
	Amount      float64   `json:"amount"`
	PurchasedAt time.Time `json:"purchased_at"`
}

type ReturnRequest struct {
	ID          int        `json:"id"`
	UserID      int        `json:"user_id"`
	PurchaseID  int        `json:"purchase_id"`
	Reason      string     `json:"reason"`
	FraudScore  int        `json:"fraud_score"`
	Decision    string     `json:"decision"`
	RequestedAt time.Time  `json:"requested_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

type ScoreRequest struct {
	UserID     int     `json:"user_id" binding:"required"`
	PurchaseID int     `json:"purchase_id" binding:"required"`
	Reason     string  `json:"reason" binding:"required"`
	Amount     float64 `json:"amount" binding:"required"`
}

type ScoreResponse struct {
	ReturnID   int    `json:"return_id"`
	FraudScore int    `json:"fraud_score"`
	Decision   string `json:"decision"`
	Reason     string `json:"reason"`
}

type UserHistory struct {
	User           User            `json:"user"`
	TotalPurchases int             `json:"total_purchases"`
	TotalReturns   int             `json:"total_returns"`
	FlaggedReturns int             `json:"flagged_returns"`
	ReturnRate     float64         `json:"return_rate"`
	Returns        []ReturnRequest `json:"returns"`
}

type AnalyticsSummary struct {
	TotalReturns  int     `json:"total_returns"`
	FlaggedCount  int     `json:"flagged_count"`
	ApprovedCount int     `json:"approved_count"`
	RejectedCount int     `json:"rejected_count"`
	AvgFraudScore float64 `json:"avg_fraud_score"`
	FraudRate     float64 `json:"fraud_rate"`
}

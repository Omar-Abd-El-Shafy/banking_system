package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Account represents a bank account
type Account struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	OwnerName string             `bson:"owner_name" json:"owner_name"`
	Balance   float64            `bson:"balance" json:"balance"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

// Transaction represents a financial transaction
type Transaction struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Type          string             `bson:"type" json:"type"` // DEPOSIT, WITHDRAW, TRANSFER
	AccountID     primitive.ObjectID `bson:"account_id" json:"account_id"`
	Amount        float64            `bson:"amount" json:"amount"`
	ToAccountID   *primitive.ObjectID `bson:"to_account_id,omitempty" json:"to_account_id,omitempty"` // For transfers
	Status        string             `bson:"status" json:"status"` // SUCCESS, FAILED
	Timestamp     time.Time          `bson:"timestamp" json:"timestamp"`
	BalanceAfter  float64            `bson:"balance_after" json:"balance_after"`
}

// Transaction types
const (
	TransactionTypeDeposit  = "DEPOSIT"
	TransactionTypeWithdraw = "WITHDRAW"
	TransactionTypeTransfer = "TRANSFER"
)

// Transaction status
const (
	TransactionStatusSuccess = "SUCCESS"
	TransactionStatusFailed  = "FAILED"
)
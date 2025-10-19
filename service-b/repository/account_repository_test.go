package repository

import (
	"context"
	"testing"

	"github.com/omarabdelshafy/banking-microservices/service-b/models"
)

func setupTestRepository(t *testing.T) *AccountRepository {
	mongoClient, err := NewMongoClient("mongodb://localhost:27017", "banking_test")
	if err != nil {
		t.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	return NewAccountRepository(mongoClient.DB)
}

func TestCreateAccount(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Test creating an account
	account, err := repo.CreateAccount(ctx, "John Doe", 1000.50)
	if err != nil {
		t.Fatalf("Failed to create account: %v", err)
	}

	// Verify account was created
	if account.OwnerName != "John Doe" {
		t.Errorf("Expected owner 'John Doe', got '%s'", account.OwnerName)
	}

	if account.Balance != 1000.50 {
		t.Errorf("Expected balance 1000.50, got %.2f", account.Balance)
	}

	if account.ID.IsZero() {
		t.Error("Account ID should not be empty")
	}

	t.Logf("✅ Account created with ID: %s", account.ID.Hex())
}

func TestGetAccount(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Create an account first
	createdAccount, err := repo.CreateAccount(ctx, "Jane Smith", 2000.00)
	if err != nil {
		t.Fatalf("Failed to create account: %v", err)
	}

	// Retrieve the account
	retrievedAccount, err := repo.GetAccount(ctx, createdAccount.ID.Hex())
	if err != nil {
		t.Fatalf("Failed to get account: %v", err)
	}

	// Verify
	if retrievedAccount.OwnerName != "Jane Smith" {
		t.Errorf("Expected owner 'Jane Smith', got '%s'", retrievedAccount.OwnerName)
	}

	t.Logf("✅ Successfully retrieved account: %s", retrievedAccount.ID.Hex())
}

func TestUpdateBalance(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Create account
	account, _ := repo.CreateAccount(ctx, "Bob Test", 1000.00)

	// Update balance
	err := repo.UpdateBalance(ctx, account.ID.Hex(), 1500.00)
	if err != nil {
		t.Fatalf("Failed to update balance: %v", err)
	}

	// Verify update
	updated, _ := repo.GetAccount(ctx, account.ID.Hex())
	if updated.Balance != 1500.00 {
		t.Errorf("Expected balance 1500.00, got %.2f", updated.Balance)
	}

	t.Logf("✅ Balance updated successfully")
}

func TestCreateTransaction(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Create account
	account, _ := repo.CreateAccount(ctx, "Transaction Test", 1000.00)

	// Create transaction
	tx := &models.Transaction{
		Type:         models.TransactionTypeDeposit,
		AccountID:    account.ID,
		Amount:       500.00,
		Status:       models.TransactionStatusSuccess,
		BalanceAfter: 1500.00,
	}

	err := repo.CreateTransaction(ctx, tx)
	if err != nil {
		t.Fatalf("Failed to create transaction: %v", err)
	}

	if tx.ID.IsZero() {
		t.Error("Transaction ID should not be empty")
	}

	t.Logf("✅ Transaction created with ID: %s", tx.ID.Hex())
}
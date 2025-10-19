package server

import (
	"context"
	"testing"

	pb "github.com/omarabdelshafy/banking-microservices/service-b/proto"
	"github.com/omarabdelshafy/banking-microservices/service-b/repository"
)

func setupTestServer(t *testing.T) *AccountServer {
	mongoClient, err := repository.NewMongoClient("mongodb://localhost:27017", "banking_test")
	if err != nil {
		t.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	repo := repository.NewAccountRepository(mongoClient.DB)
	return NewAccountServer(repo)
}

func TestCreateAccountIntegration(t *testing.T) {
	server := setupTestServer(t)
	ctx := context.Background()

	req := &pb.CreateAccountRequest{
		OwnerName:      "John Doe",
		InitialBalance: 1000.00,
	}

	resp, err := server.CreateAccount(ctx, req)
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	if resp.OwnerName != "John Doe" {
		t.Errorf("Expected owner 'John Doe', got '%s'", resp.OwnerName)
	}

	if resp.Balance != 1000.00 {
		t.Errorf("Expected balance 1000.00, got %.2f", resp.Balance)
	}

	if resp.AccountId == "" {
		t.Error("Account ID should not be empty")
	}

	t.Logf("✅ Account created with ID: %s", resp.AccountId)
}

func TestDepositIntegration(t *testing.T) {
	server := setupTestServer(t)
	ctx := context.Background()

	// Create account first
	createResp, _ := server.CreateAccount(ctx, &pb.CreateAccountRequest{
		OwnerName:      "Test User",
		InitialBalance: 1000.00,
	})

	// Deposit
	depositReq := &pb.DepositRequest{
		AccountId: createResp.AccountId,
		Amount:    500.00,
	}

	depositResp, err := server.Deposit(ctx, depositReq)
	if err != nil {
		t.Fatalf("Deposit failed: %v", err)
	}

	if depositResp.NewBalance != 1500.00 {
		t.Errorf("Expected balance 1500.00, got %.2f", depositResp.NewBalance)
	}

	t.Logf("✅ Deposit successful, new balance: %.2f", depositResp.NewBalance)
}

func TestWithdrawIntegration(t *testing.T) {
	server := setupTestServer(t)
	ctx := context.Background()

	// Create account
	createResp, _ := server.CreateAccount(ctx, &pb.CreateAccountRequest{
		OwnerName:      "Test User",
		InitialBalance: 1000.00,
	})

	// Withdraw
	withdrawReq := &pb.WithdrawRequest{
		AccountId: createResp.AccountId,
		Amount:    300.00,
	}

	withdrawResp, err := server.Withdraw(ctx, withdrawReq)
	if err != nil {
		t.Fatalf("Withdraw failed: %v", err)
	}

	if withdrawResp.NewBalance != 700.00 {
		t.Errorf("Expected balance 700.00, got %.2f", withdrawResp.NewBalance)
	}

	t.Logf("✅ Withdrawal successful, new balance: %.2f", withdrawResp.NewBalance)
}

func TestWithdrawInsufficientBalance(t *testing.T) {
	server := setupTestServer(t)
	ctx := context.Background()

	// Create account with small balance
	createResp, _ := server.CreateAccount(ctx, &pb.CreateAccountRequest{
		OwnerName:      "Poor User",
		InitialBalance: 100.00,
	})

	// Try to withdraw more than balance
	withdrawReq := &pb.WithdrawRequest{
		AccountId: createResp.AccountId,
		Amount:    500.00,
	}

	_, err := server.Withdraw(ctx, withdrawReq)
	if err == nil {
		t.Error("Expected error for insufficient balance, got nil")
	}

	t.Logf("✅ Correctly rejected withdrawal with insufficient balance")
}

func TestTransferIntegration(t *testing.T) {
	server := setupTestServer(t)
	ctx := context.Background()

	// Create two accounts
	account1, _ := server.CreateAccount(ctx, &pb.CreateAccountRequest{
		OwnerName:      "Alice",
		InitialBalance: 1000.00,
	})

	account2, _ := server.CreateAccount(ctx, &pb.CreateAccountRequest{
		OwnerName:      "Bob",
		InitialBalance: 500.00,
	})

	// Transfer from Alice to Bob
	transferReq := &pb.TransferRequest{
		FromAccountId: account1.AccountId,
		ToAccountId:   account2.AccountId,
		Amount:        300.00,
	}

	transferResp, err := server.Transfer(ctx, transferReq)
	if err != nil {
		t.Fatalf("Transfer failed: %v", err)
	}

	if transferResp.Amount != 300.00 {
		t.Errorf("Expected transfer amount 300.00, got %.2f", transferResp.Amount)
	}

	// Verify balances
	alice, _ := server.GetAccount(ctx, &pb.GetAccountRequest{AccountId: account1.AccountId})
	bob, _ := server.GetAccount(ctx, &pb.GetAccountRequest{AccountId: account2.AccountId})

	if alice.Balance != 700.00 {
		t.Errorf("Expected Alice's balance 700.00, got %.2f", alice.Balance)
	}

	if bob.Balance != 800.00 {
		t.Errorf("Expected Bob's balance 800.00, got %.2f", bob.Balance)
	}

	t.Logf("✅ Transfer successful - Alice: %.2f, Bob: %.2f", alice.Balance, bob.Balance)
}
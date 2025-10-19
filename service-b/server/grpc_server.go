package server

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/omarabdelshafy/banking-microservices/service-b/models"
	pb "github.com/omarabdelshafy/banking-microservices/service-b/proto"
	"github.com/omarabdelshafy/banking-microservices/service-b/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AccountServer implements the gRPC AccountService with real database
type AccountServer struct {
	pb.UnimplementedAccountServiceServer
	repo *repository.AccountRepository
}

// NewAccountServer creates a new instance with repository
func NewAccountServer(repo *repository.AccountRepository) *AccountServer {
	return &AccountServer{
		repo: repo,
	}
}

// CreateAccount - REAL implementation with MongoDB
func (s *AccountServer) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountResponse, error) {
	log.Printf("📝 CreateAccount called - Owner: %s, Initial Balance: %.2f", req.OwnerName, req.InitialBalance)

	// Validate input
	if req.OwnerName == "" {
		return nil, errors.New("owner name is required")
	}
	if req.InitialBalance < 0 {
		return nil, errors.New("initial balance cannot be negative")
	}

	// Create account in database
	account, err := s.repo.CreateAccount(ctx, req.OwnerName, req.InitialBalance)
	if err != nil {
		log.Printf("❌ Failed to create account: %v", err)
		return nil, fmt.Errorf("failed to create account: %v", err)
	}

	// Create initial transaction if balance > 0
	if req.InitialBalance > 0 {
		tx := &models.Transaction{
			Type:         models.TransactionTypeDeposit,
			AccountID:    account.ID,
			Amount:       req.InitialBalance,
			Status:       models.TransactionStatusSuccess,
			BalanceAfter: req.InitialBalance,
		}
		if err := s.repo.CreateTransaction(ctx, tx); err != nil {
			log.Printf("⚠️ Failed to create initial transaction: %v", err)
		}
	}

	log.Printf("✅ Account created - ID: %s", account.ID.Hex())

	// Return response
	response := &pb.CreateAccountResponse{
		AccountId:  account.ID.Hex(),
		OwnerName:  account.OwnerName,
		Balance:    account.Balance,
		CreatedAt:  account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	return response, nil
}

// GetAccount - REAL implementation
func (s *AccountServer) GetAccount(ctx context.Context, req *pb.GetAccountRequest) (*pb.GetAccountResponse, error) {
	log.Printf("🔍 GetAccount called - Account ID: %s", req.AccountId)

	// Get account from database
	account, err := s.repo.GetAccount(ctx, req.AccountId)
	if err != nil {
		log.Printf("❌ Failed to get account: %v", err)
		return nil, fmt.Errorf("account not found: %v", err)
	}

	response := &pb.GetAccountResponse{
		AccountId:  account.ID.Hex(),
		OwnerName:  account.OwnerName,
		Balance:    account.Balance,
		CreatedAt:  account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	log.Printf("✅ Account found - Owner: %s, Balance: %.2f", account.OwnerName, account.Balance)
	return response, nil
}

// Deposit - REAL implementation
func (s *AccountServer) Deposit(ctx context.Context, req *pb.DepositRequest) (*pb.DepositResponse, error) {
	log.Printf("💰 Deposit called - Account: %s, Amount: %.2f", req.AccountId, req.Amount)

	// Validate
	if req.Amount <= 0 {
		return nil, errors.New("deposit amount must be positive")
	}

	// Get current account
	account, err := s.repo.GetAccount(ctx, req.AccountId)
	if err != nil {
		return nil, fmt.Errorf("account not found: %v", err)
	}

	// Calculate new balance
	newBalance := account.Balance + req.Amount

	// Update balance
	err = s.repo.UpdateBalance(ctx, req.AccountId, newBalance)
	if err != nil {
		log.Printf("❌ Failed to update balance: %v", err)
		return nil, fmt.Errorf("failed to deposit: %v", err)
	}

	// Create transaction record
	objID, _ := primitive.ObjectIDFromHex(req.AccountId)
	tx := &models.Transaction{
		Type:         models.TransactionTypeDeposit,
		AccountID:    objID,
		Amount:       req.Amount,
		Status:       models.TransactionStatusSuccess,
		BalanceAfter: newBalance,
	}
	
	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		log.Printf("⚠️ Failed to create transaction record: %v", err)
	}

	log.Printf("✅ Deposit successful - New Balance: %.2f", newBalance)

	response := &pb.DepositResponse{
		AccountId:     req.AccountId,
		NewBalance:    newBalance,
		TransactionId: tx.ID.Hex(),
	}

	return response, nil
}

// Withdraw - REAL implementation
func (s *AccountServer) Withdraw(ctx context.Context, req *pb.WithdrawRequest) (*pb.WithdrawResponse, error) {
	log.Printf("💸 Withdraw called - Account: %s, Amount: %.2f", req.AccountId, req.Amount)

	// Validate
	if req.Amount <= 0 {
		return nil, errors.New("withdrawal amount must be positive")
	}

	// Get current account
	account, err := s.repo.GetAccount(ctx, req.AccountId)
	if err != nil {
		return nil, fmt.Errorf("account not found: %v", err)
	}

	// Check sufficient balance
	if account.Balance < req.Amount {
		return nil, errors.New("insufficient balance")
	}

	// Calculate new balance
	newBalance := account.Balance - req.Amount

	// Update balance
	err = s.repo.UpdateBalance(ctx, req.AccountId, newBalance)
	if err != nil {
		log.Printf("❌ Failed to update balance: %v", err)
		return nil, fmt.Errorf("failed to withdraw: %v", err)
	}

	// Create transaction record
	objID, _ := primitive.ObjectIDFromHex(req.AccountId)
	tx := &models.Transaction{
		Type:         models.TransactionTypeWithdraw,
		AccountID:    objID,
		Amount:       req.Amount,
		Status:       models.TransactionStatusSuccess,
		BalanceAfter: newBalance,
	}
	
	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		log.Printf("⚠️ Failed to create transaction record: %v", err)
	}

	log.Printf("✅ Withdrawal successful - New Balance: %.2f", newBalance)

	response := &pb.WithdrawResponse{
		AccountId:     req.AccountId,
		NewBalance:    newBalance,
		TransactionId: tx.ID.Hex(),
	}

	return response, nil
}

// Transfer - REAL implementation
func (s *AccountServer) Transfer(ctx context.Context, req *pb.TransferRequest) (*pb.TransferResponse, error) {
	log.Printf("🔄 Transfer called - From: %s, To: %s, Amount: %.2f",
		req.FromAccountId, req.ToAccountId, req.Amount)

	// Validate
	if req.Amount <= 0 {
		return nil, errors.New("transfer amount must be positive")
	}

	if req.FromAccountId == req.ToAccountId {
		return nil, errors.New("cannot transfer to the same account")
	}

	// Get both accounts
	fromAccount, err := s.repo.GetAccount(ctx, req.FromAccountId)
	if err != nil {
		return nil, fmt.Errorf("source account not found: %v", err)
	}

	toAccount, err := s.repo.GetAccount(ctx, req.ToAccountId)
	if err != nil {
		return nil, fmt.Errorf("destination account not found: %v", err)
	}

	// Check sufficient balance
	if fromAccount.Balance < req.Amount {
		return nil, errors.New("insufficient balance in source account")
	}

	// Calculate new balances
	newFromBalance := fromAccount.Balance - req.Amount
	newToBalance := toAccount.Balance + req.Amount

	// Update both accounts
	err = s.repo.UpdateBalance(ctx, req.FromAccountId, newFromBalance)
	if err != nil {
		return nil, fmt.Errorf("failed to update source account: %v", err)
	}

	err = s.repo.UpdateBalance(ctx, req.ToAccountId, newToBalance)
	if err != nil {
		// Rollback first update (simplified, in production use transactions)
		s.repo.UpdateBalance(ctx, req.FromAccountId, fromAccount.Balance)
		return nil, fmt.Errorf("failed to update destination account: %v", err)
	}

	// Create transaction records for both accounts
	fromObjID, _ := primitive.ObjectIDFromHex(req.FromAccountId)
	toObjID, _ := primitive.ObjectIDFromHex(req.ToAccountId)

	txFrom := &models.Transaction{
		Type:         models.TransactionTypeTransfer,
		AccountID:    fromObjID,
		Amount:       req.Amount,
		ToAccountID:  &toObjID,
		Status:       models.TransactionStatusSuccess,
		BalanceAfter: newFromBalance,
	}
	s.repo.CreateTransaction(ctx, txFrom)

	txTo := &models.Transaction{
		Type:         models.TransactionTypeTransfer,
		AccountID:    toObjID,
		Amount:       req.Amount,
		Status:       models.TransactionStatusSuccess,
		BalanceAfter: newToBalance,
	}
	s.repo.CreateTransaction(ctx, txTo)

	log.Printf("✅ Transfer successful")

	response := &pb.TransferResponse{
		FromAccountId: req.FromAccountId,
		ToAccountId:   req.ToAccountId,
		Amount:        req.Amount,
		TransactionId: txFrom.ID.Hex(),
	}

	return response, nil
}
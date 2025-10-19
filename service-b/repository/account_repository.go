package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/omarabdelshafy/banking-microservices/service-b/models"
)

// AccountRepository handles database operations for accounts
type AccountRepository struct {
	accountsCollection     *mongo.Collection
	transactionsCollection *mongo.Collection
}

// NewAccountRepository creates a new repository
func NewAccountRepository(db *mongo.Database) *AccountRepository {
	return &AccountRepository{
		accountsCollection:     db.Collection("accounts"),
		transactionsCollection: db.Collection("transactions"),
	}
}

// CreateAccount creates a new account in the database
func (r *AccountRepository) CreateAccount(ctx context.Context, ownerName string, initialBalance float64) (*models.Account, error) {
	account := &models.Account{
		ID:        primitive.NewObjectID(),
		OwnerName: ownerName,
		Balance:   initialBalance,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := r.accountsCollection.InsertOne(ctx, account)
	if err != nil {
		return nil, err
	}

	return account, nil
}

// GetAccount retrieves an account by ID
func (r *AccountRepository) GetAccount(ctx context.Context, accountID string) (*models.Account, error) {
	objID, err := primitive.ObjectIDFromHex(accountID)
	if err != nil {
		return nil, errors.New("invalid account ID")
	}

	var account models.Account
	err = r.accountsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&account)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("account not found")
		}
		return nil, err
	}

	return &account, nil
}

// UpdateBalance updates an account's balance
func (r *AccountRepository) UpdateBalance(ctx context.Context, accountID string, newBalance float64) error {
	objID, err := primitive.ObjectIDFromHex(accountID)
	if err != nil {
		return errors.New("invalid account ID")
	}

	update := bson.M{
		"$set": bson.M{
			"balance":    newBalance,
			"updated_at": time.Now(),
		},
	}

	result, err := r.accountsCollection.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("account not found")
	}

	return nil
}

// CreateTransaction records a transaction
func (r *AccountRepository) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	tx.ID = primitive.NewObjectID()
	tx.Timestamp = time.Now()

	_, err := r.transactionsCollection.InsertOne(ctx, tx)
	return err
}
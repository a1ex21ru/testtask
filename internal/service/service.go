package service

import (
	"context"
	"errors"
	"testtask/internal/models"

	"github.com/google/uuid"
)

type Store interface {
	Create(ctx context.Context, wallet models.Wallet) error
	Update(ctx context.Context, wallet models.Wallet) error
	GetByID(ctx context.Context, uuid uuid.UUID) (*models.Wallet, error)
}

type WalletService struct {
	repo Store
}

func NewService(repo Store) *WalletService {
	return &WalletService{
		repo: repo,
	}
}

func (ws *WalletService) Create(ctx context.Context, wallet *models.Wallet) error {
	walletID := uuid.New()
	wallet.ID = &walletID

	err := ws.repo.Create(ctx, *wallet)
	if err != nil {
		return err
	}

	return nil
}

func (ws *WalletService) Update(ctx context.Context, wallet *models.Wallet) error {

	err := ws.repo.Update(ctx, *wallet)
	if err != nil {
		return err
	}
	return nil
}

func (ws *WalletService) GetByID(ctx context.Context, uuid uuid.UUID) (*models.Wallet, error) {
	return ws.repo.GetByID(ctx, uuid)
}

func (ws *WalletService) Validate(wallet models.Wallet) error {

	if wallet.OperationType != "DEPOSIT" && wallet.OperationType != "WITHDRAW" {
		return errors.New("incorrect type of operation")
	}

	if wallet.Amount < 0 {
		return errors.New("amount cannot be negative")
	}

	return nil
}

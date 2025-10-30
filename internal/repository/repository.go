package repository

import (
	"TzGolangJune/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate mockgen -source=repository.go -destination=mocks/mock.go

type Repository interface {
	CreateOperation(wallet *models.Wallet, operation *models.WalletOperation) error
	GetBalance(id string) (*models.Wallet, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r repository) CreateOperation(wallet *models.Wallet, operation *models.WalletOperation) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			FirstOrCreate(wallet, models.Wallet{Id: wallet.Id}).Error; err != nil {
			return err
		}

		switch operation.OperationType {
		case "DEPOSIT":
			wallet.Balance += operation.Amount
		case "WITHDRAW":
			wallet.Balance -= operation.Amount
		}

		return tx.Save(wallet).Error
	})
}

func (r repository) GetBalance(id string) (*models.Wallet, error) {
	var wallet models.Wallet
	err := r.db.First(&wallet, "id = ?", id).Error
	return &wallet, err
}

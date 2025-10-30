package service

import (
	"TzGolangJune/internal/models"
	"TzGolangJune/internal/repository"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

//go:generate mockgen -source=service.go -destination=mocks/mock.go

type Service interface {
	CreateOperation(operation *models.WalletOperation) error
	GetBalance(id string) (float64, error)
}

type service struct {
	repos repository.Repository
}

func NewService(repos repository.Repository) Service {
	return &service{repos: repos}
}

func (s *service) CreateOperation(operation *models.WalletOperation) error {
	operation.OperationType = strings.ToUpper(operation.OperationType)

	if operation.Amount <= 0 {
		return fmt.Errorf("Поле Amount должно быть больше 0")
	}

	if operation.OperationType != "DEPOSIT" && operation.OperationType != "WITHDRAW" {
		return fmt.Errorf("Неверный тип операции")
	}

	// получаем текущий кошелёк
	wallet, err := s.repos.GetBalance(operation.ValletId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			wallet = &models.Wallet{Id: operation.ValletId, Balance: 0}
		} else {
			return err
		}
	}

	if operation.OperationType == "WITHDRAW" && wallet.Balance < operation.Amount {
		return fmt.Errorf("Недостаточно средств на балансе")
	}

	return s.repos.CreateOperation(wallet, operation)
}

func (s *service) GetBalance(id string) (float64, error) {
	wallet, err := s.repos.GetBalance(id)
	if err != nil {
		return 0, err
	}
	return wallet.Balance, nil
}

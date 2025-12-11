package service

import (
	"third_homework/source/domain"
)

type Storage interface {
	GetBalance(userID string) (*domain.Balance, error)
	UpdateBalance(userID string, amount float64) error
	CreateBalance(userID string, initialAmount float64) error
	UserExists(userID string) bool
}

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{storage: storage}
}

func (s *Service) Deposit(userID string, amount float64) (*domain.Balance, error) {
	if amount <= 0 {
		return nil, domain.ErrorNegativeAmount
	}

	if !s.storage.UserExists(userID) {
		err := s.storage.CreateBalance(userID, amount)
		if err != nil {
			return nil, err
		}
	}

	balance, err := s.storage.GetBalance(userID)
	if err != nil {
		return nil, err
	}

	newAmount := balance.Amount + amount
	err = s.storage.UpdateBalance(userID, newAmount)
	if err != nil {
		return nil, err
	}

	return &domain.Balance{UserID: userID, Amount: newAmount}, nil
}

func (s *Service) Transfer(fromUserID, toUserID string, amount float64) error {
	if amount <= 0 {
		return domain.ErrorNegativeAmount
	}

	if fromUserID == toUserID {
		return domain.ErrorSelfTransfer
	}

	if !s.storage.UserExists(fromUserID) {
		return domain.ErrorUserNotFound
	}

	fromBalance, err := s.storage.GetBalance(fromUserID)
	if err != nil {
		return err
	}

	if fromBalance.Amount < amount {
		return domain.ErrorInsufficientFunds
	}

	if !s.storage.UserExists(toUserID) {
		err := s.storage.CreateBalance(toUserID, 0)
		if err != nil {
			return err
		}
	}

	toBalance, err := s.storage.GetBalance(toUserID)
	if err != nil {
		return err
	}

	err = s.storage.UpdateBalance(fromUserID, fromBalance.Amount-amount)
	if err != nil {
		return err
	}

	err = s.storage.UpdateBalance(toUserID, toBalance.Amount+amount)
	if err != nil {
		s.storage.UpdateBalance(fromUserID, fromBalance.Amount)
		return err
	}

	err = s.storage.UpdateBalance(fromUserID, fromBalance.Amount-amount)
	if err != nil {
		s.storage.UpdateBalance(toUserID, toBalance.Amount+amount)
		return err
	}

	return nil
}

func (s *Service) GetBalance(userID string) (*domain.Balance, error) {
	return s.storage.GetBalance(userID)
}

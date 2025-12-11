package storage

import (
	"sync"
	"third_homework/source/domain"
)

type Storage struct {
	balances map[string]*domain.Balance
	mu       sync.RWMutex
}

func NewStorage() *Storage {
	return &Storage{
		balances: make(map[string]*domain.Balance),
	}
}

func (r *Storage) GetBalance(userID string) (*domain.Balance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.balances[userID]
	if !exists {
		return nil, domain.ErrorUserNotFound
	}

	return &domain.Balance{
		UserID: r.balances[userID].UserID,
		Amount: r.balances[userID].Amount,
	}, nil
}

func (r *Storage) UpdateBalance(userID string, amount float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.balances[userID]
	if !exists {
		return domain.ErrorUserNotFound
	}

	r.balances[userID] = &domain.Balance{
		UserID: userID,
		Amount: amount,
	}

	return nil
}

func (r *Storage) CreateBalance(userID string, initialAmount float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.balances[userID]
	if exists {
		return domain.ErrorUserAlreadyExists
	}

	r.balances[userID] = &domain.Balance{
		UserID: userID,
		Amount: initialAmount,
	}

	return nil
}

func (r *Storage) UserExists(userID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.balances[userID]
	return exists
}

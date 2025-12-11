package domain

import (
	"errors"
)

var (
	ErrorInsufficientFunds = errors.New("insufficient funds")
	ErrorSelfTransfer      = errors.New("cannot transfer to yourself")
	ErrorNegativeAmount    = errors.New("amount must be positive")
	ErrorUserNotFound      = errors.New("user not found")
	ErrorUserAlreadyExists = errors.New("user already exists")
)

type Balance struct {
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
}

type Transaction struct {
	ID         string  `json:"id"`
	FromUserID string  `json:"from_user_id,omitempty"`
	ToUserID   string  `json:"to_user_id,omitempty"`
	Amount     float64 `json:"amount"`
	Type       string  `json:"type"`
}

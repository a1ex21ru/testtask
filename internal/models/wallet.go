package models

import (
	"github.com/google/uuid"
)

type Wallet struct {
	ID            *uuid.UUID `json:"wallet_id,omitempty" db:"wallet_id"`
	Amount        float64    `json:"amount" db:"amount"`
	OperationType string     `json:"operation_type" db:"operation_type"`
}

package contracts

import "github.com/google/uuid"

type Payable interface {
	GetPayableID() uuid.UUID
	GetPayableType() string
	GetAmount() int64
	GetCurrency() string
	GetPayerEmail() string
	GetPayerName() string
	GetPayableMetadata() map[string]any
}

type PayoutRecipient struct {
	Name          string
	AccountNumber string
	BankCode      string
	Currency      string
	RecipientCode string
}

type Disbursable interface {
	GetDisbursableID() uuid.UUID
	GetDisbursableType() string
	GetAmount() int64
	GetCurrency() string
	GetRecipient() PayoutRecipient
	GetNarration() string
	GetDisbursableMetadata() map[string]any
}

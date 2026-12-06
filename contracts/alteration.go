package contracts

import (
	"context"

	"github.com/google/uuid"
)

type AlterationType string

const (
	AlterationTax       AlterationType = "tax"
	AlterationPromotion AlterationType = "promotion"
	AlterationDelivery  AlterationType = "delivery"
	AlterationFee       AlterationType = "fee"
)

type AlterationItem struct {
	Type        AlterationType
	Title       string
	Description string
	Amount      int64
	IsIncluded  bool
	SourceType  string
	SourceID    uuid.UUID
}

type Alterable interface {
	GetAlterableID() uuid.UUID
	GetAlterableType() string
	GetSubtotal() int64
	GetCurrency() string
	GetAlterations() []AlterationItem
	AddAlteration(item AlterationItem)
	RecalculateTotal() int64
}

type Alterer interface {
	Name() string
	Apply(ctx context.Context, target Alterable) error
}

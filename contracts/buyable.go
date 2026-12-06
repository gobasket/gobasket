package contracts

import "github.com/google/uuid"

type FulfillmentType string

const (
	FulfillmentPhysical     FulfillmentType = "physical"
	FulfillmentVirtual      FulfillmentType = "virtual"
	FulfillmentDownloadable FulfillmentType = "downloadable"
	FulfillmentAPI          FulfillmentType = "api"
)

type Buyable interface {
	GetID() uuid.UUID
	GetBuyableType() string
	GetName() string
	GetSKU() string
	GetPrice() int64
	GetCurrency() string
	FulfillmentType() FulfillmentType
	RequiresShipping() bool
	IsDigital() bool
}

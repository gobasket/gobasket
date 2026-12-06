package contracts

import (
	"context"
	"net/http"
	"time"
)

type InitOptions struct {
	Reference   string
	CallbackURL string
	ExpiresIn   time.Duration
}

type VirtualAccountDetails struct {
	AccountNumber string
	AccountName   string
	BankName      string
	BankCode      string
	ExpiresAt     *time.Time
}

type InitResult struct {
	Reference        string
	AuthorizationURL string
	VirtualAccount   *VirtualAccountDetails
	RawPayload       map[string]any
}

type TransactionStatus struct {
	Reference  string
	Status     string
	Amount     int64
	Currency   string
	PaidAt     *time.Time
	RawPayload map[string]any
}

type WebhookEvent struct {
	EventType  string
	Reference  string
	Status     string
	Amount     int64
	RawPayload map[string]any
}

type ResolvedAccount struct {
	AccountNumber string
	AccountName   string
	BankCode      string
}

type DisbursementResult struct {
	Reference  string
	Status     string
	RawPayload map[string]any
}

type PaymentGateway interface {
	Name() string
	Initialize(ctx context.Context, target Payable, opts InitOptions) (*InitResult, error)
	Verify(ctx context.Context, reference string) (*TransactionStatus, error)
	VerifyWebhook(headers http.Header, rawBody []byte, secret string) (*WebhookEvent, error)
}

type DisbursementGateway interface {
	ResolveAccount(ctx context.Context, accountNumber, bankCode string) (*ResolvedAccount, error)
	CreateRecipient(ctx context.Context, recipient PayoutRecipient) (string, error)
	Disburse(ctx context.Context, target Disbursable, reference string) (*DisbursementResult, error)
	VerifyDisbursement(ctx context.Context, reference string) (*DisbursementResult, error)
}

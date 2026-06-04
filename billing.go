package billing

import "github.com/itsmelaxman/go-billing/internal/api"

type BillingHandler = api.BillingHandler

func NewBillingHandler() *api.BillingHandler {
	return api.NewBillingHandler()
}

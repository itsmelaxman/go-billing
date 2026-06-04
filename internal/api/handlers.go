package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/itsmelaxman/go-billing/internal/models"
	"github.com/itsmelaxman/go-billing/internal/store"
)

type BillingHandler struct {
	customers     *store.CustomerStore
	plans         *store.PlanStore
	subscriptions *store.SubscriptionStore
	invoices      *store.InvoiceStore
	payments      *store.PaymentStore
	refunds       *store.RefundStore
}

func NewBillingHandler() *BillingHandler {
	return &BillingHandler{
		customers:     store.NewCustomerStore(),
		plans:         store.NewPlanStore(),
		subscriptions: store.NewSubscriptionStore(),
		invoices:      store.NewInvoiceStore(),
		payments:      store.NewPaymentStore(),
		refunds:       store.NewRefundStore(),
	}
}

func (h *BillingHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /customers", h.listCustomers)
	mux.HandleFunc("POST /customers", h.createCustomer)
	mux.HandleFunc("GET /customers/{id}", h.getCustomer)
	mux.HandleFunc("PUT /customers/{id}", h.updateCustomer)
	mux.HandleFunc("DELETE /customers/{id}", h.deleteCustomer)

	mux.HandleFunc("GET /plans", h.listPlans)
	mux.HandleFunc("POST /plans", h.createPlan)
	mux.HandleFunc("GET /plans/{id}", h.getPlan)
	mux.HandleFunc("PUT /plans/{id}", h.updatePlan)
	mux.HandleFunc("DELETE /plans/{id}", h.deletePlan)

	mux.HandleFunc("GET /subscriptions", h.listSubscriptions)
	mux.HandleFunc("POST /subscriptions", h.createSubscription)
	mux.HandleFunc("GET /subscriptions/{id}", h.getSubscription)
	mux.HandleFunc("PUT /subscriptions/{id}", h.updateSubscription)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.deleteSubscription)

	mux.HandleFunc("GET /invoices", h.listInvoices)
	mux.HandleFunc("POST /invoices", h.createInvoice)
	mux.HandleFunc("GET /invoices/{id}", h.getInvoice)
	mux.HandleFunc("PUT /invoices/{id}", h.updateInvoice)
	mux.HandleFunc("DELETE /invoices/{id}", h.deleteInvoice)

	mux.HandleFunc("GET /payments", h.listPayments)
	mux.HandleFunc("POST /payments", h.createPayment)
	mux.HandleFunc("GET /payments/{id}", h.getPayment)
	mux.HandleFunc("PUT /payments/{id}", h.updatePayment)
	mux.HandleFunc("DELETE /payments/{id}", h.deletePayment)

	mux.HandleFunc("GET /refunds", h.listRefunds)
	mux.HandleFunc("POST /refunds", h.createRefund)
	mux.HandleFunc("GET /refunds/{id}", h.getRefund)
	mux.HandleFunc("PUT /refunds/{id}", h.updateRefund)
	mux.HandleFunc("DELETE /refunds/{id}", h.deleteRefund)
}

func (h *BillingHandler) respondJSON(w http.ResponseWriter, r *http.Request, status int, v interface{}) {
	resp := models.APIResponse{
		Status:    "success",
		Message:   http.StatusText(status),
		Data:      v,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func (h *BillingHandler) respondError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	resp := models.APIResponse{
		Status:    "error",
		Message:   msg,
		Data:      nil,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func (h *BillingHandler) decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func (h *BillingHandler) pathValue(param, label string) (string, error) {
	if param == "" {
		return "", &Error{Status: http.StatusBadRequest, Message: label + " is required"}
	}
	return param, nil
}

type Error struct {
	Status  int    `json:"-"`
	Message string `json:"error"`
}

func (e *Error) Error() string { return e.Message }

// CUSTOMERS

func (h *BillingHandler) listCustomers(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, h.customers.List(r.Context()))
}

func (h *BillingHandler) createCustomer(w http.ResponseWriter, r *http.Request) {
	var c models.Customer
	if err := h.decodeJSON(r, &c); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.customers.Create(r.Context(), c)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, r, http.StatusCreated, created)
}

func (h *BillingHandler) getCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "customer id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	c, ok := h.customers.Get(r.Context(), id)
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "customer not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, c)
}

func (h *BillingHandler) updateCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "customer id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	var c models.Customer
	if err := h.decodeJSON(r, &c); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, ok, err := h.customers.Update(r.Context(), id, c)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "customer not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, updated)
}

func (h *BillingHandler) deleteCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "customer id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	if !h.customers.Delete(r.Context(), id) {
		h.respondError(w, r, http.StatusNotFound, "customer not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, map[string]string{"id": id})
}

// PLANS

func (h *BillingHandler) listPlans(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, h.plans.List(r.Context()))
}

func (h *BillingHandler) createPlan(w http.ResponseWriter, r *http.Request) {
	var p models.Plan
	if err := h.decodeJSON(r, &p); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.plans.Create(r.Context(), p)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, r, http.StatusCreated, created)
}

func (h *BillingHandler) getPlan(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "plan id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	p, ok := h.plans.Get(r.Context(), id)
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "plan not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, p)
}

func (h *BillingHandler) updatePlan(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "plan id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	var p models.Plan
	if err := h.decodeJSON(r, &p); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, ok, err := h.plans.Update(r.Context(), id, p)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "plan not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, updated)
}

func (h *BillingHandler) deletePlan(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "plan id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	if !h.plans.Delete(r.Context(), id) {
		h.respondError(w, r, http.StatusNotFound, "plan not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, map[string]string{"id": id})
}

// SUBSCRIPTIONS

func (h *BillingHandler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, h.subscriptions.List(r.Context()))
}

func (h *BillingHandler) createSubscription(w http.ResponseWriter, r *http.Request) {
	var s models.Subscription
	if err := h.decodeJSON(r, &s); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.subscriptions.Create(r.Context(), s)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, r, http.StatusCreated, created)
}

func (h *BillingHandler) getSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "subscription id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	s, ok := h.subscriptions.Get(r.Context(), id)
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "subscription not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, s)
}

func (h *BillingHandler) updateSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "subscription id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	var s models.Subscription
	if err := h.decodeJSON(r, &s); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, ok, err := h.subscriptions.Update(r.Context(), id, s)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "subscription not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, updated)
}

func (h *BillingHandler) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "subscription id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	if !h.subscriptions.Delete(r.Context(), id) {
		h.respondError(w, r, http.StatusNotFound, "subscription not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, map[string]string{"id": id})
}

// INVOICES

func (h *BillingHandler) listInvoices(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, h.invoices.List(r.Context()))
}

func (h *BillingHandler) createInvoice(w http.ResponseWriter, r *http.Request) {
	var inv models.Invoice
	if err := h.decodeJSON(r, &inv); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.invoices.Create(r.Context(), inv)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, r, http.StatusCreated, created)
}

func (h *BillingHandler) getInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "invoice id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	inv, ok := h.invoices.Get(r.Context(), id)
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "invoice not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, inv)
}

func (h *BillingHandler) updateInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "invoice id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	var inv models.Invoice
	if err := h.decodeJSON(r, &inv); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, ok, err := h.invoices.Update(r.Context(), id, inv)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "invoice not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, updated)
}

func (h *BillingHandler) deleteInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "invoice id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	if !h.invoices.Delete(r.Context(), id) {
		h.respondError(w, r, http.StatusNotFound, "invoice not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, map[string]string{"id": id})
}

// PAYMENTS

func (h *BillingHandler) listPayments(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, h.payments.List(r.Context()))
}

func (h *BillingHandler) createPayment(w http.ResponseWriter, r *http.Request) {
	var p models.Payment
	if err := h.decodeJSON(r, &p); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.payments.Create(r.Context(), p)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, r, http.StatusCreated, created)
}

func (h *BillingHandler) getPayment(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "payment id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	p, ok := h.payments.Get(r.Context(), id)
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "payment not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, p)
}

func (h *BillingHandler) updatePayment(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "payment id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	var p models.Payment
	if err := h.decodeJSON(r, &p); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, ok, err := h.payments.Update(r.Context(), id, p)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "payment not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, updated)
}

func (h *BillingHandler) deletePayment(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "payment id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	if !h.payments.Delete(r.Context(), id) {
		h.respondError(w, r, http.StatusNotFound, "payment not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, map[string]string{"id": id})
}

// REFUNDS

func (h *BillingHandler) listRefunds(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, h.refunds.List(r.Context()))
}

func (h *BillingHandler) createRefund(w http.ResponseWriter, r *http.Request) {
	var ref models.Refund
	if err := h.decodeJSON(r, &ref); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.refunds.Create(r.Context(), ref)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, r, http.StatusCreated, created)
}

func (h *BillingHandler) getRefund(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "refund id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	ref, ok := h.refunds.Get(r.Context(), id)
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "refund not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, ref)
}

func (h *BillingHandler) updateRefund(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "refund id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	var ref models.Refund
	if err := h.decodeJSON(r, &ref); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, ok, err := h.refunds.Update(r.Context(), id, ref)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		h.respondError(w, r, http.StatusNotFound, "refund not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, updated)
}

func (h *BillingHandler) deleteRefund(w http.ResponseWriter, r *http.Request) {
	id, err := h.pathValue(r.PathValue("id"), "refund id")
	if err != nil {
		h.respondError(w, r, err.(*Error).Status, err.Error())
		return
	}
	if !h.refunds.Delete(r.Context(), id) {
		h.respondError(w, r, http.StatusNotFound, "refund not found")
		return
	}
	h.respondJSON(w, r, http.StatusOK, map[string]string{"id": id})
}

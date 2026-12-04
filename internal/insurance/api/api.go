// Package api serves the read-only insurance JSON API.
package api

import (
	"net/http"
	"time"

	httpapi "github.com/tiagorocha94/household-webapp/internal/api"
	"github.com/tiagorocha94/household-webapp/internal/insurance"
	"github.com/tiagorocha94/household-webapp/internal/insurance/service"
	"github.com/tiagorocha94/household-webapp/internal/money"
	"github.com/tiagorocha94/household-webapp/internal/month"
)

// Handler serves the read-only insurance JSON API. It parses requests and
// calls the service layer; HTTP status mapping is done by the server adapter.
type Handler struct {
	service *service.Service
}

type apiPolicy struct {
	ID               int64       `json:"id"`
	Name             string      `json:"name"`
	Kind             string      `json:"kind"`
	Insurer          string      `json:"insurer"`
	PolicyNumber     string      `json:"policyNumber"`
	StartMonth       string      `json:"startMonth"`
	EndMonth         *string     `json:"endMonth"`
	Credit           *string     `json:"credit"`
	Status           string      `json:"status"`
	Notes            string      `json:"notes"`
	PaymentCount     int         `json:"paymentCount"`
	TotalPaidCents   money.Cents `json:"totalPaidCents"`
	LastPaymentMonth *string     `json:"lastPaymentMonth"`
}

type apiPayment struct {
	ID          int64       `json:"id"`
	Month       string      `json:"month"`
	AmountCents money.Cents `json:"amountCents"`
	Description string      `json:"description"`
	CreatedAt   time.Time   `json:"createdAt"`
}

// New creates an insurance Handler.
func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

// ListPolicies returns every policy, active ones first.
func (h *Handler) ListPolicies(_ *http.Request) (any, error) {
	policies, err := h.service.ListPolicies(month.Current(time.Now()))
	if err != nil {
		return nil, err
	}
	out := make([]apiPolicy, 0, len(policies))
	for _, p := range policies {
		out = append(out, toAPIPolicy(p))
	}
	return out, nil
}

// GetPolicy returns one policy with its figures.
func (h *Handler) GetPolicy(r *http.Request) (any, error) {
	id, err := httpapi.PathID(r, "insurance policy id")
	if err != nil {
		return nil, err
	}
	policy, err := h.service.GetPolicy(id, month.Current(time.Now()))
	if err != nil {
		return nil, err
	}
	return toAPIPolicy(*policy), nil
}

// ListPayments returns a policy's payments, newest first.
func (h *Handler) ListPayments(r *http.Request) (any, error) {
	id, err := httpapi.PathID(r, "insurance policy id")
	if err != nil {
		return nil, err
	}
	payments, err := h.service.ListPayments(id)
	if err != nil {
		return nil, err
	}
	out := make([]apiPayment, 0, len(payments))
	for _, p := range payments {
		out = append(out, apiPayment{
			ID: p.ID, Month: p.Month, AmountCents: p.AmountCents,
			Description: p.Description, CreatedAt: p.CreatedAt,
		})
	}
	return out, nil
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toAPIPolicy(p insurance.PolicySummary) apiPolicy {
	return apiPolicy{
		ID: p.ID, Name: p.Name, Kind: p.Kind, Insurer: p.Insurer, PolicyNumber: p.PolicyNumber,
		StartMonth: p.StartMonth, EndMonth: nullable(p.EndMonth), Credit: nullable(p.CreditName),
		Status: p.Status, Notes: p.Notes, PaymentCount: p.PaymentCount,
		TotalPaidCents: p.TotalPaidCents, LastPaymentMonth: nullable(p.LastPaymentMonth),
	}
}

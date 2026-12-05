// Package service handles insurance reads.
package service

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/tiagorocha94/household-webapp/internal/apperr"
	"github.com/tiagorocha94/household-webapp/internal/insurance"
	"github.com/tiagorocha94/household-webapp/internal/insurance/store"
	"github.com/tiagorocha94/household-webapp/internal/money"
)

// Service handles insurance policy reads.
type Service struct {
	store *store.Store
}

// New creates a Service backed by the given Store.
func New(store *store.Store) *Service {
	return &Service{store: store}
}

// ListPolicies returns every policy with its status in the given month
// (YYYY-MM): active policies first, then by name.
func (s *Service) ListPolicies(currentMonth string) ([]insurance.PolicySummary, error) {
	summaries, err := s.store.ListPolicySummaries()
	if err != nil {
		return nil, err
	}
	for i := range summaries {
		summaries[i].Status = insurance.StatusAt(summaries[i].EndMonth, currentMonth)
	}
	// The store orders by name; a stable sort keeps that within each status.
	slices.SortStableFunc(summaries, func(a, b insurance.PolicySummary) int {
		return cmp.Compare(a.Status, b.Status)
	})
	return summaries, nil
}

// GetPolicy returns one policy with its status in the given month.
func (s *Service) GetPolicy(policyID int64, currentMonth string) (*insurance.PolicySummary, error) {
	summary, err := s.store.GetPolicySummaryByID(policyID)
	if err != nil {
		return nil, err
	}
	if summary == nil {
		return nil, fmt.Errorf("get insurance policy %d: %w", policyID, apperr.ErrNotFound)
	}
	summary.Status = insurance.StatusAt(summary.EndMonth, currentMonth)
	return summary, nil
}

// ListPayments returns a policy's payments, newest first.
func (s *Service) ListPayments(policyID int64) ([]insurance.Payment, error) {
	summary, err := s.store.GetPolicySummaryByID(policyID)
	if err != nil {
		return nil, err
	}
	if summary == nil {
		return nil, fmt.Errorf("get insurance policy %d: %w", policyID, apperr.ErrNotFound)
	}
	return s.store.ListPaymentsByPolicyID(policyID)
}

// PaymentsByMonth returns what the payments of every policy add up to in each
// month, keyed by YYYY-MM.
func (s *Service) PaymentsByMonth() (map[string]money.Cents, error) {
	return s.store.PaymentsByMonth()
}

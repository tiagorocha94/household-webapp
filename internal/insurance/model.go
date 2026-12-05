// Package insurance exposes the household's insurance policies and the
// premiums paid on them through the read-only JSON API (ADR 024).
package insurance

import (
	"time"

	"github.com/tiagorocha94/household-webapp/internal/money"
)

// Policy kinds.
const (
	KindLife   = "life"
	KindHome   = "home"
	KindCar    = "car"
	KindHealth = "health"
	KindOther  = "other"
)

// Policy statuses, derived from the end month and the current month.
const (
	StatusActive = "active"
	StatusEnded  = "ended"
)

// Policy is an insurance policy of the household. It has no owner.
type Policy struct {
	ID           int64
	Name         string
	Kind         string
	Insurer      string
	PolicyNumber string
	StartMonth   string
	// EndMonth is the last month of the policy; empty when it has none.
	EndMonth string
	// CreditName names the credit that required the policy; empty when none.
	// It is a plain link: nothing checks it against the credits module.
	CreditName string
	Notes      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// PolicySummary contains a policy and figures derived from its payments.
type PolicySummary struct {
	Policy
	Status           string
	PaymentCount     int
	TotalPaidCents   money.Cents
	LastPaymentMonth string
}

// Payment is a premium paid on a policy in a month.
type Payment struct {
	ID          int64
	PolicyID    int64
	Month       string
	AmountCents money.Cents
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// StatusAt returns the status of a policy in the given month (YYYY-MM): ended
// once its end month has passed, otherwise active.
func StatusAt(endMonth, currentMonth string) string {
	if endMonth != "" && endMonth < currentMonth {
		return StatusEnded
	}
	return StatusActive
}

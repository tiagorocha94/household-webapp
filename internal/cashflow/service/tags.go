package service

import (
	"sort"

	"github.com/tiagorocha94/household-webapp/internal/cashflow"
)

// Bounds used when a period has no start or no end.
const (
	firstMonth = "0001-01"
	lastMonth  = "9999-12"
)

// ListTagTotals returns what each tag spent between two months, both included,
// the largest first. An empty from or to leaves that side open. A malformed
// month is a bad request. Tags without expenses in the period are left out.
func (s *Service) ListTagTotals(from, to string) ([]cashflow.TagTotal, error) {
	if from == "" {
		from = firstMonth
	} else if err := validateMonth(from); err != nil {
		return nil, err
	}
	if to == "" {
		to = lastMonth
	} else if err := validateMonth(to); err != nil {
		return nil, err
	}
	rows, err := s.store.ListTagCategoryTotals(from, to)
	if err != nil {
		return nil, err
	}
	return groupTagTotals(rows), nil
}

// groupTagTotals folds rows ordered by tag into one total per tag and sorts the
// tags by expense, largest first, then by name.
func groupTagTotals(rows []cashflow.TagCategoryTotal) []cashflow.TagTotal {
	var totals []cashflow.TagTotal
	for _, r := range rows {
		last := len(totals) - 1
		if last < 0 || totals[last].Tag != r.Tag {
			totals = append(totals, cashflow.TagTotal{Tag: r.Tag})
			last++
		}
		totals[last].ExpenseCents += r.TotalCents
		totals[last].MovementCount += r.MovementCount
		totals[last].Categories = append(totals[last].Categories, r)
	}
	sort.SliceStable(totals, func(i, j int) bool {
		if totals[i].ExpenseCents != totals[j].ExpenseCents {
			return totals[i].ExpenseCents > totals[j].ExpenseCents
		}
		return totals[i].Tag < totals[j].Tag
	})
	return totals
}

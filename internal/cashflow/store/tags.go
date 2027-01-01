package store

import (
	"fmt"

	"github.com/tiagorocha94/household-webapp/internal/cashflow"
)

// ListTagCategoryTotals returns the expenses of each tag and category between
// two months, both included, as YYYY-MM. Rows come ordered by tag, then the
// largest category first. Income is not counted.
func (s *Store) ListTagCategoryTotals(from, to string) ([]cashflow.TagCategoryTotal, error) {
	rows, err := s.db.Query(
		`SELECT t.tag, c.name, SUM(m.amount_cents), COUNT(*)
		 FROM cashflow_movement_tags t
		 JOIN cashflow_movements m ON m.id = t.movement_id
		 JOIN cashflow_categories c ON c.id = m.category_id
		 WHERE c.direction = ? AND m.date >= ? || '-01' AND m.date <= ? || '-31'
		 GROUP BY t.tag, c.id
		 ORDER BY t.tag ASC, SUM(m.amount_cents) DESC, c.name ASC`,
		cashflow.DirectionExpense, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("list cashflow tag totals: %w", err)
	}
	defer rows.Close()

	var totals []cashflow.TagCategoryTotal
	for rows.Next() {
		var t cashflow.TagCategoryTotal
		if err := rows.Scan(&t.Tag, &t.Category, &t.TotalCents, &t.MovementCount); err != nil {
			return nil, fmt.Errorf("scan cashflow tag total: %w", err)
		}
		totals = append(totals, t)
	}
	return totals, rows.Err()
}

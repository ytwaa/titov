package repository

import (
	"fmt"

	"expense-tracker/internal/models"
)

func (r *SQLiteRepository) StatsByCategory(userID int64, from, to string) ([]models.CategoryTotal, error) {
	rows, err := r.db.Query(`
		SELECT c.name, ROUND(SUM(e.amount), 2)
		FROM expenses e
		JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ? AND e.date >= ? AND e.date <= ?
		GROUP BY c.id, c.name
		ORDER BY SUM(e.amount) DESC, c.name`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]models.CategoryTotal, 0)
	for rows.Next() {
		var item models.CategoryTotal
		if err := rows.Scan(&item.Category, &item.Total); err != nil {
			return nil, err
		}
		stats = append(stats, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *SQLiteRepository) StatsByMonth(userID int64, year int) ([]models.MonthTotal, error) {
	from := fmt.Sprintf("%04d-01-01", year)
	to := fmt.Sprintf("%04d-12-31", year)
	rows, err := r.db.Query(`
		WITH months(month) AS (
			SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4
			UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8
			UNION ALL SELECT 9 UNION ALL SELECT 10 UNION ALL SELECT 11 UNION ALL SELECT 12
		)
		SELECT months.month, COALESCE(ROUND(SUM(e.amount), 2), 0)
		FROM months
		LEFT JOIN expenses e
			ON CAST(strftime('%m', e.date) AS INTEGER) = months.month
			AND e.user_id = ?
			AND e.date >= ?
			AND e.date <= ?
		GROUP BY months.month
		ORDER BY months.month`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]models.MonthTotal, 0, 12)
	for rows.Next() {
		var item models.MonthTotal
		if err := rows.Scan(&item.Month, &item.Total); err != nil {
			return nil, err
		}
		stats = append(stats, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return stats, nil
}

package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"expense-tracker/internal/models"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("трата не найдена")

type ExpenseFilter struct {
	CategoryID int64
	From       string
	To         string
}

type ExpenseRepository interface {
	Create(expense models.Expense) (models.Expense, error)
	GetAll(userID int64, filter ExpenseFilter) ([]models.Expense, error)
	GetByID(userID, id int64) (models.Expense, error)
	Update(expense models.Expense) error
	Delete(userID, id int64) error
	ListCategories() ([]models.Category, error)
	CategoryExists(id int64) (bool, error)
	StatsByCategory(userID int64, from, to string) ([]models.CategoryTotal, error)
	StatsByMonth(userID int64, year int) ([]models.MonthTotal, error)
}

type SQLiteRepository struct {
	db *sql.DB
}

type scanner interface {
	Scan(dest ...any) error
}

func Open(path string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("открыть базу: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return nil, closeOnErr(db, fmt.Errorf("подключиться к базе: %w", err))
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		return nil, closeOnErr(db, fmt.Errorf("включить внешние ключи: %w", err))
	}
	if err := applyMigrations(db); err != nil {
		return nil, closeOnErr(db, err)
	}
	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepository) Create(expense models.Expense) (models.Expense, error) {
	result, err := r.db.Exec(
		`INSERT INTO expenses (amount, description, date, category_id, user_id) VALUES (?, ?, ?, ?, ?)`,
		expense.Amount,
		expense.Description,
		expense.Date.Format("2006-01-02"),
		expense.CategoryID,
		expense.UserID,
	)
	if err != nil {
		return models.Expense{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return models.Expense{}, err
	}
	expense.ID = id
	return expense, nil
}

func (r *SQLiteRepository) GetAll(userID int64, filter ExpenseFilter) ([]models.Expense, error) {
	query := `
		SELECT e.id, e.amount, e.description, e.date, e.category_id, c.name
		FROM expenses e
		JOIN categories c ON c.id = e.category_id`
	conditions := []string{"e.user_id = ?"}
	args := []any{userID}
	if filter.CategoryID > 0 {
		conditions = append(conditions, "e.category_id = ?")
		args = append(args, filter.CategoryID)
	}
	if filter.From != "" {
		conditions = append(conditions, "e.date >= ?")
		args = append(args, filter.From)
	}
	if filter.To != "" {
		conditions = append(conditions, "e.date <= ?")
		args = append(args, filter.To)
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY e.date DESC, e.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	expenses := make([]models.Expense, 0)
	for rows.Next() {
		expense, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *SQLiteRepository) GetByID(userID, id int64) (models.Expense, error) {
	row := r.db.QueryRow(`
		SELECT e.id, e.amount, e.description, e.date, e.category_id, c.name
		FROM expenses e
		JOIN categories c ON c.id = e.category_id
		WHERE e.id = ? AND e.user_id = ?`, id, userID)
	expense, err := scanExpense(row)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Expense{}, ErrNotFound
	}
	if err != nil {
		return models.Expense{}, err
	}
	return expense, nil
}

func (r *SQLiteRepository) Update(expense models.Expense) error {
	if _, err := r.GetByID(expense.UserID, expense.ID); err != nil {
		return err
	}
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ? WHERE id = ? AND user_id = ?`,
		expense.Amount,
		expense.Description,
		expense.Date.Format("2006-01-02"),
		expense.CategoryID,
		expense.ID,
		expense.UserID,
	)
	return err
}

func (r *SQLiteRepository) Delete(userID, id int64) error {
	result, err := r.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLiteRepository) ListCategories() ([]models.Category, error) {
	rows, err := r.db.Query(`SELECT id, name FROM categories ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]models.Category, 0)
	for rows.Next() {
		var category models.Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *SQLiteRepository) CategoryExists(id int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM categories WHERE id = ?`, id).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func scanExpense(row scanner) (models.Expense, error) {
	var expense models.Expense
	var dateText string
	if err := row.Scan(
		&expense.ID,
		&expense.Amount,
		&expense.Description,
		&dateText,
		&expense.CategoryID,
		&expense.CategoryName,
	); err != nil {
		return models.Expense{}, err
	}
	parsed, err := time.Parse("2006-01-02", dateText)
	if err != nil {
		return models.Expense{}, fmt.Errorf("разобрать дату: %w", err)
	}
	expense.Date = parsed
	return expense, nil
}

func applyMigrations(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`); err != nil {
		return fmt.Errorf("таблица миграций: %w", err)
	}

	entries, err := os.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("каталог migrations: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		var count int
		err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, name).Scan(&count)
		if err != nil {
			return fmt.Errorf("проверка миграции %s: %w", name, err)
		}
		if count > 0 {
			continue
		}
		if err := applyOne(db, name); err != nil {
			return err
		}
	}
	return nil
}

func applyOne(db *sql.DB, name string) error {
	body, err := os.ReadFile(filepath.Join("migrations", name))
	if err != nil {
		return fmt.Errorf("чтение миграции %s: %w", name, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		err := tx.Rollback()
		if err != nil && !errors.Is(err, sql.ErrTxDone) {
			log.Printf("откат миграции %s: %v", name, err)
		}
	}()

	for _, statement := range sqlStatements(string(body)) {
		if _, err := tx.Exec(statement); err != nil {
			return fmt.Errorf("применение миграции %s: %w", name, err)
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations (name) VALUES (?)`, name); err != nil {
		return fmt.Errorf("запись миграции %s: %w", name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("завершение миграции %s: %w", name, err)
	}
	return nil
}

func sqlStatements(body string) []string {
	parts := strings.Split(body, ";")
	statements := make([]string, 0, len(parts))
	for _, part := range parts {
		statement := strings.TrimSpace(part)
		if statement == "" {
			continue
		}
		statements = append(statements, statement)
	}
	return statements
}

func closeOnErr(db *sql.DB, err error) error {
	if closeErr := db.Close(); closeErr != nil {
		return fmt.Errorf("%w (закрытие: %v)", err, closeErr)
	}
	return err
}

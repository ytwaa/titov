package handlers

import (
	"encoding/csv"
	"log"
	"net/http"
	"strconv"

	"expense-tracker/internal/repository"
)

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	expenses, err := h.repo.GetAll(userID, repository.ExpenseFilter{})
	if err != nil {
		h.fail(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="expenses.csv"`)
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		log.Printf("экспорт: %v", err)
		return
	}

	writer := csv.NewWriter(w)
	writer.Comma = ';'
	if err := writer.Write([]string{"Дата", "Категория", "Описание", "Сумма"}); err != nil {
		log.Printf("экспорт: %v", err)
		return
	}
	for _, expense := range expenses {
		record := []string{
			expense.Date.Format("2006-01-02"),
			expense.CategoryName,
			expense.Description,
			strconv.FormatFloat(expense.Amount, 'f', 2, 64),
		}
		if err := writer.Write(record); err != nil {
			log.Printf("экспорт: %v", err)
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("экспорт: %v", err)
	}
}

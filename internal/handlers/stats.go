package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"expense-tracker/internal/middleware"
)

func (h *Handler) StatsPage(w http.ResponseWriter, r *http.Request) {
	year, from, to := statsPeriod(r)
	h.render(w, r, h.stats, pageData{
		Title: "Статистика",
		From:  from,
		To:    to,
		Year:  year,
	})
}

func (h *Handler) StatsByCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := apiUserID(w, r)
	if !ok {
		return
	}
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if !validDate(from) || !validDate(to) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "укажите даты в формате ГГГГ-ММ-ДД"})
		return
	}
	stats, err := h.repo.StatsByCategory(userID, from, to)
	if err != nil {
		log.Printf("статистика по категориям: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось посчитать статистику"})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) StatsByMonth(w http.ResponseWriter, r *http.Request) {
	userID, ok := apiUserID(w, r)
	if !ok {
		return
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 2000 || year > 2100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "укажите год от 2000 до 2100"})
		return
	}
	stats, err := h.repo.StatsByMonth(userID, year)
	if err != nil {
		log.Printf("статистика по месяцам: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось посчитать статистику"})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func statsPeriod(r *http.Request) (int, string, string) {
	year := time.Now().Year()
	if raw := r.URL.Query().Get("year"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 2000 && parsed <= 2100 {
			year = parsed
		}
	}
	from := strconv.Itoa(year) + "-01-01"
	to := strconv.Itoa(year) + "-12-31"
	if raw := r.URL.Query().Get("from"); validDate(raw) {
		from = raw
	}
	if raw := r.URL.Query().Get("to"); validDate(raw) {
		to = raw
	}
	return year, from, to
}

func validDate(raw string) bool {
	_, err := time.Parse("2006-01-02", raw)
	return err == nil
}

func apiUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "нужен вход"})
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("json: %v", err)
	}
}

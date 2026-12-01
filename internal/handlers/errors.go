package handlers

import (
	"log"
	"net/http"
)

func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, h.notFound, pageData{
		Title:  "Страница не найдена",
		Status: http.StatusNotFound,
	})
}

func (h *Handler) ServerError(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, h.serverError, pageData{
		Title:  "Ошибка сервера",
		Status: http.StatusInternalServerError,
	})
}

func (h *Handler) DebugPanic(w http.ResponseWriter, r *http.Request) {
	panic("демонстрация recover")
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("ошибка: %v", err)
	h.ServerError(w, r)
}

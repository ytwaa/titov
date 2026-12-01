package handlers

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"expense-tracker/internal/middleware"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"
)

func (h *Handler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserID(r.Context()); ok {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}
	h.render(w, r, h.register, pageData{Title: "Регистрация"})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.render(w, r, h.register, pageData{
			Title:  "Регистрация",
			Status: http.StatusBadRequest,
			Error:  "Не удалось прочитать форму",
		})
		return
	}
	email, err := normalizeEmail(r.FormValue("email"))
	if err != nil {
		h.render(w, r, h.register, pageData{
			Title:  "Регистрация",
			Status: http.StatusBadRequest,
			Error:  err.Error(),
			Email:  strings.TrimSpace(r.FormValue("email")),
		})
		return
	}
	password := r.FormValue("password")
	if err := checkPassword(password, r.FormValue("password_confirm")); err != nil {
		h.render(w, r, h.register, pageData{
			Title:  "Регистрация",
			Status: http.StatusBadRequest,
			Error:  err.Error(),
			Email:  email,
		})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		h.render(w, r, h.register, pageData{
			Title:  "Регистрация",
			Status: http.StatusBadRequest,
			Error:  "Не удалось обработать пароль",
			Email:  email,
		})
		return
	}
	if _, err := h.users.CreateUser(models.User{Email: email, PasswordHash: string(hash)}); err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			h.render(w, r, h.register, pageData{
				Title:  "Регистрация",
				Status: http.StatusBadRequest,
				Error:  "Такая почта уже зарегистрирована",
				Email:  email,
			})
			return
		}
		h.ServerError(w, r)
		return
	}
	http.Redirect(w, r, "/login?registered=1", http.StatusSeeOther)
}

func (h *Handler) LoginForm(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserID(r.Context()); ok {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}
	h.render(w, r, h.login, pageData{
		Title:      "Вход",
		Registered: r.URL.Query().Get("registered") == "1",
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.render(w, r, h.login, pageData{
			Title:  "Вход",
			Status: http.StatusBadRequest,
			Error:  "Не удалось прочитать форму",
		})
		return
	}
	email, err := normalizeEmail(r.FormValue("email"))
	password := r.FormValue("password")
	if err != nil || password == "" {
		h.render(w, r, h.login, pageData{
			Title:  "Вход",
			Status: http.StatusBadRequest,
			Error:  "Введите почту и пароль",
			Email:  strings.TrimSpace(r.FormValue("email")),
		})
		return
	}
	user, err := h.users.GetUserByEmail(email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		h.ServerError(w, r)
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		h.render(w, r, h.login, pageData{
			Title:  "Вход",
			Status: http.StatusUnauthorized,
			Error:  "Неверная почта или пароль",
			Email:  email,
		})
		return
	}
	sessionID, err := middleware.NewSessionID()
	if err != nil {
		h.ServerError(w, r)
		return
	}
	expires := time.Now().Add(middleware.SessionLifetime).UTC()
	if err := h.sessions.CreateSession(models.Session{
		ID:        sessionID,
		UserID:    user.ID,
		ExpiresAt: expires,
	}); err != nil {
		h.ServerError(w, r)
		return
	}
	middleware.SetSessionCookie(w, h.sessionSecret, sessionID, expires)
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if id, ok := middleware.SessionIDFromCookie(r, h.sessionSecret); ok {
		if err := h.sessions.DeleteSession(id); err != nil {
			h.ServerError(w, r)
			return
		}
	}
	middleware.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, ".") {
		return "", inputError{msg: "Введите корректную почту"}
	}
	return email, nil
}

func checkPassword(password, confirm string) error {
	if password != confirm {
		return inputError{msg: "Пароли не совпадают"}
	}
	if len(password) < 8 {
		return inputError{msg: "Пароль должен быть не короче 8 символов"}
	}
	if len(password) > 72 {
		return inputError{msg: "Пароль должен быть не длиннее 72 символов"}
	}
	return nil
}

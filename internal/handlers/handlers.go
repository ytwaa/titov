package handlers

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"expense-tracker/internal/middleware"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"
)

type pageData struct {
	Title      string
	Expenses   []models.Expense
	Expense    models.Expense
	Categories []models.Category
	Filter     repository.ExpenseFilter
	HasFilter  bool
	Form       expenseForm
	From       string
	To         string
	Year       int
	LoggedIn   bool
	Error      string
	Email      string
	Registered bool
	Status     int
}

type expenseForm struct {
	Amount      string
	CategoryID  int64
	Description string
	Date        string
}

type inputError struct {
	msg string
}

func (e inputError) Error() string {
	return e.msg
}

type Handler struct {
	repo          repository.ExpenseRepository
	users         repository.UserRepository
	sessions      repository.SessionRepository
	sessionSecret string
	home          *template.Template
	about         *template.Template
	expenses      *template.Template
	edit          *template.Template
	deleteConfirm *template.Template
	login         *template.Template
	register      *template.Template
	stats         *template.Template
	notFound      *template.Template
	serverError   *template.Template
}

func New(repo repository.ExpenseRepository, users repository.UserRepository, sessions repository.SessionRepository, sessionSecret string) (*Handler, error) {
	home, err := parsePage("web/templates/home.html")
	if err != nil {
		return nil, err
	}
	about, err := parsePage("web/templates/about.html")
	if err != nil {
		return nil, err
	}
	expenses, err := parsePage("web/templates/expenses.html")
	if err != nil {
		return nil, err
	}
	edit, err := parsePage("web/templates/edit.html")
	if err != nil {
		return nil, err
	}
	deleteConfirm, err := parsePage("web/templates/delete.html")
	if err != nil {
		return nil, err
	}
	login, err := parsePage("web/templates/login.html")
	if err != nil {
		return nil, err
	}
	register, err := parsePage("web/templates/register.html")
	if err != nil {
		return nil, err
	}
	stats, err := parsePage("web/templates/stats.html")
	if err != nil {
		return nil, err
	}
	notFound, err := parsePage("web/templates/404.html")
	if err != nil {
		return nil, err
	}
	serverError, err := parsePage("web/templates/500.html")
	if err != nil {
		return nil, err
	}
	return &Handler{
		repo:          repo,
		users:         users,
		sessions:      sessions,
		sessionSecret: sessionSecret,
		home:          home,
		about:         about,
		expenses:      expenses,
		edit:          edit,
		deleteConfirm: deleteConfirm,
		login:         login,
		register:      register,
		stats:         stats,
		notFound:      notFound,
		serverError:   serverError,
	}, nil
}

func parsePage(page string) (*template.Template, error) {
	t, err := template.ParseFiles("web/templates/layout.html", page)
	if err != nil {
		return nil, fmt.Errorf("шаблон %s: %w", page, err)
	}
	return t, nil
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, h.home, pageData{Title: "Главная"})
}

func (h *Handler) About(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, h.about, pageData{Title: "О проекте"})
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("pong")); err != nil {
		log.Printf("не удалось записать ответ: %v", err)
	}
}

func (h *Handler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	filter := filterFromQuery(r)
	expenses, err := h.repo.GetAll(userID, filter)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	categories, ok := h.loadCategories(w, r)
	if !ok {
		return
	}
	h.render(w, r, h.expenses, pageData{
		Title:      "Траты",
		Expenses:   expenses,
		Categories: categories,
		Filter:     filter,
		HasFilter:  filter.CategoryID > 0 || filter.From != "" || filter.To != "",
	})
}

func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	expense, form, err := h.readExpenseForm(r)
	if err != nil {
		h.renderCreateError(w, r, userID, form, err)
		return
	}
	expense.UserID = userID
	saved, err := h.repo.Create(expense)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	log.Printf("добавлена трата id=%d", saved.ID)
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) EditExpense(w http.ResponseWriter, r *http.Request) {
	expense, ok := h.loadExpense(w, r)
	if !ok {
		return
	}
	categories, ok := h.loadCategories(w, r)
	if !ok {
		return
	}
	h.render(w, r, h.edit, pageData{
		Title:      "Изменить трату",
		Expense:    expense,
		Form:       expenseToForm(expense),
		Categories: categories,
	})
}

func (h *Handler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	expense, form, err := h.readExpenseForm(r)
	if err != nil {
		h.renderEditError(w, r, id, form, err)
		return
	}
	expense.ID = id
	expense.UserID = userID
	if err := h.repo.Update(expense); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.NotFound(w, r)
			return
		}
		h.fail(w, r, err)
		return
	}
	log.Printf("изменена трата id=%d", id)
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) ConfirmDelete(w http.ResponseWriter, r *http.Request) {
	expense, ok := h.loadExpense(w, r)
	if !ok {
		return
	}
	h.render(w, r, h.deleteConfirm, pageData{
		Title:   "Удалить трату",
		Expense: expense,
	})
}

func (h *Handler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.repo.Delete(userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.NotFound(w, r)
			return
		}
		h.fail(w, r, err)
		return
	}
	log.Printf("удалена трата id=%d", id)
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) loadExpense(w http.ResponseWriter, r *http.Request) (models.Expense, bool) {
	id, err := pathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return models.Expense{}, false
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return models.Expense{}, false
	}
	expense, err := h.repo.GetByID(userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		h.NotFound(w, r)
		return models.Expense{}, false
	}
	if err != nil {
		h.fail(w, r, err)
		return models.Expense{}, false
	}
	return expense, true
}

func (h *Handler) loadCategories(w http.ResponseWriter, r *http.Request) ([]models.Category, bool) {
	categories, err := h.repo.ListCategories()
	if err != nil {
		h.fail(w, r, err)
		return nil, false
	}
	return categories, true
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, tmpl *template.Template, data pageData) {
	if _, ok := middleware.UserID(r.Context()); ok {
		data.LoggedIn = true
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if data.Status != 0 {
		w.WriteHeader(data.Status)
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("ошибка шаблона: %v", err)
	}
}

func requireUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return 0, false
	}
	return id, true
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, inputError{msg: "Некорректный номер траты"}
	}
	return id, nil
}

func filterFromQuery(r *http.Request) repository.ExpenseFilter {
	query := r.URL.Query()
	var filter repository.ExpenseFilter
	if raw := query.Get("category"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err == nil && id > 0 {
			filter.CategoryID = id
		}
	}
	if raw := query.Get("from"); raw != "" {
		if _, err := time.Parse("2006-01-02", raw); err == nil {
			filter.From = raw
		}
	}
	if raw := query.Get("to"); raw != "" {
		if _, err := time.Parse("2006-01-02", raw); err == nil {
			filter.To = raw
		}
	}
	return filter
}

func (h *Handler) readExpenseForm(r *http.Request) (models.Expense, expenseForm, error) {
	if err := r.ParseForm(); err != nil {
		return models.Expense{}, expenseForm{}, inputError{msg: "Не удалось прочитать форму"}
	}
	form := expenseForm{
		Amount:      strings.TrimSpace(r.FormValue("amount")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Date:        strings.TrimSpace(r.FormValue("date")),
	}
	if id, err := strconv.ParseInt(r.FormValue("category_id"), 10, 64); err == nil && id > 0 {
		form.CategoryID = id
	}

	amount, err := strconv.ParseFloat(form.Amount, 64)
	if err != nil || amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return models.Expense{}, form, inputError{msg: "Сумма должна быть числом больше нуля"}
	}
	amount = math.Round(amount*100) / 100
	if amount <= 0 {
		return models.Expense{}, form, inputError{msg: "Сумма должна быть числом больше нуля"}
	}
	if form.Description == "" {
		return models.Expense{}, form, inputError{msg: "Описание не может быть пустым"}
	}
	date, err := time.Parse("2006-01-02", form.Date)
	if err != nil {
		return models.Expense{}, form, inputError{msg: "Дата должна быть в формате ГГГГ-ММ-ДД"}
	}
	if form.CategoryID == 0 {
		return models.Expense{}, form, inputError{msg: "Выберите категорию"}
	}
	exists, err := h.repo.CategoryExists(form.CategoryID)
	if err != nil {
		return models.Expense{}, form, err
	}
	if !exists {
		return models.Expense{}, form, inputError{msg: "Такой категории нет"}
	}
	return models.Expense{
		Amount:      amount,
		Description: form.Description,
		Date:        date,
		CategoryID:  form.CategoryID,
	}, form, nil
}

func (h *Handler) renderCreateError(w http.ResponseWriter, r *http.Request, userID int64, form expenseForm, err error) {
	var input inputError
	if !errors.As(err, &input) {
		h.fail(w, r, err)
		return
	}
	filter := filterFromQuery(r)
	expenses, listErr := h.repo.GetAll(userID, filter)
	if listErr != nil {
		h.fail(w, r, listErr)
		return
	}
	categories, ok := h.loadCategories(w, r)
	if !ok {
		return
	}
	h.render(w, r, h.expenses, pageData{
		Title:      "Траты",
		Status:     http.StatusBadRequest,
		Error:      input.Error(),
		Form:       form,
		Expenses:   expenses,
		Categories: categories,
		Filter:     filter,
		HasFilter:  filter.CategoryID > 0 || filter.From != "" || filter.To != "",
	})
}

func (h *Handler) renderEditError(w http.ResponseWriter, r *http.Request, id int64, form expenseForm, err error) {
	var input inputError
	if !errors.As(err, &input) {
		h.fail(w, r, err)
		return
	}
	categories, ok := h.loadCategories(w, r)
	if !ok {
		return
	}
	h.render(w, r, h.edit, pageData{
		Title:      "Изменить трату",
		Status:     http.StatusBadRequest,
		Error:      input.Error(),
		Form:       form,
		Expense:    models.Expense{ID: id},
		Categories: categories,
	})
}

func expenseToForm(expense models.Expense) expenseForm {
	return expenseForm{
		Amount:      strconv.FormatFloat(expense.Amount, 'f', 2, 64),
		CategoryID:  expense.CategoryID,
		Description: expense.Description,
		Date:        expense.Date.Format("2006-01-02"),
	}
}

package handlers

import (
	"html/template"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"myserver/internal/models"
)

// Читает и проверяет форму траты. Если всё хорошо, сообщение пустое.
// Введённые значения возвращаются в любом случае, чтобы показать их в форме заново.
func parseExpenseForm(r *http.Request) (models.Expense, string) {
	var e models.Expense

	err := r.ParseForm()
	if err != nil {
		return e, "Не удалось прочитать форму"
	}

	e.Description = strings.TrimSpace(r.FormValue("description"))
	e.Date = r.FormValue("date")

	amount, amountErr := strconv.ParseFloat(strings.TrimSpace(r.FormValue("amount")), 64)
	if amountErr == nil {
		e.Amount = amount
	}

	categoryID, categoryErr := strconv.Atoi(r.FormValue("category_id"))
	e.CategoryID = categoryID

	if amountErr != nil || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return e, "Сумма должна быть числом больше нуля"
	}
	if e.Description == "" {
		return e, "Введите описание траты"
	}
	if utf8.RuneCountInString(e.Description) > 200 {
		return e, "Описание не должно быть длиннее 200 символов"
	}
	_, err = time.Parse("2006-01-02", e.Date)
	if err != nil {
		return e, "Выберите корректную дату"
	}
	if categoryErr != nil || categoryID <= 0 {
		return e, "Выберите категорию"
	}

	return e, ""
}

// Рисует форму (form.html или edit.html) с данными траты и, если нужно, ошибкой
func showForm(w http.ResponseWriter, page string, status int, e models.Expense, errMsg string) {
	categories, err := Repo.GetCategories()
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/"+page)
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}

	data := struct {
		models.Expense
		Categories []models.Category
		Error      string
	}{
		Expense:    e,
		Categories: categories,
		Error:      errMsg,
	}

	w.WriteHeader(status)
	tmpl.ExecuteTemplate(w, "layout", data)
}

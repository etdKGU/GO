package handlers

import (
	"html/template"
	"myserver/internal/models"
	"myserver/internal/repository"
	"net/http"
	"strconv"
)

var Repo *repository.ExpenseRepository

func List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	categoryID, _ := strconv.Atoi(q.Get("category"))

	filter := models.ExpenseFilter{
		CategoryID: categoryID,
		From:       q.Get("from"),
		To:         q.Get("to"),
		UserID:     UserID(r),
	}

	items, err := Repo.GetAll(filter)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	categories, err := Repo.GetCategories()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/list.html")
	if err != nil {
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}

	data := struct {
		Expenses   []models.Expense
		Categories []models.Category
		Filter     models.ExpenseFilter
	}{
		Expenses:   items,
		Categories: categories,
		Filter:     filter,
	}
	tmpl.ExecuteTemplate(w, "layout", data)
}

func NewForm(w http.ResponseWriter, r *http.Request) {
	showForm(w, "form.html", http.StatusOK, models.Expense{}, "")
}

func Create(w http.ResponseWriter, r *http.Request) {
	e, errMsg := parseExpenseForm(r)
	if errMsg != "" {
		showForm(w, "form.html", http.StatusBadRequest, e, errMsg)
		return
	}

	e.UserID = UserID(r)
	err := Repo.Create(e)
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка формы", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Неверный номер траты", http.StatusBadRequest)
		return
	}

	err = Repo.Delete(id, UserID(r))
	if err != nil {
		http.Error(w, "Не удалось удалить трату", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func EditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		renderError(w, http.StatusNotFound)
		return
	}

	e, err := Repo.GetByID(id, UserID(r))
	if err != nil {
		renderError(w, http.StatusNotFound)
		return
	}
	showForm(w, "edit.html", http.StatusOK, e, "")
}

func Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		renderError(w, http.StatusNotFound)
		return
	}

	e, errMsg := parseExpenseForm(r)
	e.ID = id
	if errMsg != "" {
		showForm(w, "edit.html", http.StatusBadRequest, e, errMsg)
		return
	}

	e.UserID = UserID(r)
	err = Repo.Update(e)
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

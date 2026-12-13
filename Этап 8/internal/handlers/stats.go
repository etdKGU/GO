package handlers

import (
	"encoding/json"
	"html/template"
	"myserver/internal/models"
	"net/http"
	"strconv"
	"time"
)

func writeJSON(w http.ResponseWriter, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

func StatsByCategory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from := q.Get("from")
	to := q.Get("to")

	if from != "" {
		_, err := time.Parse("2006-01-02", from)
		if err != nil {
			http.Error(w, "Некорректная дата from", http.StatusBadRequest)
			return
		}
	}
	if to != "" {
		_, err := time.Parse("2006-01-02", to)
		if err != nil {
			http.Error(w, "Некорректная дата to", http.StatusBadRequest)
			return
		}
	}

	stats, err := Repo.SumByCategory(UserID(r), from, to)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}
	writeJSON(w, stats)
}

func StatsByMonth(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Year()
	if y := r.URL.Query().Get("year"); y != "" {
		parsed, err := strconv.Atoi(y)
		if err != nil || parsed < 2000 || parsed > 2100 {
			http.Error(w, "Некорректный год", http.StatusBadRequest)
			return
		}
		year = parsed
	}

	stats, err := Repo.SumByMonth(UserID(r), year)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	// Добиваем нулями месяцы без трат, чтобы на графике всегда было 12 столбцов
	full := make([]models.MonthStat, 12)
	for i := range full {
		full[i] = models.MonthStat{Month: i + 1}
	}
	for _, s := range stats {
		if s.Month >= 1 && s.Month <= 12 {
			full[s.Month-1].Total = s.Total
		}
	}
	writeJSON(w, full)
}

func StatsPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/stats.html")
	if err != nil {
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	tmpl.ExecuteTemplate(w, "layout", nil)
}

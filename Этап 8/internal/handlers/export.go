package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"

	"myserver/internal/models"
)

func ExportCSV(w http.ResponseWriter, r *http.Request) {
	items, err := Repo.GetAll(models.ExpenseFilter{UserID: UserID(r)})
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="expenses.csv"`)

	// Метка UTF-8 в начале файла, чтобы Excel не превратил кириллицу в кракозябры
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(w)
	cw.Comma = ';' // русский Excel делит колонки по точке с запятой

	cw.Write([]string{"ID", "Дата", "Категория", "Описание", "Сумма"})
	for _, e := range items {
		cw.Write([]string{
			strconv.Itoa(e.ID),
			e.Date,
			e.CategoryName,
			e.Description,
			strconv.FormatFloat(e.Amount, 'f', 2, 64),
		})
	}
	cw.Flush()
}

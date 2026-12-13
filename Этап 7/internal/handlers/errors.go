package handlers

import (
	"html/template"
	"log"
	"net/http"
	"runtime/debug"
)

// Показывает страницу ошибки: 404.html для 404, 500.html для всего остального
func renderError(w http.ResponseWriter, status int) {
	page := "500.html"
	if status == http.StatusNotFound {
		page = "404.html"
	}

	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/"+page)
	if err != nil {
		http.Error(w, http.StatusText(status), status)
		return
	}
	w.WriteHeader(status)
	tmpl.ExecuteTemplate(w, "layout", nil)
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("ПАНИКА: %v\n%s", err, debug.Stack())
				renderError(w, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	renderError(w, http.StatusNotFound)
}

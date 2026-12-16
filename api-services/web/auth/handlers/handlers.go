package handlers

import (
	"fmt"
	"html/template"
	"net/http"
)

type pageData struct {
	Title     string
	ProjectID string
	Scope     string
	Wide      bool
}

var funcMap = template.FuncMap{
	"dict": func(values ...any) (map[string]any, error) {
		if len(values)%2 != 0 {
			return nil, fmt.Errorf("dict requires an even number of arguments")
		}
		m := make(map[string]any, len(values)/2)
		for i := 0; i < len(values); i += 2 {
			k, ok := values[i].(string)
			if !ok {
				return nil, fmt.Errorf("dict keys must be strings")
			}
			m[k] = values[i+1]
		}
		return m, nil
	},
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, "web/auth/templates/login.html", "Login | Idiom", false)
}

func RegisterPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, "web/auth/templates/register.html", "Register | Idiom", true)
}

func ForgotPasswordPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, "web/auth/templates/forgot-password.html", "Forgot Password | Idiom", false)
}

func PasswordResetPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, r, "web/auth/templates/password-reset.html", "Password Reset | Idiom", false)
}

func renderTemplate(w http.ResponseWriter, r *http.Request, path, title string, wide bool) {
	tmpl := template.Must(
		template.New("base.html").Funcs(funcMap).ParseFiles(
			"web/auth/templates/base.html",
			"web/auth/templates/partials/power-input.html",
			path,
		),
	)
	_ = tmpl.ExecuteTemplate(w, "base.html", pageData{
		Title:     title,
		ProjectID: r.PathValue("project_id"),
		Scope:     r.URL.Query().Get("scope"),
		Wide:      wide,
	})
}

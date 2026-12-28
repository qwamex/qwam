package user

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
	"time"

	"qwam/internal/shared/auth"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type apiResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
	Field   string `json:"field,omitempty"`
	User    string `json:"user,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, resp apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/register.html"))
	_ = tmpl.Execute(w, nil)
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/login.html"))
	_ = tmpl.Execute(w, nil)
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	tmpl := template.Must(template.ParseFiles("templates/dashboard.html"))
	_ = tmpl.Execute(w, p)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "Метод не поддерживается"})
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if username == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			OK: false, Message: "Введите имя пользователя", Field: "username",
		})
		return
	}
	if len(password) < 6 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			OK: false, Message: "Пароль должен содержать минимум 6 символов", Field: "password",
		})
		return
	}

	if err := h.svc.Register(username, password); err != nil {
		msg, field := translateError(err)
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: msg, Field: field})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		OK:      true,
		Message: "Аккаунт создан. Теперь войдите в систему.",
		User:    username,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "Метод не поддерживается"})
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if username == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			OK: false, Message: "Введите имя пользователя", Field: "username",
		})
		return
	}
	if password == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			OK: false, Message: "Введите пароль", Field: "password",
		})
		return
	}

	token, err := h.svc.Login(username, password)
	if err != nil {
		msg, field := translateError(err)
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: msg, Field: field})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, apiResponse{
		OK:      true,
		Message: "Вы успешно вошли",
		User:    username,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "Метод не поддерживается"})
		return
	}

	if c, err := r.Cookie("session_token"); err == nil && c.Value != "" {
		_ = h.svc.Logout(c.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, apiResponse{OK: true, Message: "Вы вышли из системы"})
}

func translateError(err error) (message string, field string) {
	switch err.Error() {
	case "username required and password min 6 chars":
		return "Введите имя пользователя и пароль (минимум 6 символов)", "username"
	case "username already taken":
		return "Это имя пользователя уже занято", "username"
	case "invalid credentials":
		return "Неверное имя пользователя или пароль", "password"
	default:
		return "Внутренняя ошибка сервера. Попробуйте позже", ""
	}
}

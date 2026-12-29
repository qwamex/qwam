package project

import (
	"encoding/json"
	"net/http"
	"strings"

	"html/template"
	"qwam/internal/shared/auth"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type apiResponse struct {
	OK        bool       `json:"ok"`
	Message   string     `json:"message,omitempty"`
	Field     string     `json:"field,omitempty"`
	Slug      string     `json:"slug,omitempty"`
	Available *bool      `json:"available,omitempty"`
	Project   *Project   `json:"project,omitempty"`
	Projects  []*Project `json:"projects,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, resp apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) CheckSlug(w http.ResponseWriter, r *http.Request) {
	slug := r.URL.Query().Get("slug")
	available, err := h.svc.CheckSlug(slug)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{
		OK:        true,
		Slug:      strings.ToLower(strings.TrimSpace(slug)),
		Available: &available,
	})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "Метод не поддерживается"})
		return
	}

	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: "Требуется авторизация"})
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	description := r.FormValue("description")
	projectType := r.FormValue("type")
	visibility := r.FormValue("visibility")

	if name == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Введите название проекта", Field: "name"})
		return
	}

	proj, err := h.svc.Create(p.ID, name, description, projectType, visibility)
	if err != nil {
		switch err.Error() {
		case "slug already taken":
			writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Проект с таким названием уже существует", Field: "name"})
		case "invalid name":
			writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Название должно содержать латинские буквы или цифры", Field: "name"})
		default:
			writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Не удалось создать проект", Field: "name"})
		}
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		OK:      true,
		Message: "Проект создан",
		Project: proj,
	})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: "Требуется авторизация"})
		return
	}

	projects, err := h.svc.ListByOwner(p.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		OK:       true,
		Projects: projects,
	})
}

func (h *Handler) ProjectPage(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	slug := r.PathValue("slug")
	proj, err := h.svc.GetBySlug(slug)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	if proj == nil || proj.OwnerID != p.ID {
		http.NotFound(w, r)
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/project.html"))
	_ = tmpl.Execute(w, proj)
}

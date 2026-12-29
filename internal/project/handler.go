package project

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"

	config "qwam/configs"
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

type SectionCard struct {
	Key             string
	Name            string
	Description     string
	Filled          int
	Total           int
	RequiredMissing bool
	OptionalMissing bool
	Priority        int
}

type projectPageData struct {
	Project  *Project
	Sections []SectionCard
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

	schema, err := config.LoadProjectContextSchema()
	if err != nil {
		log.Printf("load context schema: %v", err)
		http.Error(w, "Ошибка конфигурации", http.StatusInternalServerError)
		return
	}

	ctx := ParseContext(proj.Context)

	cards := make([]SectionCard, 0, len(schema.SectionOrder))
	for idx, key := range schema.SectionOrder {
		sec := schema.Sections[key]
		if sec == nil {
			continue
		}

		card := SectionCard{
			Key:         key,
			Name:        sec.Name,
			Description: sec.Description,
			Total:       len(sec.Fields),
		}

		for fieldKey, field := range sec.Fields {
			val := strings.TrimSpace(GetFieldContext(ctx, key, fieldKey))
			if val != "" {
				card.Filled++
				continue
			}
			if field.Require {
				card.RequiredMissing = true
			} else {
				card.OptionalMissing = true
			}
		}

		switch {
		case card.RequiredMissing:
			card.Priority = 0
		case card.OptionalMissing:
			card.Priority = 1
		default:
			card.Priority = 2
		}
		_ = idx
		cards = append(cards, card)
	}

	sort.SliceStable(cards, func(i, j int) bool {
		if cards[i].Priority != cards[j].Priority {
			return cards[i].Priority < cards[j].Priority
		}
		return i < j
	})

	tmpl, err := template.ParseFiles("templates/project.html")
	if err != nil {
		log.Printf("template parse: %v", err)
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, struct {
		Project *Project
		Cards   []SectionCard
	}{
		Project: proj,
		Cards:   cards,
	}); err != nil {
		log.Printf("template execute: %v", err)
	}
}

type contextFieldVM struct {
	Key   string
	Field *config.ContextField
	Value string
}

type contextPageData struct {
	Project    *Project
	SectionKey string
	Section    *config.ContextSection
	Fields     []contextFieldVM
}

func (h *Handler) ProjectContextPage(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	slug := r.PathValue("slug")
	sectionKey := r.PathValue("section")

	proj, err := h.svc.GetBySlug(slug)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	if proj == nil || proj.OwnerID != p.ID {
		http.NotFound(w, r)
		return
	}

	schema, err := config.LoadProjectContextSchema()
	if err != nil {
		log.Printf("load context schema: %v", err)
		http.Error(w, "Ошибка конфигурации", http.StatusInternalServerError)
		return
	}

	sec, ok := schema.Sections[sectionKey]
	if !ok {
		http.NotFound(w, r)
		return
	}

	ctx := ParseContext(proj.Context)
	var fields []contextFieldVM
	for _, fieldKey := range schema.FieldOrder[sectionKey] {
		field, ok := sec.Fields[fieldKey]
		if !ok {
			continue
		}
		fields = append(fields, contextFieldVM{
			Key:   fieldKey,
			Field: field,
			Value: GetFieldContext(ctx, sectionKey, fieldKey),
		})
	}

	tmpl, err := template.ParseFiles("templates/project_context.html")
	if err != nil {
		log.Printf("template parse: %v", err)
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, contextPageData{
		Project:    proj,
		SectionKey: sectionKey,
		Section:    sec,
		Fields:     fields,
	}); err != nil {
		log.Printf("template execute: %v", err)
	}
}

func (h *Handler) SaveContextField(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "Метод не поддерживается"})
		return
	}

	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: "Требуется авторизация"})
		return
	}

	slug := r.PathValue("slug")
	sectionKey := r.PathValue("section")
	fieldKey := r.PathValue("field")
	value := r.FormValue("context")

	schema, err := config.LoadProjectContextSchema()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка конфигурации"})
		return
	}

	sec, ok := schema.Sections[sectionKey]
	if !ok {
		writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Раздел не найден"})
		return
	}

	field, ok := sec.Fields[fieldKey]
	if !ok {
		writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Поле не найдено"})
		return
	}

	if field.Require && strings.TrimSpace(value) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Поле обязательно для заполнения", Field: fieldKey})
		return
	}

	if _, err := h.svc.UpdateSectionField(p.ID, slug, sectionKey, fieldKey, value); err != nil {
		switch err.Error() {
		case "not found":
			writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Проект не найден"})
		default:
			writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		}
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{OK: true, Message: "Сохранено"})
}

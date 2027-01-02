package project

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	config "qwam/configs"
	"qwam/internal/shared/auth"
	"strings"
	"time"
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

type pluginCardVM struct {
	Key          string
	PluginID     string
	Type         string
	Placement    string
	Name         string
	Description  string
	Version      string
	Valid        bool
	Filled       int
	Total        int
	Missing      []string
	HasEntry     bool
	ContextReady bool
	EntryURL     string
}

type pluginGroupVM struct {
	PlaceName string
	Placement string
	Plugins   []pluginCardVM
}

type projectPageData struct {
	Project        *Project
	Cards          []pluginCardVM
	PluginGroups   []pluginGroupVM
	ActivePlugin   string
	ActiveEntryURL string
	ActiveInitJSON template.JS
}

func (h *Handler) ProjectPage(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	slug := r.PathValue("slug")
	proj, state, err := h.svc.GetState(p.ID, slug)
	if err != nil {
		if err.Error() == "not found" {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	reg, err := config.LoadPluginRegistry()
	if err != nil {
		log.Printf("load plugin registry: %v", err)
		http.Error(w, "Ошибка конфигурации", http.StatusInternalServerError)
		return
	}

	settingCards := make([]pluginCardVM, 0, len(reg.Order))
	groups := make(map[string]*pluginGroupVM)
	groupOrder := make([]string, 0)

	for _, key := range reg.Order {
		manifest := reg.Manifests[key]
		if manifest == nil {
			continue
		}

		card := pluginCardVM{
			Key:         key,
			PluginID:    manifest.ID,
			Type:        manifest.Type,
			Name:        manifest.Name,
			Description: manifest.Description,
			Version:     manifest.Version,
			EntryURL:    reg.EntryURL(key),
		}
		if entry, ok := state.Plugins[key]; ok {
			card.HasEntry = true
			card.Valid = entry.Cache.Status.Valid
			card.Filled = entry.Cache.Status.Filled
			card.Total = entry.Cache.Status.Total
			card.Missing = entry.Cache.Status.Missing
			card.ContextReady = entry.Cache.Context != ""
		}

		if manifest.Type == "setting" {
			settingCards = append(settingCards, card)
		} else if manifest.Type == "plugin" {
			placeName := manifest.UI.PlaceName
			placement := manifest.UI.Placement

			if placeName == "" {
				placeName = "Плагины"
			}
			if placement == "" {
				placement = "sidebar"
			}

			if _, exists := groups[placeName]; !exists {
				groups[placeName] = &pluginGroupVM{
					PlaceName: placeName,
					Placement: placement,
					Plugins:   []pluginCardVM{},
				}
				groupOrder = append(groupOrder, placeName)
			}

			groups[placeName].Plugins = append(groups[placeName].Plugins, card)
		}
	}

	pluginGroups := make([]pluginGroupVM, 0, len(groupOrder))
	for _, key := range groupOrder {
		pluginGroups = append(pluginGroups, *groups[key])
	}

	activePlugin := strings.TrimSpace(r.URL.Query().Get("plugin"))
	var activeEntryURL string
	var activeInitJSON template.JS
	if activePlugin != "" {
		if manifest, ok := reg.Manifests[activePlugin]; ok && manifest != nil && manifest.Type == "plugin" {
			activeEntryURL = reg.EntryURL(activePlugin)
			if _, err := h.svc.EnsurePluginEntry(p.ID, slug, activePlugin, manifest.ID, manifest.Version); err == nil {
				if _, entry, err := h.svc.GetPluginState(p.ID, slug, activePlugin); err == nil {
					payload := h.buildInitPayload(activePlugin, manifest, entry, state.Shared)
					if raw, err := json.Marshal(payload); err == nil {
						activeInitJSON = template.JS(raw)
					}
				}
			}
		} else {
			activePlugin = ""
		}
	}

	tmpl, err := template.ParseFiles("templates/project.html")
	if err != nil {
		log.Printf("template parse: %v", err)
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, projectPageData{
		Project:        proj,
		Cards:          settingCards,
		PluginGroups:   pluginGroups,
		ActivePlugin:   activePlugin,
		ActiveEntryURL: activeEntryURL,
		ActiveInitJSON: activeInitJSON,
	}); err != nil {
		log.Printf("template execute: %v", err)
	}
}

type pluginPageData struct {
	Project     *Project
	PluginKey   string
	PluginID    string
	PluginName  string
	EntryURL    string
	Theme       ThemePayload
	InitialJSON template.JS
}

func (h *Handler) PluginPage(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	slug := r.PathValue("slug")
	key := r.PathValue("key")
	if _, ok := h.mustOwn(w, r, p.ID, slug); !ok {
		return
	}
	reg, err := config.LoadPluginRegistry()
	if err != nil {
		log.Printf("load plugin registry: %v", err)
		http.Error(w, "Ошибка конфигурации", http.StatusInternalServerError)
		return
	}
	manifest := reg.Manifests[key]
	if manifest == nil {
		http.NotFound(w, r)
		return
	}
	proj, err := h.svc.EnsurePluginEntry(p.ID, slug, key, manifest.ID, manifest.Version)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	_, entry, err := h.svc.GetPluginState(p.ID, slug, key)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	shared, _ := h.svc.GetAllShared(p.ID, slug)
	initPayload := h.buildInitPayload(key, manifest, entry, shared)
	rawInit, err := json.Marshal(initPayload)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	data := pluginPageData{
		Project:     proj,
		PluginKey:   key,
		PluginID:    manifest.ID,
		PluginName:  manifest.Name,
		EntryURL:    reg.EntryURL(key),
		Theme:       DefaultTheme(),
		InitialJSON: template.JS(rawInit),
	}
	tmpl, err := template.ParseFiles("templates/project_plugin.html")
	if err != nil {
		log.Printf("template parse: %v", err)
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("template execute: %v", err)
	}
}

func (h *Handler) mustOwn(w http.ResponseWriter, r *http.Request, ownerID int, slug string) (*Project, bool) {
	proj, err := h.svc.GetBySlug(slug)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return nil, false
	}
	if proj == nil || proj.OwnerID != ownerID {
		http.NotFound(w, r)
		return nil, false
	}
	return proj, true
}

func (h *Handler) buildInitPayload(key string, manifest *config.PluginManifest, entry PluginEntry, shared map[string]json.RawMessage) PluginInitPayload {
	reqID := newRequestID()
	blob := entry.Blob
	if len(blob) == 0 {
		blob = json.RawMessage(`{}`)
	}
	manifestRaw, _ := json.Marshal(manifest)
	return PluginInitPayload{
		Type:          "init",
		RequestID:     reqID,
		PluginKey:     key,
		PluginID:      manifest.ID,
		PluginVersion: manifest.Version,
		Blob:          blob,
		Shared:        shared,
		Theme:         DefaultTheme(),
		Locale:        "ru",
		Capabilities:  []string{"ui", "storage:scratch", "shared:read", "shared:write"},
		Manifest:      manifestRaw,
	}
}

func (h *Handler) PluginInit(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: "Требуется авторизация"})
		return
	}
	slug := r.PathValue("slug")
	key := r.PathValue("key")
	if _, ok := h.mustOwn(w, r, p.ID, slug); !ok {
		return
	}
	reg, err := config.LoadPluginRegistry()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка конфигурации"})
		return
	}
	manifest := reg.Manifests[key]
	if manifest == nil {
		writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Плагин не найден"})
		return
	}
	if _, err := h.svc.EnsurePluginEntry(p.ID, slug, key, manifest.ID, manifest.Version); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	_, entry, err := h.svc.GetPluginState(p.ID, slug, key)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	shared, _ := h.svc.GetAllShared(p.ID, slug)
	payload := h.buildInitPayload(key, manifest, entry, shared)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(payload)
}

type blobRequest struct {
	Blob json.RawMessage `json:"blob"`
}

type blobResponse struct {
	OK       bool   `json:"ok"`
	Message  string `json:"message,omitempty"`
	BlobHash string `json:"blobHash,omitempty"`
}

func (h *Handler) PluginBlob(w http.ResponseWriter, r *http.Request) {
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
	key := r.PathValue("key")
	if _, ok := h.mustOwn(w, r, p.ID, slug); !ok {
		return
	}
	var req blobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Некорректный JSON"})
		return
	}
	if len(req.Blob) == 0 {
		req.Blob = json.RawMessage(`{}`)
	}
	if _, err := h.svc.SavePluginBlob(p.ID, slug, key, req.Blob); err != nil {
		if err.Error() == "plugin not found" {
			writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Плагин не найден"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(blobResponse{
		OK:       true,
		BlobHash: HashBlob(req.Blob),
	})
}

type statusRequest struct {
	Status  PluginStatus `json:"status"`
	Context string       `json:"context"`
}

func (h *Handler) PluginStatus(w http.ResponseWriter, r *http.Request) {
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
	key := r.PathValue("key")
	if _, ok := h.mustOwn(w, r, p.ID, slug); !ok {
		return
	}
	var req statusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Некорректный JSON"})
		return
	}
	if req.Status.Missing == nil {
		req.Status.Missing = []string{}
	}
	if _, err := h.svc.SetPluginCache(p.ID, slug, key, req.Status, req.Context, ""); err != nil {
		if err.Error() == "plugin not found" {
			writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Плагин не найден"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{OK: true})
}

func (h *Handler) PluginReset(w http.ResponseWriter, r *http.Request) {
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
	key := r.PathValue("key")
	if _, ok := h.mustOwn(w, r, p.ID, slug); !ok {
		return
	}
	if _, err := h.svc.ResetPlugin(p.ID, slug, key); err != nil {
		if err.Error() == "plugin not found" {
			writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Плагин не найден"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{OK: true, Message: "Сброшено"})
}

func (h *Handler) PluginState(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: "Требуется авторизация"})
		return
	}
	slug := r.PathValue("slug")
	key := r.PathValue("key")
	if _, ok := h.mustOwn(w, r, p.ID, slug); !ok {
		return
	}
	_, entry, err := h.svc.GetPluginState(p.ID, slug, key)
	if err != nil {
		if err.Error() == "plugin not found" {
			writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Message: "Плагин не найден"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":    true,
		"entry": entry,
	})
}

func (h *Handler) SharedGet(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, apiResponse{OK: false, Message: "Требуется авторизация"})
		return
	}
	slug := r.PathValue("slug")
	entity := r.PathValue("entity")
	if entity == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "entity required"})
		return
	}
	data, err := h.svc.GetShared(p.ID, slug, entity)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":     true,
		"entity": entity,
		"data":   json.RawMessage(data),
	})
}

type sharedSetRequest struct {
	Data json.RawMessage `json:"data"`
}

func (h *Handler) SharedSet(w http.ResponseWriter, r *http.Request) {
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
	entity := r.PathValue("entity")
	if entity == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "entity required"})
		return
	}
	var req sharedSetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: "Некорректный JSON"})
		return
	}
	if len(req.Data) == 0 {
		req.Data = json.RawMessage(`[]`)
	}
	if err := h.svc.SetShared(p.ID, slug, entity, req.Data); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: "Ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{OK: true})
}

func newRequestID() string {
	return time.Now().UTC().Format("20060102150405.000000000")
}

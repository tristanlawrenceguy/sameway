package api

import (
	"net/http"

	"github.com/tristanlawrenceguy/sameway/internal/web"
)

// apiSetTypeLabel accepts a JSON body with "label", sets it on the type, and
// returns the updated type. POST /api/types/{name}.
func (s *Service) apiSetTypeLabel(w http.ResponseWriter, r *http.Request) {
	fields, err := web.ReadBody(r)
	if err != nil {
		web.WriteError(w, err)
		return
	}

	label, _ := fields["label"].(string)

	name := r.PathValue("name")
	t, err := s.app.SetLabel(name, label)
	if err != nil {
		web.WriteJSON(w, http.StatusNotFound, map[string]any{"error": web.APIError{Code: "not_found", Message: err.Error()}})
		return
	}

	web.WriteJSON(w, http.StatusOK, t)
}

// apiPatchTypeLabel accepts a JSON body with "label" and updates only that
// field on an existing type. PATCH /api/types/{name}.
func (s *Service) apiPatchTypeLabel(w http.ResponseWriter, r *http.Request) {
	fields, err := web.ReadBody(r)
	if err != nil {
		web.WriteError(w, err)
		return
	}

	label, _ := fields["label"].(string)

	name := r.PathValue("name")
	t, err := s.app.SetLabel(name, label)
	if err != nil {
		web.WriteJSON(w, http.StatusNotFound, map[string]any{"error": web.APIError{Code: "not_found", Message: err.Error()}})
		return
	}

	web.WriteJSON(w, http.StatusOK, t)
}

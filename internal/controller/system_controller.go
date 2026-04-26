package controller

import (
	"encoding/json"
	"net/http"

	"ecox/internal/controller/dto"
	"ecox/internal/entity/system"
	"ecox/pkg/apperror"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) GetSystemByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sys, err := c.systemService.GetByID(id)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.SystemToResponse(sys))
}

func (c *Controller) GetSystemsByType(w http.ResponseWriter, r *http.Request) {
	t := system.SystemType(r.URL.Query().Get("type"))
	systems, err := c.systemService.GetByType(t)
	if err != nil {
		c.writeError(w, err)
		return
	}
	responses := make([]*dto.SystemResponse, 0, len(systems))
	for _, s := range systems {
		responses = append(responses, dto.SystemToResponse(s))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (c *Controller) CreateSystem(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSystemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	sys, err := c.systemService.Create(req.Name, req.Type)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.SystemToResponse(sys))
}

func (c *Controller) UpdateSystem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req dto.UpdateSystemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	sys, err := c.systemService.Update(id, req.Name)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.SystemToResponse(sys))
}

func (c *Controller) DeleteSystem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := c.systemService.Delete(id); err != nil {
		c.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package controller

import (
	"encoding/json"
	"net/http"

	"ecox/internal/controller/dto"
	"ecox/pkg/apperror"

	"github.com/go-chi/chi/v5"
)

func (c *Controller) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	if req.Name == "" || req.Email == "" {
		c.writeError(w, apperror.BadRequest("name and email are required"))
		return
	}
	if req.Permissions == nil {
		req.Permissions = []string{}
	}
	u, err := c.userService.Create(req.Name, req.Email, req.Role, req.Permissions)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.UserToResponse(u))
}

func (c *Controller) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u, err := c.userService.GetByID(id)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.UserToResponse(u))
}

func (c *Controller) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	if req.Permissions == nil {
		req.Permissions = []string{}
	}
	u, err := c.userService.Update(id, req.Name, req.Role, req.Permissions)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.UserToResponse(u))
}

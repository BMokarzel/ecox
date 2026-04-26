package controller

import (
	"encoding/json"
	"net/http"

	"ecox/internal/controller/dto"
	"ecox/pkg/apperror"
)

func (c *Controller) SetPassword(w http.ResponseWriter, r *http.Request) {
	var req dto.SetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	if req.Token == "" || req.Password == "" {
		c.writeError(w, apperror.BadRequest("token and password are required"))
		return
	}
	token, err := c.authService.SetPassword(req.Token, req.Password)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	if req.Email == "" || req.Password == "" {
		c.writeError(w, apperror.BadRequest("email and password are required"))
		return
	}
	token, err := c.authService.Login(req.Email, req.Password)
	if err != nil {
		c.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}

package controller

import (
	"encoding/json"
	"net/http"

	"ecox/internal/controller/dto"
	"ecox/internal/job"
	"ecox/pkg/apperror"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) GetNodeByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	n, err := c.nodeService.GetByID(id)
	if err != nil {
		c.writeError(w, err)
		return
	}
	resp, err := dto.NodeToResponse(n)
	if err != nil {
		c.writeError(w, apperror.Internal("failed to serialize node"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (c *Controller) GetNodesBySystem(w http.ResponseWriter, r *http.Request) {
	systemID := r.URL.Query().Get("systemId")
	nodes, err := c.nodeService.GetBySystemID(systemID)
	if err != nil {
		c.writeError(w, err)
		return
	}
	responses := make([]*dto.NodeResponse, 0, len(nodes))
	for _, n := range nodes {
		resp, err := dto.NodeToResponse(n)
		if err != nil {
			c.writeError(w, apperror.Internal("failed to serialize node"))
			return
		}
		responses = append(responses, resp)
	}
	writeJSON(w, http.StatusOK, responses)
}

func (c *Controller) CreateNode(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	props, err := dto.DecodeNodeProperties(req.Type, req.Properties)
	if err != nil {
		c.writeError(w, apperror.BadRequest(err.Error()))
		return
	}
	n, err := c.nodeService.Create(req.Name, req.Type, req.SystemID, props)
	if err != nil {
		c.writeError(w, err)
		return
	}
	resp, err := dto.NodeToResponse(n)
	if err != nil {
		c.writeError(w, apperror.Internal("failed to serialize node"))
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (c *Controller) UpdateNode(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req dto.UpdateNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	props, err := dto.DecodeNodeProperties(req.Type, req.Properties)
	if err != nil {
		c.writeError(w, apperror.BadRequest(err.Error()))
		return
	}
	n, err := c.nodeService.Update(id, req.Name, props)
	if err != nil {
		c.writeError(w, err)
		return
	}
	resp, err := dto.NodeToResponse(n)
	if err != nil {
		c.writeError(w, apperror.Internal("failed to serialize node"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (c *Controller) DeleteNode(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := c.nodeService.Delete(id); err != nil {
		c.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) ExtractNode(w http.ResponseWriter, r *http.Request) {
	var req dto.ExtractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.writeError(w, apperror.BadRequest("invalid request body"))
		return
	}
	if req.Source == "" {
		c.writeError(w, apperror.BadRequest("source is required"))
		return
	}
	c.dispatcher.Dispatch(job.NewExtractJob(req.Source, c.log))
	w.WriteHeader(http.StatusOK)
}

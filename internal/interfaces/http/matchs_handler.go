package http

import (
	"net/http"
	"strconv"
	"technical-test/internal/domain/matchs"
	"technical-test/internal/interfaces/dto"

	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	Service matchs.MatchService
}

func NewMatchHandler(service matchs.MatchService) *MatchHandler {
	return &MatchHandler{Service: service}
}

// GET /matches
func (h *MatchHandler) GetAll(c *gin.Context) {
	ctx := c.Request.Context()
	matches, err := h.Service.GetAll(ctx)
	if err != nil {
		jsonResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	jsonResponse(c, http.StatusOK, "Get all matches success", matches)
}

// GET /matches/:id
func (h *MatchHandler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid match id", nil)
		return
	}

	match, err := h.Service.GetByID(ctx, uint(id))
	if err != nil {
		jsonResponse(c, http.StatusNotFound, err.Error(), nil)
		return
	}
	jsonResponse(c, http.StatusOK, "Get match success", match)
}

// POST /matches
func (h *MatchHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	var req dto.CreateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	match, err := h.Service.Create(ctx, req)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	jsonResponse(c, http.StatusCreated, "Create match success", match)
}

// PUT /matches/:id
func (h *MatchHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid match id", nil)
		return
	}

	ctx := c.Request.Context()
	var req dto.CreateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	match, err := h.Service.Update(ctx, uint(id), req)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	jsonResponse(c, http.StatusOK, "Update match success", match)
}

// DELETE /matches/:id
func (h *MatchHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid match id", nil)
		return
	}

	ctx := c.Request.Context()
	if err := h.Service.Delete(ctx, uint(id)); err != nil {
		jsonResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	jsonResponse(c, http.StatusOK, "Delete match success", nil)
}
package http

import (
	"net/http"
	"strconv"
	"technical-test/internal/domain/players"
	"technical-test/internal/interfaces/dto"

	"github.com/gin-gonic/gin"
)

type PlayerHandler struct {
	Service players.PlayerService
}

func NewPlayerHandler(service players.PlayerService) *PlayerHandler {
	return &PlayerHandler{Service: service}
}

func (h *PlayerHandler) GetPlayersByTeam(c *gin.Context) {
	teamIDParam := c.Param("team_id")
	teamID, err := strconv.Atoi(teamIDParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid team_id", nil)
		return
	}

	ctx := c.Request.Context()
	players, err := h.Service.GetPlayersByTeam(ctx, uint(teamID))
	if err != nil {
		jsonResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Get players by team success", players)
}

func (h *PlayerHandler) CreatePlayer(c *gin.Context) {
	var req dto.CreatePlayerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	ctx := c.Request.Context()
	player, err := h.Service.CreatePlayer(ctx, req)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusCreated, "Create player success", player)
}

func (h *PlayerHandler) UpdatePlayer(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid player id", nil)
		return
	}

	var req dto.CreatePlayerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	ctx := c.Request.Context()
	player, err := h.Service.UpdatePlayer(ctx, uint(id), req)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Update player success", player)
}

func (h *PlayerHandler) DeletePlayer(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid player id", nil)
		return
	}

	if err := h.Service.DeletePlayer(uint(id)); err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Delete player success", nil)
}

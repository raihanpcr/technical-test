package http

import (
	"net/http"
	"strconv"
	"technical-test/internal/domain/teams"
	"technical-test/internal/interfaces/dto"

	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	Service teams.TeamService
}

func NewTeamHandler(service teams.TeamService) *TeamHandler {
	return &TeamHandler{Service: service}
}

func (h *TeamHandler) GetAllTeams(c *gin.Context) {
	ctx := c.Request.Context()
	teams, err := h.Service.GetAll(ctx)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	jsonResponse(c, http.StatusOK, "Get all teams success", teams)
}

func (h *TeamHandler) CreateTeam(c *gin.Context) {

	userID, exists := c.Get("user_id")
	if !exists || userID == "" {
		jsonResponse(c, http.StatusUnauthorized, "missing auth", nil)
		return
	}

	var req dto.TeamCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx := c.Request.Context()
	team, err := h.Service.Create(ctx, req)
	if err != nil {
		jsonResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Create team success", team)
}

// GET /teams/:id
func (h *TeamHandler) GetTeamByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx := c.Request.Context()
	team, err := h.Service.GetByID(ctx, uint(id))
	if err != nil {
		jsonResponse(c, http.StatusNotFound, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Get team success", team)
}

// PUT /teams/:id
func (h *TeamHandler) UpdateTeam(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "Invalid team id", nil)
		return
	}

	var req dto.TeamCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx := c.Request.Context()
	team, err := h.Service.Update(ctx, uint(id), req)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Update team success", team)
}

// DELETE /teams/:id
func (h *TeamHandler) DeleteTeam(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "Invalid team id", nil)
		return
	}

	if err := h.Service.Delete(uint(id)); err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Delete team success", nil)
}
package http

import (
	"net/http"
	"strconv"
	"technical-test/internal/domain/goals"
	"technical-test/internal/interfaces/dto"

	"github.com/gin-gonic/gin"
)

type GoalHandler struct {
	Service goals.GoalService
}

func NewGoalHandler(service goals.GoalService) *GoalHandler {
	return &GoalHandler{Service: service}
}

// === POST /goals ===
func (h *GoalHandler) Create(c *gin.Context) {
	var req dto.CreateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	ctx := c.Request.Context()
	goal, err := h.Service.Create(ctx, req)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusCreated, "Create goal success", goal)
}

// === GET /goals/match/:match_id ===
func (h *GoalHandler) GetByMatchID(c *gin.Context) {
	matchIDStr := c.Param("match_id")
	matchID, err := strconv.Atoi(matchIDStr)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid match_id", nil)
		return
	}

	ctx := c.Request.Context()
	goals, err := h.Service.GetByMatchID(ctx, uint(matchID))
	if err != nil {
		jsonResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Get goals by match success", goals)
}

// === DELETE /goals/:id ===
func (h *GoalHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid goal id", nil)
		return
	}

	ctx := c.Request.Context()
	if err := h.Service.Delete(ctx, uint(id)); err != nil {
		jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Delete goal success", nil)
}
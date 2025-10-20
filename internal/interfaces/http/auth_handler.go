package http

import (
	"net/http"
	"technical-test/internal/domain/admins"
	"technical-test/internal/interfaces/dto"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service admins.UserService
}

func jsonResponse(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, dto.BaseResponse{
		Status:  status,
		Message: message,
		Data:    data,
	})
}

func NewAuthHandler(service admins.UserService) *AuthHandler{
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterAdminRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	ctx := c.Request.Context()
	adminResp, err := h.service.Register(ctx, req)
	if err != nil {
		switch err {
		case admins.ErrEmailExist:
			jsonResponse(c, http.StatusBadRequest, err.Error(), nil)
		default:
			jsonResponse(c, http.StatusInternalServerError, "internal server error", nil)
		}
		return
	}

	jsonResponse(c, http.StatusCreated, "register success", adminResp)

}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginAdminRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid request", err.Error())
		return
	}

	ctx := c.Request.Context()
	loginResp, err := h.service.Login(ctx, req)
	if err != nil {
		switch err {
		case admins.ErrUnauthorized:
			jsonResponse(c, http.StatusUnauthorized, err.Error(), nil)
		default:
			jsonResponse(c, http.StatusInternalServerError, "internal server error", nil)
		}
		return
	}

	jsonResponse(c, http.StatusOK, "login success", loginResp)
}
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thekingofdata/internal/auth"
	"github.com/thekingofdata/internal/service"
)

type AuthHandler struct {
	svc service.UserService
	tm  *auth.TokenManager
}

func NewAuthHandler(svc service.UserService, tm *auth.TokenManager) *AuthHandler {
	return &AuthHandler{svc: svc, tm: tm}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.svc.Authenticate(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot authenticate"})
		return
	}

	token, err := h.tm.Generate(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot generate token"})
		return
	}

	c.JSON(http.StatusOK, loginResponse{Token: token})
}

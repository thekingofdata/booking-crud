package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/thekingofdata/internal/middleware"
	"github.com/thekingofdata/internal/service"
)

type ChairHandler struct {
	svc service.ChairService
}

func NewChairHandler(svc service.ChairService) *ChairHandler {
	return &ChairHandler{svc: svc}
}

func (h *ChairHandler) Book(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	userId, _ := middleware.UserID(c)
	log.Println("user id", userId)
	_, err = h.svc.CreateBook(c.Request.Context(), id, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "book sucussefully"})
}

func (h *ChairHandler) FreeChairs(c *gin.Context) {
	chairs, err := h.svc.GetFreeChairs(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"freeChairs ids": chairs})
}

package handler

import (
	"net/http"
	"ocbc/internal/module/encrypt/domain"
	"ocbc/internal/module/encrypt/repository"

	"github.com/gin-gonic/gin"
)

type DataHandler struct {
	repo repository.DataRepository
}

func NewDataHandler(repo repository.DataRepository) *DataHandler {
	return &DataHandler{repo: repo}
}
func (r *DataHandler) Encrypt(c *gin.Context) {
	var req domain.Data
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result := r.repo.SendData(req.Data)
	c.JSON(http.StatusAccepted, gin.H{"sucesss": result})

}
func (r *DataHandler) Decrypt(c *gin.Context) {
	var name domain.Data
	if err := c.ShouldBind(&name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := r.repo.GetData(name.Data)
	c.JSON(http.StatusAccepted, gin.H{"sucesss": result})

}

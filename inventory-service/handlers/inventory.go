package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetInventory(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []string{}})
}

func PostInventory(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"status": "created"})
}

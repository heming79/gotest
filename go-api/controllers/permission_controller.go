package controllers

import (
	"net/http"

	"gotest-api/database"
	"gotest-api/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PermissionController struct{}

func NewPermissionController() *PermissionController {
	return &PermissionController{}
}

func (pc *PermissionController) GetPermissions(c *gin.Context) {
	var permissions []models.Permission
	database.DB.Find(&permissions)

	c.JSON(http.StatusOK, permissions)
}

func (pc *PermissionController) GetPermission(c *gin.Context) {
	id := c.Param("id")

	permID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission ID"})
		return
	}

	var permission models.Permission
	if err := database.DB.Where("id = ?", permID).First(&permission).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	c.JSON(http.StatusOK, permission)
}

type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Resource    string `json:"resource" binding:"required"`
	Action      string `json:"action" binding:"required"`
}

func (pc *PermissionController) CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permission := models.Permission{
		Name:        req.Name,
		Description: req.Description,
		Resource:    req.Resource,
		Action:      req.Action,
	}

	if err := database.DB.Create(&permission).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Permission name already exists"})
		return
	}

	c.JSON(http.StatusCreated, permission)
}

type UpdatePermissionRequest struct {
	Description string `json:"description"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
}

func (pc *PermissionController) UpdatePermission(c *gin.Context) {
	id := c.Param("id")

	permID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission ID"})
		return
	}

	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var permission models.Permission
	if err := database.DB.Where("id = ?", permID).First(&permission).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	if req.Description != "" {
		permission.Description = req.Description
	}
	if req.Resource != "" {
		permission.Resource = req.Resource
	}
	if req.Action != "" {
		permission.Action = req.Action
	}

	database.DB.Save(&permission)
	c.JSON(http.StatusOK, permission)
}

func (pc *PermissionController) DeletePermission(c *gin.Context) {
	id := c.Param("id")

	permID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission ID"})
		return
	}

	result := database.DB.Delete(&models.Permission{}, permID)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Permission deleted successfully"})
}

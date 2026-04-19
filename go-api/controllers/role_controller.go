package controllers

import (
	"net/http"

	"gotest-api/database"
	"gotest-api/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoleController struct{}

func NewRoleController() *RoleController {
	return &RoleController{}
}

func (rc *RoleController) GetRoles(c *gin.Context) {
	var roles []models.Role
	database.DB.Preload("Permissions").Find(&roles)

	c.JSON(http.StatusOK, roles)
}

func (rc *RoleController) GetRole(c *gin.Context) {
	id := c.Param("id")

	roleID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	var role models.Role
	if err := database.DB.Preload("Permissions").Where("id = ?", roleID).First(&role).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	c.JSON(http.StatusOK, role)
}

type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (rc *RoleController) CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role := models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := database.DB.Create(&role).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role name already exists"})
		return
	}

	c.JSON(http.StatusCreated, role)
}

type UpdateRoleRequest struct {
	Description string `json:"description"`
}

func (rc *RoleController) UpdateRole(c *gin.Context) {
	id := c.Param("id")

	roleID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var role models.Role
	if err := database.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	if req.Description != "" {
		role.Description = req.Description
	}

	database.DB.Save(&role)
	c.JSON(http.StatusOK, role)
}

func (rc *RoleController) DeleteRole(c *gin.Context) {
	id := c.Param("id")

	roleID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	result := database.DB.Delete(&models.Role{}, roleID)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role deleted successfully"})
}

type AssignPermissionRequest struct {
	PermissionName string `json:"permission_name" binding:"required"`
}

func (rc *RoleController) AssignPermission(c *gin.Context) {
	id := c.Param("id")

	roleID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	var req AssignPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var role models.Role
	if err := database.DB.Preload("Permissions").Where("id = ?", roleID).First(&role).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	var permission models.Permission
	if err := database.DB.Where("name = ?", req.PermissionName).First(&permission).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	for _, existingPerm := range role.Permissions {
		if existingPerm.Name == req.PermissionName {
			c.JSON(http.StatusOK, gin.H{"message": "Permission already assigned to role"})
			return
		}
	}

	database.DB.Model(&role).Association("Permissions").Append(&permission)
	c.JSON(http.StatusOK, gin.H{"message": "Permission assigned successfully"})
}

func (rc *RoleController) RemovePermission(c *gin.Context) {
	id := c.Param("id")
	permissionName := c.Param("permission")

	roleID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	var role models.Role
	if err := database.DB.Preload("Permissions").Where("id = ?", roleID).First(&role).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	var permission models.Permission
	if err := database.DB.Where("name = ?", permissionName).First(&permission).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	database.DB.Model(&role).Association("Permissions").Delete(&permission)
	c.JSON(http.StatusOK, gin.H{"message": "Permission removed successfully"})
}

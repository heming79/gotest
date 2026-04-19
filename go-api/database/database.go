package database

import (
	"errors"
	"log"

	"gotest-api/config"
	"gotest-api/models"
	"gotest-api/utils"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) {
	var err error
	DB, err = gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB.AutoMigrate(&models.User{}, &models.Role{}, &models.Permission{})
	SeedData()
}

func SeedData() {
	permissions := []models.Permission{
		{Name: "user:read", Description: "Read user data", Resource: "user", Action: "read"},
		{Name: "user:write", Description: "Write user data", Resource: "user", Action: "write"},
		{Name: "user:delete", Description: "Delete user data", Resource: "user", Action: "delete"},
		{Name: "role:read", Description: "Read role data", Resource: "role", Action: "read"},
		{Name: "role:write", Description: "Write role data", Resource: "role", Action: "write"},
		{Name: "role:delete", Description: "Delete role data", Resource: "role", Action: "delete"},
	}

	for _, perm := range permissions {
		var existing models.Permission
		if err := DB.Where("name = ?", perm.Name).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			DB.Create(&perm)
		}
	}

	adminRole := models.Role{Name: "admin", Description: "Administrator with full access"}
	userRole := models.Role{Name: "user", Description: "Regular user with limited access"}

	for _, role := range []models.Role{adminRole, userRole} {
		var existing models.Role
		if err := DB.Where("name = ?", role.Name).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			DB.Create(&role)
		}
	}

	var adminRoleDB models.Role
	DB.Where("name = ?", "admin").First(&adminRoleDB)
	var allPerms []models.Permission
	DB.Find(&allPerms)
	DB.Model(&adminRoleDB).Association("Permissions").Replace(allPerms)

	var userRoleDB models.Role
	DB.Where("name = ?", "user").First(&userRoleDB)
	var userPerms []models.Permission
	DB.Where("name IN ?", []string{"user:read", "role:read"}).Find(&userPerms)
	DB.Model(&userRoleDB).Association("Permissions").Replace(userPerms)

	hashedPassword, err := utils.HashPassword("admin123")
	if err != nil {
		log.Printf("Failed to hash admin password: %v", err)
		return
	}

	adminUser := models.User{
		Username: "admin",
		Email:    "admin@gotest.local",
		Password: hashedPassword,
		IsActive: true,
	}

	var existingAdmin models.User
	if err := DB.Where("username = ?", "admin").First(&existingAdmin).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		if err := DB.Create(&adminUser).Error; err != nil {
			log.Printf("Failed to create admin user: %v", err)
			return
		}
		DB.Model(&adminUser).Association("Roles").Append(&adminRoleDB)
		log.Println("Default admin user created: username=admin, password=admin123")
	}
}

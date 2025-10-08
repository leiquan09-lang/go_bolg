// main.go
package main

import (
	"github.com/leiquan09-lang/go_bolg/logger"
	"github.com/leiquan09-lang/go_bolg/models"
	"github.com/leiquan09-lang/go_bolg/routes"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logger.Init()
	defer logger.Log.Sync()
	dsn := "user:password@tcp(127.0.0.1:3306)/go_blog?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("failed to connect database", zap.Error(err))
	}

	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		logger.Log.Fatal("failed to migrate database", zap.Error(err))
	}

	r := routes.SetupRoutes(db)
	if err := r.Run(":8080"); err != nil {
		logger.Log.Fatal("failed to start server", zap.Error(err))
	}
}

package server

import (
	"gorm-trial/internal/handlers"
	"gorm-trial/internal/middleware"
	"gorm-trial/internal/repo"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewGinServer(db *gorm.DB, secret string) *gin.Engine {
	r := gin.Default()

	userRepo := repo.GetUserRepo(db)
	userH := handlers.GetUserHandler(userRepo, secret)
	notes_repo := repo.GetRepo(db)
	noteH := handlers.GetNoteHanlerS(notes_repo)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.POST("/register", userH.Register)
	r.POST("/login", userH.Login)

	notes_r := r.Group("/notes")
	notes_r.Use(middleware.AuthMiddleware(secret))

	notes_r.POST("", noteH.Add)
	notes_r.GET("", noteH.GetAll)
	notes_r.PUT("/:id", noteH.Update)
	notes_r.DELETE("/:id", noteH.Delete)
	return r
}

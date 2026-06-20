package main

import (
	"github.com/farmix2003/url-shortener/internal/db"
	"github.com/farmix2003/url-shortener/internal/handler"
	"github.com/farmix2003/url-shortener/internal/repository"
	"github.com/farmix2003/url-shortener/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	pool := db.NewPostgPool()

	repo := repository.NewPostgresRepository(pool)

	service := service.NewURLService(repo)

	handler := handler.NewURLHandler(service)

	router := gin.Default()

	router.POST("/api/v1/urls", handler.Create)

	router.GET("/:code", handler.Redirect)

	router.Run(":8080")
}

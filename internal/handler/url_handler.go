package handler

import (
	"fmt"
	"net/http"

	"github.com/farmix2003/url-shortener/internal/service"
	"github.com/gin-gonic/gin"
)

type URLHandler struct {
	service *service.URLService
}

func NewURLHandler(service *service.URLService) *URLHandler {
	return &URLHandler{
		service: service,
	}
}

func (h *URLHandler) Create(ctx *gin.Context) {
	var req CreateURLRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	code, err := h.service.Create(ctx.Request.Context(), req.URL)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusCreated, CreateURLResponse{
		ShortCode: code,
	})
}

func (h *URLHandler) Redirect(c *gin.Context) {

	code := c.Param("code")

	url, err := h.service.Get(
		c.Request.Context(),
		code,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "url not found",
		})
		return
	}

	if err := h.service.IncrementClicks(c.Request.Context(), code); err != nil {
		fmt.Printf("gin.Logger(): %v\n", gin.Logger())
	}

	c.Redirect(http.StatusFound, url)
}

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tranvantuan81/bookmark-management/internal/service"
)

// ShortenLink defines the interface for the shorten link HTTP handler.
type ShortenLink interface {
	CreateShortenLink(c *gin.Context)
}

type shortenLink struct {
	svc service.ShortenURL
}

// NewShortenLink creates a new instance of the ShortenLink handler.
func NewShortenLink(svc service.ShortenURL) ShortenLink {
	return &shortenLink{
		svc: svc,
	}
}

type shortenLinkInput struct {
	Exp int64  `json:"exp" binding:"required,gt=0,lte=604800"`
	URL string `json:"url" binding:"required,url"`
}

type shortenLinkOutput struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CreateShortenLink handles the HTTP request to create a shortened link for a given URL.
// @Summary      Generate a shortened link for a given URL
// @Description  Generate a shortened link for a given URL
// @Tags link
// @Accept       application/json
// @Produce      application/json
// @Param        input  body      shortenLinkInput  true  "Input URL"
// @Success      200  {object}  map[string]string "message"
// @Failure      500  {object}  string "Internal server error"
// @Router       /v1/links/shorten [post]
func (h *shortenLink) CreateShortenLink(c *gin.Context) {
	// lay input
	input := &shortenLinkInput{}
	if err := c.ShouldBindJSON(input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	// call service
	code, err := h.svc.CreateShortenLink(c.Request.Context(), input.URL, input.Exp)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	// return resp
	c.JSON(http.StatusOK, &shortenLinkOutput{
		Code:    code,
		Message: "Shortened link created successfully",
	})
}

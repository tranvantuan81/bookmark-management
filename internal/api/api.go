package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/tranvantuan81/bookmark-management/docs"
	"github.com/tranvantuan81/bookmark-management/internal/handler"
	"github.com/tranvantuan81/bookmark-management/internal/repository"
	"github.com/tranvantuan81/bookmark-management/internal/service"
)

// Engine defines the interface for the HTTP engine.
type Engine interface {
	// Start runs the HTTP engine on the configured application port.
	Start() error
	// ServeHTTP handles an HTTP request using the configured Gin engine.
	ServeHTTP(http.ResponseWriter, *http.Request)
}

type engine struct {
	app         *gin.Engine
	cfg         *Config
	redisClient *redis.Client
}

// NewEngine creates and configures an HTTP engine and its routes.
func NewEngine(cfg *Config, redisClient *redis.Client) Engine {
	e := &engine{
		app:         gin.Default(),
		cfg:         cfg,
		redisClient: redisClient,
	}
	e.initRoutes()
	return e
}

// ServeHTTP handles an HTTP request using the configured Gin engine.
func (e *engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	e.app.ServeHTTP(w, req)
}

// Start runs the HTTP engine on the configured application port.
func (e *engine) Start() error {
	return e.app.Run(fmt.Sprintf(":%d", e.cfg.AppPort))
}

// initRoutes initializes the HTTP routes for the engine.
func (e *engine) initRoutes() {

	pingRepo := repository.NewPing(e.redisClient)
	healthCheckSvc := service.NewHealthCheck(e.cfg.AppName, e.cfg.InstanceID, pingRepo)
	healthCheckHandler := handler.NewHealthCheck(healthCheckSvc)

	urlStorageRepo := repository.NewURLStorage(e.redisClient)
	shortenURLSvc := service.NewShortenURL(urlStorageRepo)
	shortenURLHandler := handler.NewShortenLink(shortenURLSvc)

	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	e.app.GET("/health-check", healthCheckHandler.Check)
	e.app.POST("/v1/links/shorten", shortenURLHandler.CreateShortenLink)
}

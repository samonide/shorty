package main

import (
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"urlshort/internal"
)

var db *gorm.DB

func main() {
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	database, err := gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := database.AutoMigrate(&internal.Link{}); err != nil {
		log.Fatal(err)
	}
	if err := database.AutoMigrate(&internal.Click{}); err != nil {
		log.Fatal(err)
	}
	db = database

	rand.Seed(time.Now().UnixNano())

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	origins := os.Getenv("FRONTEND_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173"
	}
	originList := strings.Split(origins, ",")
	r.Use(cors.New(cors.Config{
		AllowOrigins:     originList,
		AllowMethods:     []string{"GET", "POST", "OPTIONS", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Content-Type"},
		ExposeHeaders:    []string{"X-RateLimit-Remaining"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	pprof.RouteRegister(r, "pprof")

	// Base URL for generated short links
	baseURL := os.Getenv("SHORT_BASE_URL")
	if baseURL == "" {
		// derive from port (assumes http)
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		baseURL = "http://localhost:" + port
	}
	env := &internal.Env{DB: db, V: validator.New(), BaseURL: baseURL}
	limiter := internal.NewLimiter(10, 5, 30*time.Second)
	api := r.Group("/api")
	{
		api.POST("/shorten", limiter.Middleware(), env.CreateLink)
		api.GET("/links", env.ListLinks)
		api.GET("/links/:code", env.GetLink)
		api.PATCH("/links/:code", env.UpdateLink)
		api.DELETE("/links/:code", env.DeleteLink)
		api.GET("/links/:code/stats", env.LinkStats)
		api.GET("/links/:code/clicks", env.LinkClicks)
	}

	// redirect route must be last to avoid shadowing other paths
	r.GET("/:code", env.Redirect)

	r.GET("/", func(c *gin.Context) { c.JSON(200, gin.H{"service": "urlshort", "status": "ok"}) })

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("listening on", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

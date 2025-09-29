package main

import (
	"portfolio/internal/adapters"
	"portfolio/internal/adapters/repositories"
	"portfolio/internal/usecases"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize repository
	repo := repository.NewInMemoryEvidenceRepository()

	// Initialize use case
	evidenceUseCase := &usecase.EvidenceUseCase{Repo: repo}

	// Initialize HTTP handler
	evidenceHandler := &http.EvidenceHandler{UseCase: evidenceUseCase}

	// Create a Gin router
	r := gin.Default()

	// Serve HTML templates
	r.LoadHTMLGlob("templates/*")

	// Serve static files
	r.Static("/static", "./static")

	// Serve the home page
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	// Serve the submit evidence page
	r.GET("/submit", func(c *gin.Context) {
		c.HTML(200, "submit.html", nil)
	})

	// Serve the list evidence page
	r.GET("/list", func(c *gin.Context) {
		c.HTML(200, "list.html", nil)
	})

	// Define API routes
	r.GET("/list/api", evidenceHandler.ListEvidence)
	r.POST("/submit/api", evidenceHandler.SubmitEvidence)

	// Start the server
	r.Run(":3000")
}

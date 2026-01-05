package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Tour model
type Tour struct {
	ID          int    `json:"id"`
	Title       string `json:"title" binding:"required"`
	Location    string `json:"location" binding:"required"`
	Price       int    `json:"price" binding:"required"`
	Description string `json:"description"`
}

// In-memory storage (like a mini database)
var tours = []Tour{
	{ID: 1, Title: "Sundarbans Tour", Location: "Khulna", Price: 7000, Description: "Mangrove forest adventure"},
	{ID: 2, Title: "Bandarban Trek", Location: "Bandarban", Price: 6000, Description: "Hill track journey"},
}

var currentID = 3 // To generate unique IDs

func main() {
	r := gin.Default()

	// ✅ Root route - Welcome message
	r.GET("/", homePage)

	// Other routes
	r.GET("/tours", getTours)
	r.POST("/tours", createTour)
	r.GET("/tours/:id", getTourByID)
	r.PUT("/tours/:id", updateTour)
	r.DELETE("/tours/:id", deleteTour)

	// Start server
	println("🚀 Server running on http://localhost:8080")
	r.Run(":8080")
}

// ✅ New: Root route handler
func homePage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "🏝️ Welcome to PH Tour Management API!",
		"status":  "success",
		"routes": gin.H{
			"get_all_tours":  "GET    /tours",
			"get_tour_by_id": "GET    /tours/:id",
			"create_tour":    "POST   /tours",
			"update_tour":    "PUT    /tours/:id",
			"delete_tour":    "DELETE /tours/:id",
		},
	})
}

// GET /tours - Get all tours
func getTours(c *gin.Context) {
	c.JSON(http.StatusOK, tours)
}

// POST /tours - Create a new tour
func createTour(c *gin.Context) {
	var newTour Tour
	if err := c.ShouldBindJSON(&newTour); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Assign new ID
	newTour.ID = currentID
	currentID++

	tours = append(tours, newTour)
	c.JSON(http.StatusCreated, newTour)
}

// GET /tours/:id - Get a single tour
func getTourByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for _, tour := range tours {
		if tour.ID == id {
			c.JSON(http.StatusOK, tour)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Tour not found"})
}

// PUT /tours/:id - Update a tour
func updateTour(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var updatedTour Tour
	if err := c.ShouldBindJSON(&updatedTour); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, tour := range tours {
		if tour.ID == id {
			updatedTour.ID = id // Ensure ID remains same
			tours[i] = updatedTour
			c.JSON(http.StatusOK, updatedTour)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Tour not found"})
}

// DELETE /tours/:id - Delete a tour
func deleteTour(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for i, tour := range tours {
		if tour.ID == id {
			tours = append(tours[:i], tours[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Tour deleted successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Tour not found"})
}
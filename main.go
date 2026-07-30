package main

import (
	"go-rest-api/config"
	"go-rest-api/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	gin.SetMode(gin.ReleaseMode)

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	redis := config.InitRedis()
	config.InitViper()

	db := config.InitDatabase()

	routes.Route(r, db, redis)

	log.Println("Server berjalan di port 1223")
	if err := r.Run(":1223"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

// Define a simple GET endpoint
// r.GET("/ping", func(c *gin.Context) {
// 	// Return JSON response
// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "pong",
// 	})
// })

// r.GET("/user", func(c *gin.Context) {
// 	// Return JSON response
// 	name := c.Query("name")
// 	city := c.Query("city")
// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "Hai,saya " + name + ", berasal dari " + city,
// 	})
// })

// r.POST("/user", func(c *gin.Context) {

// 	var user struct {
// 		Name string `json:"name"`
// 		Age  int    `json:"age"`
// 	}

// 	if err := c.ShouldBindJSON(&user); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": err.Error(),
// 		})

// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"success": true,
// 		"data":    user,
// 	})
// })

// r.PUT("/user/:id", func(c *gin.Context) {

// 	id := c.Param("id")

// 	var message string = "Data dengan id " + id + " berhasil di ubah"

// 	if id == "1337" {
// 		message = "Kamu hengker"
// 	}

// 	var user struct {
// 		Name string `json:"name"`
// 		Age  int    `json:"age"`
// 	}

// 	if err := c.ShouldBindJSON(&user); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": err.Error(),
// 		})

// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"success": true,
// 		"message": message,
// 		"data":    user,
// 	})
// })

// r.DELETE("/user/:id", func(c *gin.Context) {

// 	id := c.Param("id")

// 	var message string = "Data dengan id " + id + " berhasil di hapus"

// 	if id == "1337" {
// 		message = "Kamu hengker"
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"success": true,
// 		"message": message,
// 	})
// })

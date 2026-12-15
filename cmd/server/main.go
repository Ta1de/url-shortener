package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := runMigrations(os.Getenv("DATABASE_URL")); err != nil {
		log.Fatal("Migration failed: ", err)
	}

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("server starting on: 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

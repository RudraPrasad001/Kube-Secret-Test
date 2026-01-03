package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Message struct {
	Message  string `json:"message"`
	SideNote string `json:"side-note"`
	Secret   string `json:"secret"`
	URL      string `json:"url"`
}

func main() {
	godotenv.Load(".env")
	secret := os.Getenv("secret")
	url := os.Getenv("url")
	router := gin.Default()
	msg := Message{
		Message:  "Hello",
		SideNote: "Yup,This is Gin",
		Secret:   secret,
		URL:      url,
	}
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"Ha": msg})
	})
	router.Run(":6969")
}

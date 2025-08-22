package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"ai-workflow-assistant/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	r := gin.Default()
	r.Any("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.POST("/webhook", handleWebhook)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}

func handleWebhook(c *gin.Context) {
	body := c.PostForm("payload")
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	action := payload["action"]
	if action == "opened" || action == "synchronize" {
		pr, ok := payload["pull_request"].(map[string]interface{})
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pull_request object"})
			return
		}
		repo := payload["repository"].(map[string]interface{})["full_name"].(string)
		prNumber := int(pr["number"].(float64))
		prURL := pr["url"].(string)
		log.Println("Pull Request:", prURL)

		diffText, err := utils.GetPRDiff(prURL)
		if err != nil {
			log.Println("Error fetching PR diff:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		summary, err := utils.SummarizeDiff(diffText)
		if err != nil {
			log.Println("Error summarizing diff:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		log.Println(summary)
		description := "**AI Summary:**\n" + summary
		if err := utils.UpdatePRDescription(repo, prNumber, description, os.Getenv("GITHUB_TOKEN")); err != nil {
			log.Println("Error updating PR description:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		log.Printf("Processed PR #%d in %s", prNumber, repo)
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

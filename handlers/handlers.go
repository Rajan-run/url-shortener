package handlers 

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"url-shortener/models"
	"url-shortener/config"
	"url-shortener/utils"
	"time"
)

func ShortenURL(c *gin.Context){
	var request struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or missing URL"})
		return
	}

	shortCode := utils.GenerateShortCode()

	urlRecord := models.URL{
		ShortCode: shortCode,
		Original: request.URL,
	}

	if err := config.DB.Create(&urlRecord).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save URL"})
		return 
	}

	c.JSON(http.StatusCreated, gin.H{
		"short_code": shortCode,
		"original_url": request.URL, 
		"short_url": "http://localhost:8080/" + shortCode,
	})
}


func ExpandURL (c *gin.Context){
shortCode := c.Param("shortCode")

var urlRecord models.URL 
if err := config.DB.Where("short_code = ?", shortCode).First(&urlRecord).Error; err != nil {
	c.JSON(http.StatusNotFound, gin.H{"error" : "Short URL not found"})
	return
}

config.DB.Model(&urlRecord).Update("click_count", urlRecord.ClickCount + 1)


c.Redirect(http.StatusMovedPermanently, urlRecord.Original)

}

func GetURLStats(c *gin.Context) {
	shortCode := c.Param("shortCode")

	var urlRecord models.URL 
	if err := config.DB.Where("short_code = ?", shortCode).First(&urlRecord).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return 
	}

	daysSinceCreated := int(time.Since(urlRecord.CreatedAt).Hours()/24)

	c.JSON(http.StatusOK, gin.H{
		"short_code":           urlRecord.ShortCode,
		"original_url":         urlRecord.Original,
		"total_clicks":         urlRecord.ClickCount,
		"created_at":           urlRecord.CreatedAt,
		"updated_at":           urlRecord.UpdatedAt,
		"days_since_created":   daysSinceCreated,
		"short_url":            "http://localhost:8080/" + shortCode,
		"status":               "active",
	})
}
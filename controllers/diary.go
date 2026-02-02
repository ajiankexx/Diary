package controllers

import (
	"net/http"

	"diary-app/config"
	"diary-app/models"

	"github.com/gin-gonic/gin"
)

type CreateDiaryInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Mood    string `json:"mood"`
}

type UpdateDiaryInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Mood    string `json:"mood"`
}

func CreateDiary(c *gin.Context) {
	var input CreateDiaryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Helper to get user ID from context (set by middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	diary := models.Diary{
		Title:   input.Title,
		Content: input.Content,
		Mood:    input.Mood,
		UserID:  uint(userID.(float64)), // Claims often unmarshal numbers as float64
	}

	if err := config.DB.Create(&diary).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": diary})
}

func FindDiaries(c *gin.Context) {
	var diaries []models.Diary
	userID, _ := c.Get("user_id")

	// Pagination or just basic list
	config.DB.Where("user_id = ?", userID).Find(&diaries)
	c.JSON(http.StatusOK, gin.H{"data": diaries})
}

func FindDiary(c *gin.Context) {
	var diary models.Diary
	userID, _ := c.Get("user_id")

	if err := config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&diary).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": diary})
}

func UpdateDiary(c *gin.Context) {
	var diary models.Diary
	userID, _ := c.Get("user_id")

	if err := config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&diary).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found"})
		return
	}

	var input UpdateDiaryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Model(&diary).Updates(models.Diary{Title: input.Title, Content: input.Content, Mood: input.Mood})
	c.JSON(http.StatusOK, gin.H{"data": diary})
}

func DeleteDiary(c *gin.Context) {
	var diary models.Diary
	userID, _ := c.Get("user_id")

	if err := config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&diary).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found"})
		return
	}

	config.DB.Delete(&diary)
	c.JSON(http.StatusOK, gin.H{"data": true})
}

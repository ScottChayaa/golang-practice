package demo

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func IfElse(c *gin.Context) {
	score, err := strconv.Atoi(c.Query("score"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "score must be an integer"})
		return
	}
	if score < 0 || score > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "score must be between 0 and 100"})
		return
	}

	var grade string
	if score >= 90 {
		grade = "A"
	} else if score >= 80 {
		grade = "B"
	} else if score >= 70 {
		grade = "C"
	} else if score >= 60 {
		grade = "D"
	} else {
		grade = "F"
	}

	c.JSON(http.StatusOK, gin.H{
		"score":  score,
		"grade":  grade,
		"passed": score >= 60,
	})
}

func Switch(c *gin.Context) {
	day, err := strconv.Atoi(c.Query("day"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "day must be an integer"})
		return
	}

	var dayName string
	switch day {
	case 1:
		dayName = "Monday"
	case 2:
		dayName = "Tuesday"
	case 3:
		dayName = "Wednesday"
	case 4:
		dayName = "Thursday"
	case 5:
		dayName = "Friday"
	case 6:
		dayName = "Saturday"
	case 7:
		dayName = "Sunday"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "day must be between 1 and 7"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"day":       day,
		"dayName":   dayName,
		"isWeekend": day == 6 || day == 7,
	})
}

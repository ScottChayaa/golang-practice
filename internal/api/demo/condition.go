package demo

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ifElseQuery struct {
	Score *int `form:"score" binding:"required,gte=0,lte=100"`
}

type switchQuery struct {
	Day *int `form:"day" binding:"required,gte=1,lte=7"`
}

func IfElse(c *gin.Context) {
	var query ifElseQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "score must be an integer between 0 and 100"})
		return
	}

	score := *query.Score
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
	var query switchQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "day must be an integer between 1 and 7"})
		return
	}
	day := *query.Day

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
		c.JSON(http.StatusBadRequest, gin.H{"error": "day must be an integer between 1 and 7"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"day":       day,
		"dayName":   dayName,
		"isWeekend": day == 6 || day == 7,
	})
}

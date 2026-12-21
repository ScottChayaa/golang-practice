package demo

import (
	"net/http"

	"golang-practice/internal/api/response"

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
		response.InvalidQuery(c, err, query)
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
		response.InvalidQuery(c, err, query)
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
		response.BadRequest(
			c,
			"INVALID_QUERY",
			"Query parameters are invalid",
			response.ErrorDetail{Field: "day", Message: "must be between 1 and 7"},
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"day":       day,
		"dayName":   dayName,
		"isWeekend": day == 6 || day == 7,
	})
}

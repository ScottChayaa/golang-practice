package api

import (
	"net/http"

	"golang-practice/internal/service"

	"github.com/gin-gonic/gin"
)

type cumulativeQuery struct {
	Start *int `form:"start" binding:"required"`
	End   *int `form:"end" binding:"required"`
}

func getCumulative(c *gin.Context) {
	var query cumulativeQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start and end must be provided as integers"})
		return
	}
	start, end := *query.Start, *query.End
	if start > end {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start must be less than or equal to end"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"start":  start,
		"end":    end,
		"result": service.SumRange(start, end),
	})
}

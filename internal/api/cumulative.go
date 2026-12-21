package api

import (
	"net/http"

	"golang-practice/internal/api/response"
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
		response.InvalidQuery(c, err, query)
		return
	}
	start, end := *query.Start, *query.End
	if start > end {
		response.BadRequest(
			c,
			"INVALID_RANGE",
			"Query parameters are invalid",
			response.ErrorDetail{Field: "end", Message: "must be greater than or equal to start"},
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"start":  start,
		"end":    end,
		"result": service.SumRange(start, end),
	})
}

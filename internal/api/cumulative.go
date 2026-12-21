package api

import (
	"net/http"
	"strconv"

	"golang-practice/internal/service"

	"github.com/gin-gonic/gin"
)

func getCumulative(c *gin.Context) {
	start, err := strconv.Atoi(c.Query("start"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start must be an integer"})
		return
	}

	end, err := strconv.Atoi(c.Query("end"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end must be an integer"})
		return
	}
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

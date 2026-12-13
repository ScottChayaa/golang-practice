package api

import (
	"fmt"
	"net/http"
	"strconv"

	"golang-practice/internal/service"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from Gin!",
		})
	})

	router.GET("/api/demo", demo)

	router.GET("/api/cumulative", getCumulative)

	return router
}

func demo(c *gin.Context) {
	// Intialized with values
	var x [5]int = [5]int{10, 20, 30, 40, 50}
	// x := [5]int {10, 20, 30, 40, 50}
	// Partial assignment
	// var y [5]int = [5]int{10, 20, 30}
	var total float64 = 0
	for i := 0; i < len(x); i++ {
		total += float64(x[i])
	}

	result := fmt.Sprintf("Average value in arr x = %v", total/float64(len(x)))

	c.JSON(http.StatusOK, gin.H{
		"message": result,
	})
}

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

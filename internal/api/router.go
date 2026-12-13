package api

import (
	"fmt"
	"net/http"
	"slices"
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

	router.GET("/api/demo", demo2)

	router.GET("/api/cumulative", getCumulative)

	return router
}

func demo(c *gin.Context) {
	// Intialized with values
	var x [5]int = [...]int{10, 20, 30, 40, 50}
	// x := [5]int {10, 20, 30, 40, 50}

	// var y [3]string = [3]string{"Hello", "World", "!"}

	var total float64 = 0
	for i := 0; i < len(x); i++ {
		total += float64(x[i])
	}

	result := fmt.Sprintf("Average value in arr x = %v", total/float64(len(x)))

	c.JSON(http.StatusOK, gin.H{
		"message": result,
	})
}

func demo2(c *gin.Context) {
	arr := [5]float64{1, 33, 3, 4, 22}
	slice1 := arr[1 : len(arr)-2] // Slicing the array
	slice2 := append(slice1, 4, 5)
	slice3 := make([]float64, len(slice2))
	copy(slice3, slice2)               // Copying the slice
	slice4 := slices.Delete(slice3, 2) // 刪除索引範圍 [2, 3)，也就是只刪除索引 2

	c.JSON(http.StatusOK, gin.H{
		"slice1": slice1,
		"slice2": slice2,
		"slice3": slice3,
		"slice4": slice4,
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

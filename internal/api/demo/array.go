package demo

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

func Ary1(c *gin.Context) {
	x := [5]int{10, 20, 30, 40, 50}

	var total float64
	for i := 0; i < len(x); i++ {
		total += float64(x[i])
	}

	result := fmt.Sprintf("Average value in arr x = %v", total/float64(len(x)))

	c.JSON(http.StatusOK, gin.H{
		"message": result,
	})
}

func Ary2(c *gin.Context) {
	arr := [5]float64{1, 33, 3, 4, 22}
	slice1 := arr[1 : len(arr)-2]
	slice2 := append(slice1, 4, 5)
	slice3 := make([]float64, len(slice2))
	copy(slice3, slice2)
	slice4 := slices.Delete(slice3, 2, 3)

	c.JSON(http.StatusOK, gin.H{
		"slice1": slice1,
		"slice2": slice2,
		"slice3": slice3,
		"slice4": slice4,
	})
}

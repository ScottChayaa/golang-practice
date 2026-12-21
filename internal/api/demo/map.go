package demo

import (
	"fmt"
	"maps"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

func Map1(c *gin.Context) {
	var ageOfHeros = map[string]int{
		"IronMan":    30,
		"Dr.Strange": 45,
	}

	mp := make(map[string]int)
	mp["haren"] = 1

	c.JSON(http.StatusOK, gin.H{
		"ageOfHeros": ageOfHeros,
		"length":     len(ageOfHeros),
		"mp":         mp,
	})
}

func Map2(c *gin.Context) {
	mp := make(map[string]int)
	mp["haren"] = 1
	mp["jimmy"] = 2
	mp["alison"] = 3
	mp["jim"] = -1

	beforeDelete := maps.Clone(mp)
	lengthBeforeDelete := len(mp)
	delete(mp, "jim")

	c.JSON(http.StatusOK, gin.H{
		"beforeDelete":       beforeDelete,
		"afterDelete":        mp,
		"lengthBeforeDelete": lengthBeforeDelete,
		"lengthAfterDelete":  len(mp),
	})
}

// Map3 示範將函式存入 map 並依 key 呼叫。
// rangeResult 使用未排序的 map 迭代順序；sortedResult 則先排序 keys，確保輸出順序固定。
func Map3(c *gin.Context) {
	var operation = make(map[string]func(a, b int) int)
	operation["add"] = func(a, b int) int {
		return a + b
	}
	operation["minus"] = func(a, b int) int {
		return a - b
	}
	operation["multiply"] = func(a, b int) int {
		return a * b
	}
	operation["divide"] = func(a, b int) int {
		return a / b
	}

	// rangeResult 使用未排序的 map 迭代順序
	rangeResults := make([]string, 0, len(operation))
	for k, operationFunc := range operation {
		rangeResults = append(rangeResults, fmt.Sprintf("%s(3,9) = %d \n", k, operationFunc(3, 9)))
	}

	// sortedResult 先排序 keys，確保輸出順序固定
	keys := make([]string, 0, len(operation))
	for k := range operation {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	sortedResults := make([]string, 0, len(keys))
	for _, k := range keys {
		sortedResults = append(sortedResults, fmt.Sprintf("%s(3,9) = %d \n", k, operation[k](3, 9)))
	}

	c.JSON(http.StatusOK, gin.H{
		"rangeResult":  strings.Join(rangeResults, ""),
		"sortedResult": strings.Join(sortedResults, ""),
	})
}

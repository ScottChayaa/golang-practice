package demo

import (
	"maps"
	"net/http"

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

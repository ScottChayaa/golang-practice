package api

import (
	"net/http"

	"golang-practice/internal/api/demo"
	"golang-practice/internal/service"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	router := gin.Default()
	orders := &orderHandler{store: service.NewOrderStore()}

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from Gin!",
		})
	})

	router.GET("/api/demo/ary1", demo.Ary1)
	router.GET("/api/demo/ary2", demo.Ary2)
	router.GET("/api/demo/map1", demo.Map1)
	router.GET("/api/demo/map2", demo.Map2)
	router.GET("/api/demo/map3", demo.Map3)
	router.GET("/api/demo/if-else", demo.IfElse)
	router.GET("/api/demo/switch", demo.Switch)
	router.GET("/api/demo/cumulative", demo.Cumulative)

	router.POST("/api/orders", orders.create)

	return router
}

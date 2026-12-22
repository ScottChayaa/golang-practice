package demo

import (
	"net/http"

	"golang-practice/internal/api/response"
	"golang-practice/internal/service"

	"github.com/gin-gonic/gin"
)

// Go Struct Tag 是寫在 struct 欄位後面的字串，用來附加欄位的描述資訊。Go 本身不會自動替它賦予意義；像 Gin、JSON 編碼器等工具會讀取 tag，決定如何處理欄位。
type cumulativeQuery struct {
	// *int 可以允許 nil 值，這樣 Gin 就能判斷使用者是否有提供該參數。binding:"required" 會要求使用者必須提供該參數，否則會回傳錯誤。
	Start *int `form:"start" binding:"required"`
	End   *int `form:"end" binding:"required"`
}

func Cumulative(c *gin.Context) {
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

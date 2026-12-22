package api

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// 將自訂規則註冊到 Gin 使用的 validator，之後就能寫在 binding tag 裡。
func init() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		panic("unexpected validator engine")
	}
	if err := v.RegisterValidation("notblank", notBlank); err != nil {
		panic(err)
	}
	if err := v.RegisterValidation("trimmin", trimMin); err != nil {
		panic(err)
	}
}

// notBlank 對應 binding:"notblank"，拒絕只有空白字元的字串。
func notBlank(fl validator.FieldLevel) bool {
	return strings.TrimSpace(fl.Field().String()) != ""
}

// trimMin 對應 binding:"trimmin=3"，先去除前後空白再檢查最少字數；fl.Param() 會取得 "3"。
func trimMin(fl validator.FieldLevel) bool {
	minimum, err := strconv.Atoi(fl.Param())
	if err != nil {
		panic(err)
	}
	return utf8.RuneCountInString(strings.TrimSpace(fl.Field().String())) >= minimum
}

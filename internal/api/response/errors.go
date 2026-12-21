package response

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type errorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func BadRequest(c *gin.Context, code, message string, details ...ErrorDetail) {
	if details == nil {
		details = []ErrorDetail{}
	}

	c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{
		Error: errorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func InvalidQuery(c *gin.Context, err error, query any) {
	details := validationDetails(err, query, c.Request.URL.Query())
	if len(details) == 0 {
		details = []ErrorDetail{{Field: "query", Message: "contains an invalid value"}}
	}

	BadRequest(c, "INVALID_QUERY", "Query parameters are invalid", details...)
}

func validationDetails(err error, query any, queryValues url.Values) []ErrorDetail {
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		details := make([]ErrorDetail, 0, len(validationErrors))
		for _, validationError := range validationErrors {
			details = append(details, ErrorDetail{
				Field:   formFieldName(query, validationError.StructField()),
				Message: validationMessage(validationError),
			})
		}
		return details
	}

	if numberError, ok := errors.AsType[*strconv.NumError](err); ok {
		if field := invalidIntegerField(query, numberError, queryValues); field != "" {
			return []ErrorDetail{{Field: field, Message: "must be an integer"}}
		}
	}

	return nil
}

func validationMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "is required"
	case "gte":
		return "must be greater than or equal to " + err.Param()
	case "gt":
		return "must be greater than " + err.Param()
	case "lte":
		return "must be less than or equal to " + err.Param()
	case "lt":
		return "must be less than " + err.Param()
	case "oneof":
		return "must be one of the allowed values"
	default:
		return "is invalid"
	}
}

func formFieldName(query any, structField string) string {
	field, ok := queryField(query, structField)
	if !ok {
		return strings.ToLower(structField)
	}

	name, _, _ := strings.Cut(field.Tag.Get("form"), ",")
	if name == "" || name == "-" {
		return strings.ToLower(structField)
	}
	return name
}

func invalidIntegerField(query any, numberError *strconv.NumError, queryValues url.Values) string {
	t := reflect.TypeOf(query)
	if t == nil {
		return ""
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}

	for field := range t.Fields() {
		fieldType := field.Type
		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		if fieldType.Kind() < reflect.Int || fieldType.Kind() > reflect.Int64 {
			continue
		}

		name := formFieldName(query, field.Name)
		if numberError.Func == "ParseInt" && queryValues.Get(name) == numberError.Num {
			return name
		}
	}
	return ""
}

func queryField(query any, name string) (reflect.StructField, bool) {
	t := reflect.TypeOf(query)
	if t == nil {
		return reflect.StructField{}, false
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return reflect.StructField{}, false
	}
	return t.FieldByName(name)
}

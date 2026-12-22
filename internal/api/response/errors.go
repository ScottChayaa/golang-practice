package response

import (
	"encoding/json"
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
	writeError(c, http.StatusBadRequest, code, message, details...)
}

func Conflict(c *gin.Context, code, message string, details ...ErrorDetail) {
	writeError(c, http.StatusConflict, code, message, details...)
}

func InternalError(c *gin.Context, message string) {
	writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", message)
}

func writeError(c *gin.Context, status int, code, message string, details ...ErrorDetail) {
	if details == nil {
		details = []ErrorDetail{}
	}

	c.AbortWithStatusJSON(status, errorResponse{
		Error: errorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func InvalidQuery(c *gin.Context, err error, query any) {
	details := validationDetails(err, query, c.Request.URL.Query(), "form")
	if len(details) == 0 {
		details = []ErrorDetail{{Field: "query", Message: "contains an invalid value"}}
	}

	BadRequest(c, "INVALID_QUERY", "Query parameters are invalid", details...)
}

func InvalidBody(c *gin.Context, err error, body any) {
	details := validationDetails(err, body, nil, "json")
	if len(details) == 0 {
		if typeError, ok := errors.AsType[*json.UnmarshalTypeError](err); ok && typeError.Field != "" {
			details = []ErrorDetail{{Field: typeError.Field, Message: "has an invalid type"}}
		}
	}
	if len(details) == 0 {
		details = []ErrorDetail{{Field: "body", Message: "contains invalid JSON or values"}}
	}

	BadRequest(c, "INVALID_BODY", "Request body is invalid", details...)
}

func validationDetails(err error, query any, queryValues url.Values, tagName string) []ErrorDetail {
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		details := make([]ErrorDetail, 0, len(validationErrors))
		for _, validationError := range validationErrors {
			details = append(details, ErrorDetail{
				Field:   structFieldName(query, validationError.StructField(), tagName),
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
	tag := err.Tag()
	switch tag {
	case "required", "required_if":
		return "is required"
	case "gte":
		return "must be greater than or equal to " + err.Param()
	case "gt":
		return "must be greater than " + err.Param()
	case "lte":
		return "must be less than or equal to " + err.Param()
	case "lt":
		return "must be less than " + err.Param()
	case "notblank":
		return "must not be blank"
	case "min", "trimmin":
		return "must have at least " + err.Param()
	case "max":
		return "must have at most " + err.Param()
	case "unique":
		return "must not contain duplicates"
	case "email":
		return "must be a valid email address"
	case "url", "http_url":
		return "must be a valid URL"
	case "datetime":
		return "must match the date format " + err.Param()
	case "e164":
		return "must be a valid international phone number"
	case "oneof":
		return "must be one of the allowed values"
	default:
		return "is invalid"
	}
}

func structFieldName(query any, structField, tagName string) string {
	field, ok := queryField(query, structField)
	if !ok {
		return strings.ToLower(structField)
	}

	name, _, _ := strings.Cut(field.Tag.Get(tagName), ",")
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

		name := structFieldName(query, field.Name, "form")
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

package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"golang-practice/internal/api/response"
	"golang-practice/internal/service"

	"github.com/gin-gonic/gin"
)

type createOrderRequest struct {
	OrderID       string   `json:"order_id" binding:"required,notblank,trimmin=3,max=64"`
	ProductName   string   `json:"product_name" binding:"required,notblank,trimmin=2,max=200"`
	CustomerName  string   `json:"customer_name" binding:"required,notblank,trimmin=2,max=100"`
	CustomerEmail string   `json:"customer_email" binding:"required,email"`
	CustomerPhone string   `json:"customer_phone" binding:"required,e164"`
	Quantity      *int     `json:"quantity" binding:"required,gte=1,lte=10000"`
	UnitPrice     *float64 `json:"unit_price" binding:"required,gt=0,lte=1000000"`
	Currency      string   `json:"currency" binding:"required,oneof=USD TWD JPY"`
	Status        string   `json:"status" binding:"required,oneof=pending paid shipped cancelled"`
	DeliveryDate  string   `json:"delivery_date" binding:"required_if=Status shipped,omitempty,datetime=2006-01-02"`
	ProductURL    string   `json:"product_url" binding:"omitempty,http_url"`
	Notes         string   `json:"notes" binding:"max=500"`
	Labels        []string `json:"labels" binding:"omitempty,max=5,unique,dive,min=2,max=20"`
}

// orderHandler 保存 handler 需要的依賴，讓各個 method 都能共用同一個 store。
type orderHandler struct {
	store *service.OrderStore
}

func (h *orderHandler) create(c *gin.Context) {
	var request createOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.InvalidBody(c, err, request)
		return
	}

	order := service.Order{
		OrderID:       strings.TrimSpace(request.OrderID),
		ProductName:   strings.TrimSpace(request.ProductName),
		CustomerName:  strings.TrimSpace(request.CustomerName),
		CustomerEmail: strings.TrimSpace(request.CustomerEmail),
		CustomerPhone: request.CustomerPhone,
		Quantity:      *request.Quantity,
		UnitPrice:     *request.UnitPrice,
		Currency:      request.Currency,
		Status:        request.Status,
		DeliveryDate:  request.DeliveryDate,
		ProductURL:    request.ProductURL,
		Notes:         request.Notes,
		Labels:        request.Labels,
		CreatedAt:     time.Now().UTC(),
	}
	if err := h.store.Create(order); err != nil {
		if errors.Is(err, service.ErrOrderExists) {
			response.Conflict(
				c,
				"ORDER_ID_EXISTS",
				"Order already exists",
				response.ErrorDetail{Field: "order_id", Message: "already exists"},
			)
			return
		}
		response.InternalError(c, "Could not create order")
		return
	}

	c.JSON(http.StatusCreated, order)
}

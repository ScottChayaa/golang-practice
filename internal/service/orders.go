package service

import (
	"errors"
	"sync"
	"time"
)

var ErrOrderExists = errors.New("order already exists")

type Order struct {
	OrderID       string    `json:"order_id"`
	ProductName   string    `json:"product_name"`
	CustomerName  string    `json:"customer_name"`
	CustomerEmail string    `json:"customer_email"`
	CustomerPhone string    `json:"customer_phone"`
	Quantity      int       `json:"quantity"`
	UnitPrice     float64   `json:"unit_price"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
	DeliveryDate  string    `json:"delivery_date,omitempty"`
	ProductURL    string    `json:"product_url,omitempty"`
	Notes         string    `json:"notes,omitempty"`
	Labels        []string  `json:"labels,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type OrderStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewOrderStore() *OrderStore {
	return &OrderStore{
		orders: make(map[string]Order),
	}
}

func (s *OrderStore) Create(order Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[order.OrderID]; exists {
		return ErrOrderExists
	}

	s.orders[order.OrderID] = order
	return nil
}

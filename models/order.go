package models

import "time"

type OrderStatus string

const (
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type OrderItem struct {
	ProductID string  `json:"productId" bson:"productId"`
	Name      string  `json:"name" bson:"name"`
	Image     string  `json:"image" bson:"image"`
	Price     float64 `json:"price" bson:"price"`
	Quantity  int     `json:"quantity" bson:"quantity"`
	Size      string  `json:"size" bson:"size"`
}

type Order struct {
	ID              string      `json:"id,omitempty" bson:"_id,omitempty"`
	Date            time.Time   `json:"date" bson:"date"`
	Status          OrderStatus `json:"status" bson:"status"`
	Items           []OrderItem `json:"items" bson:"items"`
	Total           float64     `json:"total" bson:"total"`
	ShippingAddress string      `json:"shippingAddress" bson:"shippingAddress"`
	PaymentMethod   string      `json:"paymentMethod" bson:"paymentMethod"`
}

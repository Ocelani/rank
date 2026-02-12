package order

import "time"

// Order is the struct for the order
type Order struct {
	ID        string    `json:"id"`
	Price     string    `json:"price"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	OrderStatusCriado          string = "criado"
	OrderStatusEmProcessamento string = "em processamento"
	OrderStatusEnviado         string = "enviado"
	OrderStatusEntregue        string = "entregue"
)

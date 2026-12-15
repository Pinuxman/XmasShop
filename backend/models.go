package main

// Product описывает товар в каталоге магазина.
type Product struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	CategoryLabel string `json:"category_label"`
	Price         int    `json:"price"`
	OldPrice      int    `json:"old_price"`
	Image         string `json:"image"`
	Description   string `json:"description"`
	InStock       bool   `json:"in_stock"`
	Badge         string `json:"badge"`
}

// Promo описывает промокод на скидку.
type Promo struct {
	Code            string `json:"code"`
	DiscountPercent int    `json:"discount_percent"`
	Description     string `json:"description"`
}

// OrderItem описывает позицию внутри оформленного заказа.
type OrderItem struct {
	ProductID int    `json:"product_id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	Quantity  int    `json:"quantity"`
}

// Order описывает оформленный заказ покупателя.
type Order struct {
	ID              string      `json:"id"`
	CustomerName    string      `json:"customer_name"`
	Phone           string      `json:"phone"`
	Email           string      `json:"email"`
	Address         string      `json:"address"`
	Comment         string      `json:"comment"`
	PromoCode       string      `json:"promo_code"`
	Items           []OrderItem `json:"items"`
	Subtotal        int         `json:"subtotal"`
	DiscountPercent int         `json:"discount_percent"`
	DiscountAmount  int         `json:"discount_amount"`
	Total           int         `json:"total"`
	Status          string      `json:"status"`
	CreatedAt       string      `json:"created_at"`
}

// CreateOrderItem описывает товар и его количество в запросе на создание заказа.
type CreateOrderItem struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

// CreateOrderRequest описывает тело POST-запроса /api/orders.
type CreateOrderRequest struct {
	CustomerName string            `json:"customer_name"`
	Phone        string            `json:"phone"`
	Email        string            `json:"email"`
	Address      string            `json:"address"`
	Comment      string            `json:"comment"`
	PromoCode    string            `json:"promo_code"`
	Items        []CreateOrderItem `json:"items"`
}

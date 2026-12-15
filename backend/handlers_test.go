package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupTestHandler создаёт временную директорию с тестовыми JSON-файлами и возвращает HTTP-обработчик.
func setupTestHandler(t *testing.T) (http.Handler, *Storage) {
	t.Helper()

	tempDir := t.TempDir()
	dataDir := filepath.Join(tempDir, "data")
	frontendDir := filepath.Join(tempDir, "frontend")
	assetsDir := filepath.Join(tempDir, "assets")

	for _, dir := range []string{dataDir, frontendDir, assetsDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("не удалось создать директорию %s: %v", dir, err)
		}
	}

	products := []Product{
		{
			ID:            1,
			Name:          "Ель Скандинавская 180 см",
			Category:      "trees",
			CategoryLabel: "Ёлки",
			Price:         7990,
			OldPrice:      9500,
			Image:         "/assets/products/p1.svg",
			Description:   "Пушистая искусственная ель с заснеженными веточками.",
			InStock:       true,
			Badge:         "Хит",
		},
		{
			ID:            2,
			Name:          "Набор стеклянных шаров",
			Category:      "ornaments",
			CategoryLabel: "Ёлочные игрушки",
			Price:         1490,
			OldPrice:      0,
			Image:         "/assets/products/p2.svg",
			Description:   "Классические красные и золотые шары ручной росписи.",
			InStock:       true,
			Badge:         "Новинка",
		},
		{
			ID:            3,
			Name:          "Гирлянда Роса 20 м",
			Category:      "lights",
			CategoryLabel: "Гирлянды",
			Price:         990,
			OldPrice:      1290,
			Image:         "/assets/products/p3.svg",
			Description:   "Тёплый белый свет для уютного новогоднего вечера.",
			InStock:       true,
			Badge:         "-15%",
		},
	}

	promos := []Promo{
		{Code: "NEWYEAR2026", DiscountPercent: 10, Description: "Новогодняя скидка 10%"},
		{Code: "SANTA15", DiscountPercent: 15, Description: "Скидка от Деда Мороза 15%"},
	}

	orders := []Order{
		{
			ID:           "XMAS-1001",
			CustomerName: "Анна Смирнова",
			Phone:        "+7 (999) 111-22-33",
			Email:        "anna@example.com",
			Address:      "г. Москва, ул. Снежная, д. 12",
			PromoCode:    "NEWYEAR2026",
			Items: []OrderItem{
				{ProductID: 1, Name: "Ель Скандинавская 180 см", Price: 7990, Quantity: 1},
			},
			Subtotal:        7990,
			DiscountPercent: 10,
			DiscountAmount:  799,
			Total:           7191,
			Status:          "Собирается на складе",
			CreatedAt:       "2026-12-14 12:00",
		},
	}

	writeTestJSON(t, filepath.Join(dataDir, "products.json"), products)
	writeTestJSON(t, filepath.Join(dataDir, "promos.json"), promos)
	writeTestJSON(t, filepath.Join(dataDir, "orders.json"), orders)

	storage := NewStorage(dataDir)
	return NewMux(storage, frontendDir, assetsDir), storage
}

func writeTestJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("не удалось сериализовать %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("не удалось записать %s: %v", path, err)
	}
}

func TestListProducts(t *testing.T) {
	handler, _ := setupTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/api/products", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}

	var products []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &products); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if len(products) != 3 {
		t.Fatalf("ожидалось 3 товара, получено %d", len(products))
	}
}

func TestListProductsFilterSearchSort(t *testing.T) {
	handler, _ := setupTestHandler(t)

	// Фильтр по категории.
	req := httptest.NewRequest(http.MethodGet, "/api/products?category=ornaments", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var filtered []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &filtered); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != 2 {
		t.Fatalf("ожидался товар с ID 2, получено: %+v", filtered)
	}

	// Поиск по описанию без учёта регистра.
	req = httptest.NewRequest(http.MethodGet, "/api/products?search=УЮТНОГО", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var searched []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &searched); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if len(searched) != 1 || searched[0].ID != 3 {
		t.Fatalf("ожидался товар с ID 3, получено: %+v", searched)
	}

	// Пустой результат поиска должен быть массивом [], а не null.
	req = httptest.NewRequest(http.MethodGet, "/api/products?search=несуществующийтовар", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("ожидался пустой JSON-массив [], получено: %q", rec.Body.String())
	}

	// Сортировка по возрастанию цены.
	req = httptest.NewRequest(http.MethodGet, "/api/products?sort=price_asc", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var asc []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &asc); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if len(asc) != 3 || asc[0].Price != 990 || asc[2].Price != 7990 {
		t.Fatalf("неверная сортировка price_asc: %+v", asc)
	}

	// Сортировка по убыванию цены.
	req = httptest.NewRequest(http.MethodGet, "/api/products?sort=price_desc", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var desc []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &desc); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if len(desc) != 3 || desc[0].Price != 7990 || desc[2].Price != 990 {
		t.Fatalf("неверная сортировка price_desc: %+v", desc)
	}
}

func TestGetProductByID(t *testing.T) {
	handler, _ := setupTestHandler(t)

	// Товар существует.
	req := httptest.NewRequest(http.MethodGet, "/api/products/1", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}
	var product Product
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if product.ID != 1 || product.Name != "Ель Скандинавская 180 см" {
		t.Fatalf("неожиданный товар: %+v", product)
	}

	// Товар не найден.
	req = httptest.NewRequest(http.MethodGet, "/api/products/999", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус 404, получен %d", rec.Code)
	}
}

func TestCheckPromo(t *testing.T) {
	handler, _ := setupTestHandler(t)

	// Валидный промокод в нижнем регистре.
	req := httptest.NewRequest(http.MethodGet, "/api/promo?code=santa15", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}
	var promo Promo
	if err := json.Unmarshal(rec.Body.Bytes(), &promo); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if promo.Code != "SANTA15" || promo.DiscountPercent != 15 {
		t.Fatalf("неожиданный промокод: %+v", promo)
	}

	// Несуществующий промокод.
	req = httptest.NewRequest(http.MethodGet, "/api/promo?code=UNKNOWN", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус 404, получен %d", rec.Code)
	}

	// Пустой промокод.
	req = httptest.NewRequest(http.MethodGet, "/api/promo", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ожидался статус 400, получен %d", rec.Code)
	}
}

func TestCreateOrderSuccessWithPromo(t *testing.T) {
	handler, storage := setupTestHandler(t)

	payload := CreateOrderRequest{
		CustomerName: "Иван Петров",
		Phone:        "+7 (900) 555-44-33",
		Email:        "ivan@example.com",
		Address:      "г. Казань, ул. Баумана, д. 5",
		Comment:      "Домофон 12",
		PromoCode:    "newyear2026",
		Items: []CreateOrderItem{
			{ProductID: 2, Quantity: 2}, // 1490 * 2 = 2980
			{ProductID: 3, Quantity: 1}, // 990 * 1 = 990 -> subtotal = 3970
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("ошибка сериализации: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ожидался статус 201, получен %d: %s", rec.Code, rec.Body.String())
	}

	var created Order
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("ошибка разбора ответа: %v", err)
	}

	if created.ID != "XMAS-1002" {
		t.Errorf("ожидался ID XMAS-1002, получен %s", created.ID)
	}
	if created.Subtotal != 3970 {
		t.Errorf("ожидался subtotal 3970, получен %d", created.Subtotal)
	}
	if created.DiscountPercent != 10 || created.DiscountAmount != 397 || created.Total != 3573 {
		t.Errorf("неверный расчёт скидки: percent=%d amount=%d total=%d",
			created.DiscountPercent, created.DiscountAmount, created.Total)
	}
	if created.PromoCode != "NEWYEAR2026" {
		t.Errorf("ожидался промокод NEWYEAR2026, получен %s", created.PromoCode)
	}
	if created.Status != "Принят в обработку" {
		t.Errorf("неожиданный статус: %s", created.Status)
	}
	if created.CreatedAt == "" {
		t.Error("ожидалась заполненная дата created_at")
	}

	// Проверяем, что заказ сохранился в orders.json.
	saved, err := storage.GetOrderByID("XMAS-1002")
	if err != nil || saved == nil {
		t.Fatalf("заказ XMAS-1002 не найден в хранилище: err=%v", err)
	}
}

func TestCreateOrderValidationErrors(t *testing.T) {
	handler, _ := setupTestHandler(t)

	cases := []struct {
		name string
		req  CreateOrderRequest
	}{
		{
			name: "пустое имя",
			req: CreateOrderRequest{
				Phone:   "+79990000000",
				Address: "Москва",
				Items:   []CreateOrderItem{{ProductID: 1, Quantity: 1}},
			},
		},
		{
			name: "пустая корзина",
			req: CreateOrderRequest{
				CustomerName: "Иван",
				Phone:        "+79990000000",
				Address:      "Москва",
				Items:        []CreateOrderItem{},
			},
		},
		{
			name: "нулевое количество",
			req: CreateOrderRequest{
				CustomerName: "Иван",
				Phone:        "+79990000000",
				Address:      "Москва",
				Items:        []CreateOrderItem{{ProductID: 1, Quantity: 0}},
			},
		},
		{
			name: "несуществующий товар",
			req: CreateOrderRequest{
				CustomerName: "Иван",
				Phone:        "+79990000000",
				Address:      "Москва",
				Items:        []CreateOrderItem{{ProductID: 999, Quantity: 1}},
			},
		},
		{
			name: "неверный промокод",
			req: CreateOrderRequest{
				CustomerName: "Иван",
				Phone:        "+79990000000",
				Address:      "Москва",
				PromoCode:    "BADCODE",
				Items:        []CreateOrderItem{{ProductID: 1, Quantity: 1}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.req)
			req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("ожидался статус 400, получен %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestGetOrderByID(t *testing.T) {
	handler, _ := setupTestHandler(t)

	// Поиск заказа без учёта регистра.
	req := httptest.NewRequest(http.MethodGet, "/api/orders/xmas-1001", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rec.Code)
	}
	var order Order
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatalf("ошибка разбора JSON: %v", err)
	}
	if order.ID != "XMAS-1001" || order.CustomerName != "Анна Смирнова" {
		t.Fatalf("неожиданный заказ: %+v", order)
	}

	// Заказ не найден.
	req = httptest.NewRequest(http.MethodGet, "/api/orders/XMAS-9999", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус 404, получен %d", rec.Code)
	}
}

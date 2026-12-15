package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// APIHandler хранит зависимости HTTP-обработчиков.
type APIHandler struct {
	storage *Storage
}

// NewMux настраивает маршруты API, раздачу статики и middleware логирования.
func NewMux(storage *Storage, frontendDir, assetsDir string) http.Handler {
	h := &APIHandler{storage: storage}
	mux := http.NewServeMux()

	// Маршруты REST API (синтаксис Go 1.22+).
	mux.HandleFunc("GET /api/products", h.handleListProducts)
	mux.HandleFunc("GET /api/products/{id}", h.handleGetProduct)
	mux.HandleFunc("GET /api/promo", h.handleCheckPromo)
	mux.HandleFunc("POST /api/orders", h.handleCreateOrder)
	mux.HandleFunc("GET /api/orders/{id}", h.handleGetOrder)

	// Раздача статических файлов (изображения и фронтенд).
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(assetsDir))))
	mux.Handle("/", http.FileServer(http.Dir(frontendDir)))

	return loggingMiddleware(mux)
}

// writeJSON отправляет JSON-ответ с нужным HTTP-статусом.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ошибка записи JSON-ответа: %v", err)
	}
}

// writeError отправляет JSON-ответ с текстом ошибки.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// handleListProducts возвращает каталог товаров с поддержкой фильтров, поиска и сортировки.
func (h *APIHandler) handleListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.storage.LoadProducts()
	if err != nil {
		log.Printf("ошибка загрузки товаров: %v", err)
		writeError(w, http.StatusInternalServerError, "Не удалось загрузить каталог товаров")
		return
	}

	category := strings.TrimSpace(r.URL.Query().Get("category"))
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
	sortParam := strings.TrimSpace(r.URL.Query().Get("sort"))

	// Инициализируем пустой срез, чтобы JSON всегда возвращал [], а не null.
	result := make([]Product, 0)
	for _, p := range products {
		if category != "" && !strings.EqualFold(category, "all") && !strings.EqualFold(p.Category, category) {
			continue
		}
		if search != "" {
			nameMatch := strings.Contains(strings.ToLower(p.Name), search)
			descMatch := strings.Contains(strings.ToLower(p.Description), search)
			if !nameMatch && !descMatch {
				continue
			}
		}
		result = append(result, p)
	}

	switch sortParam {
	case "price_asc":
		sort.Slice(result, func(i, j int) bool {
			return result[i].Price < result[j].Price
		})
	case "price_desc":
		sort.Slice(result, func(i, j int) bool {
			return result[i].Price > result[j].Price
		})
	}

	writeJSON(w, http.StatusOK, result)
}

// handleGetProduct возвращает один товар по его ID.
func (h *APIHandler) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "Товар не найден")
		return
	}

	product, err := h.storage.GetProductByID(id)
	if err != nil {
		log.Printf("ошибка поиска товара %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Не удалось загрузить товар")
		return
	}
	if product == nil {
		writeError(w, http.StatusNotFound, "Товар не найден")
		return
	}

	writeJSON(w, http.StatusOK, product)
}

// handleCheckPromo проверяет промокод из query-параметра ?code=...
func (h *APIHandler) handleCheckPromo(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		writeError(w, http.StatusBadRequest, "Промокод не найден")
		return
	}

	promo, err := h.storage.FindPromo(code)
	if err != nil {
		log.Printf("ошибка проверки промокода %q: %v", code, err)
		writeError(w, http.StatusInternalServerError, "Не удалось проверить промокод")
		return
	}
	if promo == nil {
		writeError(w, http.StatusNotFound, "Промокод не найден")
		return
	}

	writeJSON(w, http.StatusOK, promo)
}

// handleCreateOrder валидирует и сохраняет новый заказ.
func (h *APIHandler) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректный формат запроса")
		return
	}

	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.TrimSpace(req.Email)
	req.Address = strings.TrimSpace(req.Address)
	req.Comment = strings.TrimSpace(req.Comment)
	req.PromoCode = strings.TrimSpace(req.PromoCode)

	if req.CustomerName == "" {
		writeError(w, http.StatusBadRequest, "Укажите имя получателя")
		return
	}
	if req.Phone == "" {
		writeError(w, http.StatusBadRequest, "Укажите номер телефона")
		return
	}
	if req.Address == "" {
		writeError(w, http.StatusBadRequest, "Укажите адрес доставки")
		return
	}
	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Корзина пуста")
		return
	}

	products, err := h.storage.LoadProducts()
	if err != nil {
		log.Printf("ошибка загрузки товаров при оформлении заказа: %v", err)
		writeError(w, http.StatusInternalServerError, "Не удалось проверить товары")
		return
	}

	productMap := make(map[int]Product, len(products))
	for _, p := range products {
		productMap[p.ID] = p
	}

	orderItems := make([]OrderItem, 0, len(req.Items))
	subtotal := 0
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "Количество товара должно быть больше нуля")
			return
		}
		product, ok := productMap[item.ProductID]
		if !ok {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Товар с ID %d не найден", item.ProductID))
			return
		}
		orderItems = append(orderItems, OrderItem{
			ProductID: product.ID,
			Name:      product.Name,
			Price:     product.Price,
			Quantity:  item.Quantity,
		})
		subtotal += product.Price * item.Quantity
	}

	promoCode := ""
	discountPercent := 0
	if req.PromoCode != "" {
		promo, err := h.storage.FindPromo(req.PromoCode)
		if err != nil {
			log.Printf("ошибка проверки промокода при оформлении заказа: %v", err)
			writeError(w, http.StatusInternalServerError, "Не удалось проверить промокод")
			return
		}
		if promo == nil {
			writeError(w, http.StatusBadRequest, "Промокод не найден")
			return
		}
		promoCode = promo.Code
		discountPercent = promo.DiscountPercent
	}

	discountAmount := subtotal * discountPercent / 100
	total := subtotal - discountAmount

	orderID, err := h.storage.NextOrderID()
	if err != nil {
		log.Printf("ошибка генерации ID заказа: %v", err)
		writeError(w, http.StatusInternalServerError, "Не удалось создать заказ")
		return
	}

	order := Order{
		ID:              orderID,
		CustomerName:    req.CustomerName,
		Phone:           req.Phone,
		Email:           req.Email,
		Address:         req.Address,
		Comment:         req.Comment,
		PromoCode:       promoCode,
		Items:           orderItems,
		Subtotal:        subtotal,
		DiscountPercent: discountPercent,
		DiscountAmount:  discountAmount,
		Total:           total,
		Status:          "Принят в обработку",
		CreatedAt:       time.Now().Format("2006-01-02 15:04"),
	}

	if err := h.storage.SaveOrder(order); err != nil {
		log.Printf("ошибка сохранения заказа: %v", err)
		writeError(w, http.StatusInternalServerError, "Не удалось сохранить заказ")
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

// handleGetOrder возвращает информацию о заказе по его ID.
func (h *APIHandler) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	order, err := h.storage.GetOrderByID(id)
	if err != nil {
		log.Printf("ошибка чтения заказа %q: %v", id, err)
		writeError(w, http.StatusInternalServerError, "Не удалось загрузить заказ")
		return
	}
	if order == nil {
		writeError(w, http.StatusNotFound, "Заказ не найден")
		return
	}

	writeJSON(w, http.StatusOK, order)
}

// statusRecorder перехватывает HTTP-статус ответа для логирования.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware выводит в консоль метод, путь, статус и время обработки запроса.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d (%s)", r.Method, r.URL.RequestURI(), rec.status, time.Since(start).Round(time.Millisecond))
	})
}

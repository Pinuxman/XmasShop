package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// Storage отвечает за чтение и запись JSON-файлов в директории dataDir.
type Storage struct {
	dataDir string
	mu      sync.RWMutex
}

// NewStorage создаёт новое файловое хранилище.
func NewStorage(dataDir string) *Storage {
	return &Storage{dataDir: dataDir}
}

// LoadProducts читает список всех товаров из products.json.
func (s *Storage) LoadProducts() ([]Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.dataDir, "products.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}

	var products []Product
	if err := json.Unmarshal(data, &products); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}
	if products == nil {
		products = []Product{}
	}
	return products, nil
}

// GetProductByID ищет товар по числовому ID. Возвращает nil, если товар не найден.
func (s *Storage) GetProductByID(id int) (*Product, error) {
	products, err := s.LoadProducts()
	if err != nil {
		return nil, err
	}

	for _, p := range products {
		if p.ID == id {
			product := p
			return &product, nil
		}
	}
	return nil, nil
}

// FindPromo ищет промокод в promos.json без учёта регистра и лишних пробелов.
func (s *Storage) FindPromo(code string) (*Promo, error) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return nil, nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.dataDir, "promos.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}

	var promos []Promo
	if err := json.Unmarshal(data, &promos); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}

	for _, p := range promos {
		if strings.EqualFold(strings.TrimSpace(p.Code), trimmed) {
			promo := p
			return &promo, nil
		}
	}
	return nil, nil
}

// LoadOrders читает все заказы из orders.json.
// Если файл отсутствует или пуст, возвращается пустой срез.
func (s *Storage) LoadOrders() ([]Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.loadOrdersLocked()
}

// loadOrdersLocked читает orders.json. Вызывать только под блокировкой s.mu.
func (s *Storage) loadOrdersLocked() ([]Order, error) {
	path := filepath.Join(s.dataDir, "orders.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Order{}, nil
		}
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return []Order{}, nil
	}

	var orders []Order
	if err := json.Unmarshal(data, &orders); err != nil {
		return nil, fmt.Errorf("разбор %s: %w", path, err)
	}
	if orders == nil {
		orders = []Order{}
	}
	return orders, nil
}

// SaveOrder потокобезопасно добавляет новый заказ в orders.json.
func (s *Storage) SaveOrder(order Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	orders, err := s.loadOrdersLocked()
	if err != nil {
		return err
	}

	orders = append(orders, order)

	data, err := json.MarshalIndent(orders, "", "  ")
	if err != nil {
		return fmt.Errorf("сериализация заказов: %w", err)
	}

	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return fmt.Errorf("создание директории %s: %w", s.dataDir, err)
	}

	path := filepath.Join(s.dataDir, "orders.json")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}
	return nil
}

// GetOrderByID ищет заказ по ID без учёта регистра. Возвращает nil, если не найден.
func (s *Storage) GetOrderByID(id string) (*Order, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return nil, nil
	}

	orders, err := s.LoadOrders()
	if err != nil {
		return nil, err
	}

	for _, o := range orders {
		if strings.EqualFold(strings.TrimSpace(o.ID), trimmed) {
			order := o
			return &order, nil
		}
	}
	return nil, nil
}

// NextOrderID генерирует следующий порядковый номер заказа вида XMAS-1001, XMAS-1002 и т.д.
func (s *Storage) NextOrderID() (string, error) {
	orders, err := s.LoadOrders()
	if err != nil {
		return "", err
	}

	maxNum := 1000
	for _, o := range orders {
		upper := strings.ToUpper(strings.TrimSpace(o.ID))
		if !strings.HasPrefix(upper, "XMAS-") {
			continue
		}
		numStr := strings.TrimPrefix(upper, "XMAS-")
		num, err := strconv.Atoi(numStr)
		if err == nil && num > maxNum {
			maxNum = num
		}
	}

	return fmt.Sprintf("XMAS-%d", maxNum+1), nil
}

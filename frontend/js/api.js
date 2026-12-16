/* ==========================================================================
   api.js — Простые функции для запросов к Go-бэкенду через fetch
   ========================================================================== */

/**
 * Вспомогательная функция: разбирает JSON-ответ и выбрасывает понятную ошибку.
 */
async function handleApiResponse(response, defaultErrorMessage) {
  let data = null;
  try {
    data = await response.json();
  } catch (err) {
    // Ответ может быть пустым или не JSON
  }

  if (!response.ok) {
    const message = (data && data.error) ? data.error : defaultErrorMessage;
    throw new Error(message);
  }

  return data;
}

/**
 * Получить список товаров с фильтрами и сортировкой.
 * @param {{ category?: string, search?: string, sort?: string }} params
 */
async function fetchProducts(params) {
  const query = new URLSearchParams();
  if (params && params.category) {
    query.set('category', params.category);
  }
  if (params && params.search) {
    query.set('search', params.search);
  }
  if (params && params.sort) {
    query.set('sort', params.sort);
  }

  const queryString = query.toString();
  const url = queryString ? '/api/products?' + queryString : '/api/products';

  const response = await fetch(url);
  return handleApiResponse(response, 'Не удалось загрузить каталог товаров');
}

/**
 * Получить один товар по его ID.
 * @param {number|string} id
 */
async function fetchProductById(id) {
  const response = await fetch('/api/products/' + encodeURIComponent(id));
  return handleApiResponse(response, 'Не удалось загрузить информацию о товаре');
}

/**
 * Проверить промокод на сервере.
 * @param {string} code
 */
async function checkPromo(code) {
  const cleanCode = (code || '').trim();
  const response = await fetch('/api/promo?code=' + encodeURIComponent(cleanCode));
  return handleApiResponse(response, 'Промокод не найден или недействителен');
}

/**
 * Создать новый заказ.
 * @param {object} orderData
 */
async function createOrder(orderData) {
  const response = await fetch('/api/orders', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(orderData),
  });
  return handleApiResponse(response, 'Не удалось оформить заказ. Проверьте введённые данные');
}

/**
 * Получить заказ по его номеру (например, XMAS-1001).
 * @param {string} id
 */
async function fetchOrderById(id) {
  const cleanId = (id || '').trim();
  const response = await fetch('/api/orders/' + encodeURIComponent(cleanId));
  return handleApiResponse(response, 'Заказ с таким номером не найден');
}

/* ==========================================================================
   cart-storage.js — Работа с корзиной в localStorage, форматирование и тосты
   ========================================================================== */

const CART_STORAGE_KEY = 'xmasshop_cart';

/**
 * Прочитать корзину из localStorage.
 * @returns {Array<{id: number, name: string, price: number, image: string, quantity: number}>}
 */
function getCart() {
  try {
    const raw = localStorage.getItem(CART_STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch (err) {
    return [];
  }
}

/**
 * Сохранить корзину в localStorage и обновить счётчик в шапке.
 * @param {Array} items
 */
function saveCart(items) {
  localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(items));
  updateCartBadge();
}

/**
 * Добавить товар в корзину.
 * @param {{id: number, name: string, price: number, image: string}} product
 * @param {number} qty
 */
function addToCart(product, qty) {
  const amount = typeof qty === 'number' && qty > 0 ? qty : 1;
  const cart = getCart();
  const existing = cart.find(function (item) {
    return item.id === product.id;
  });

  if (existing) {
    existing.quantity += amount;
  } else {
    cart.push({
      id: product.id,
      name: product.name,
      price: product.price,
      image: product.image,
      quantity: amount,
    });
  }

  saveCart(cart);
  showToast('Добавлено в корзину: ' + product.name);
}

/**
 * Изменить количество товара в корзине на delta (+1 или -1).
 * Если количество становится 0 или меньше — товар удаляется.
 * @param {number} productId
 * @param {number} delta
 */
function updateQuantity(productId, delta) {
  const cart = getCart();
  const item = cart.find(function (entry) {
    return entry.id === productId;
  });

  if (!item) return;

  item.quantity += delta;
  if (item.quantity <= 0) {
    removeFromCart(productId);
    return;
  }

  saveCart(cart);
}

/**
 * Удалить товар из корзины по ID.
 * @param {number} productId
 */
function removeFromCart(productId) {
  const cart = getCart().filter(function (item) {
    return item.id !== productId;
  });
  saveCart(cart);
}

/**
 * Полностью очистить корзину.
 */
function clearCart() {
  localStorage.removeItem(CART_STORAGE_KEY);
  updateCartBadge();
}

/**
 * Подсчитать общее количество единиц товаров в корзине.
 * @returns {number}
 */
function getCartCount() {
  return getCart().reduce(function (sum, item) {
    return sum + (item.quantity || 0);
  }, 0);
}

/**
 * Обновить число на бейдже корзины в шапке сайта.
 */
function updateCartBadge() {
  const badge = document.getElementById('cart-badge');
  if (!badge) return;
  const count = getCartCount();
  badge.textContent = String(count);
}

/**
 * Отформатировать цену в рублях, например: 7990 -> "7 990 ₽"
 * @param {number} num
 * @returns {string}
 */
function formatPrice(num) {
  const value = Number(num) || 0;
  return value.toLocaleString('ru-RU') + ' ₽';
}

/**
 * Показать всплывающее уведомление (toast) в правом нижнем углу.
 * @param {string} message
 * @param {'success'|'error'} [type]
 */
function showToast(message, type) {
  let container = document.getElementById('toast-container');
  if (!container) {
    container = document.createElement('div');
    container.id = 'toast-container';
    container.className = 'toast-container';
    document.body.appendChild(container);
  }

  const toast = document.createElement('div');
  toast.className = 'toast' + (type === 'error' ? ' toast--error' : '');
  toast.textContent = message;
  container.appendChild(toast);

  setTimeout(function () {
    toast.style.opacity = '0';
    toast.style.transition = 'opacity 0.25s ease';
    setTimeout(function () {
      toast.remove();
    }, 260);
  }, 2400);
}

// Автоматически обновляем бейдж корзины при загрузке любой страницы
document.addEventListener('DOMContentLoaded', updateCartBadge);

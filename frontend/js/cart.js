/* ==========================================================================
   cart.js — Логика страницы корзины, промокодов и оформления заказа
   ========================================================================== */

(function () {
  // Применённый промокод: { code, discount_percent, description } или null
  let appliedPromo = null;

  // Элементы страницы
  const cartEmpty = document.getElementById('cart-empty');
  const cartContent = document.getElementById('cart-content');
  const cartItemsList = document.getElementById('cart-items-list');
  const clearCartBtn = document.getElementById('clear-cart-btn');

  // Промокод и итоги
  const promoForm = document.getElementById('promo-form');
  const promoInput = document.getElementById('promo-input');
  const applyPromoBtn = document.getElementById('apply-promo-btn');
  const promoMessage = document.getElementById('promo-message');
  const summarySubtotal = document.getElementById('summary-subtotal');
  const summaryDiscountRow = document.getElementById('summary-discount-row');
  const summaryDiscountLabel = document.getElementById('summary-discount-label');
  const summaryDiscount = document.getElementById('summary-discount');
  const summaryTotal = document.getElementById('summary-total');

  // Форма заказа и подтверждение
  const checkoutForm = document.getElementById('checkout-form');
  const checkoutError = document.getElementById('checkout-error');
  const checkoutSubmitBtn = document.getElementById('checkout-submit-btn');
  const orderConfirmation = document.getElementById('order-confirmation');
  const confirmedOrderId = document.getElementById('confirmed-order-id');
  const confirmedOrderTotal = document.getElementById('confirmed-order-total');
  const confirmedOrderLink = document.getElementById('confirmed-order-link');

  /**
   * Перерисовывает корзину и итоговые суммы.
   */
  function renderCart() {
    // Если уже показано подтверждение заказа — ничего не меняем
    if (!orderConfirmation.hidden) return;

    const items = getCart();

    if (items.length === 0) {
      cartContent.hidden = true;
      cartEmpty.hidden = false;
      return;
    }

    cartEmpty.hidden = true;
    cartContent.hidden = false;
    cartItemsList.innerHTML = '';

    let subtotal = 0;

    items.forEach(function (item) {
      const lineTotal = item.price * item.quantity;
      subtotal += lineTotal;

      const row = document.createElement('div');
      row.className = 'cart-item';

      const img = document.createElement('img');
      img.className = 'cart-item-img';
      img.src = item.image;
      img.alt = item.name;

      const info = document.createElement('div');
      info.className = 'cart-item-info';

      const name = document.createElement('h3');
      name.className = 'cart-item-name';
      name.textContent = item.name;

      const unitPrice = document.createElement('div');
      unitPrice.className = 'cart-item-unit-price';
      unitPrice.textContent = formatPrice(item.price) + ' / шт.';

      info.appendChild(name);
      info.appendChild(unitPrice);

      // Кнопки управления количеством (- / qty / +)
      const qtyControl = document.createElement('div');
      qtyControl.className = 'qty-control';

      const decBtn = document.createElement('button');
      decBtn.type = 'button';
      decBtn.className = 'qty-btn';
      decBtn.textContent = '−';
      decBtn.setAttribute('aria-label', 'Уменьшить количество');
      decBtn.addEventListener('click', function () {
        updateQuantity(item.id, -1);
        renderCart();
      });

      const qtyValue = document.createElement('span');
      qtyValue.className = 'qty-value';
      qtyValue.textContent = String(item.quantity);

      const incBtn = document.createElement('button');
      incBtn.type = 'button';
      incBtn.className = 'qty-btn';
      incBtn.textContent = '+';
      incBtn.setAttribute('aria-label', 'Увеличить количество');
      incBtn.addEventListener('click', function () {
        updateQuantity(item.id, 1);
        renderCart();
      });

      qtyControl.appendChild(decBtn);
      qtyControl.appendChild(qtyValue);
      qtyControl.appendChild(incBtn);

      const totalEl = document.createElement('div');
      totalEl.className = 'cart-item-total';
      totalEl.textContent = formatPrice(lineTotal);

      const removeBtn = document.createElement('button');
      removeBtn.type = 'button';
      removeBtn.className = 'remove-btn';
      removeBtn.innerHTML = '&times;';
      removeBtn.setAttribute('aria-label', 'Удалить ' + item.name);
      removeBtn.addEventListener('click', function () {
        removeFromCart(item.id);
        renderCart();
      });

      row.appendChild(img);
      row.appendChild(info);
      row.appendChild(qtyControl);
      row.appendChild(totalEl);
      row.appendChild(removeBtn);

      cartItemsList.appendChild(row);
    });

    updateSummary(subtotal);
  }

  /**
   * Обновляет блок Подытог / Скидка / Итого.
   */
  function updateSummary(subtotal) {
    let discountAmount = 0;

    if (appliedPromo && appliedPromo.discount_percent > 0) {
      discountAmount = Math.floor((subtotal * appliedPromo.discount_percent) / 100);
      summaryDiscountLabel.textContent =
        'Скидка (' + appliedPromo.code + ', −' + appliedPromo.discount_percent + '%)';
      summaryDiscount.textContent = '−' + formatPrice(discountAmount);
      summaryDiscountRow.hidden = false;
    } else {
      summaryDiscountRow.hidden = true;
    }

    const total = Math.max(0, subtotal - discountAmount);
    summarySubtotal.textContent = formatPrice(subtotal);
    summaryTotal.textContent = formatPrice(total);
  }

  /**
   * Показывает сообщение под полем промокода.
   */
  function showPromoMessage(text, isSuccess) {
    promoMessage.textContent = text;
    promoMessage.className = 'promo-msg ' + (isSuccess ? 'promo-msg--success' : 'promo-msg--error');
    promoMessage.hidden = false;
  }

  // Применение промокода
  promoForm.addEventListener('submit', async function (event) {
    event.preventDefault();
    const code = promoInput.value.trim();

    if (!code) {
      appliedPromo = null;
      showPromoMessage('Введите промокод для проверки', false);
      renderCart();
      return;
    }

    applyPromoBtn.disabled = true;
    applyPromoBtn.textContent = 'Проверка...';

    try {
      const promo = await checkPromo(code);
      appliedPromo = promo;
      promoInput.value = promo.code;
      showPromoMessage(
        'Промокод ' + promo.code + ' применён: ' + promo.description,
        true
      );
      renderCart();
    } catch (err) {
      appliedPromo = null;
      showPromoMessage(err.message || 'Промокод не найден', false);
      renderCart();
    } finally {
      applyPromoBtn.disabled = false;
      applyPromoBtn.textContent = 'Применить';
    }
  });

  // Очистка корзины
  clearCartBtn.addEventListener('click', function () {
    clearCart();
    appliedPromo = null;
    promoInput.value = '';
    promoMessage.hidden = true;
    renderCart();
    showToast('Корзина очищена');
  });

  // Оформление заказа
  checkoutForm.addEventListener('submit', async function (event) {
    event.preventDefault();
    checkoutError.hidden = true;

    const items = getCart();
    if (items.length === 0) {
      checkoutError.textContent = 'Корзина пуста. Добавьте хотя бы один товар.';
      checkoutError.hidden = false;
      return;
    }

    const customerName = document.getElementById('customer-name').value.trim();
    const phone = document.getElementById('customer-phone').value.trim();
    const email = document.getElementById('customer-email').value.trim();
    const address = document.getElementById('customer-address').value.trim();
    const comment = document.getElementById('customer-comment').value.trim();

    if (!customerName || !phone || !address) {
      checkoutError.textContent = 'Пожалуйста, заполните обязательные поля: Имя, Телефон и Адрес доставки.';
      checkoutError.hidden = false;
      return;
    }

    const orderPayload = {
      customer_name: customerName,
      phone: phone,
      email: email,
      address: address,
      comment: comment,
      promo_code: appliedPromo ? appliedPromo.code : '',
      items: items.map(function (item) {
        return {
          product_id: item.id,
          quantity: item.quantity,
        };
      }),
    };

    checkoutSubmitBtn.disabled = true;
    checkoutSubmitBtn.textContent = 'Оформляем заказ...';

    try {
      const createdOrder = await createOrder(orderPayload);

      // Очищаем корзину и показываем карточку подтверждения
      clearCart();
      appliedPromo = null;

      cartContent.hidden = true;
      cartEmpty.hidden = true;
      confirmedOrderId.textContent = createdOrder.id;
      confirmedOrderTotal.textContent =
        'Сумма заказа: ' + formatPrice(createdOrder.total) + ' • Статус: ' + createdOrder.status;
      confirmedOrderLink.href = '/order.html?id=' + encodeURIComponent(createdOrder.id);
      orderConfirmation.hidden = false;

      window.scrollTo({ top: 0, behavior: 'smooth' });
      showToast('Заказ ' + createdOrder.id + ' успешно оформлен!');
    } catch (err) {
      checkoutError.textContent = err.message || 'Не удалось оформить заказ. Попробуйте ещё раз.';
      checkoutError.hidden = false;
    } finally {
      checkoutSubmitBtn.disabled = false;
      checkoutSubmitBtn.textContent = 'Оформить заказ';
    }
  });

  // Первичная отрисовка
  document.addEventListener('DOMContentLoaded', renderCart);
})();

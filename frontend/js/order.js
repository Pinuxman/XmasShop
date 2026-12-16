/* ==========================================================================
   order.js — Логика страницы проверки статуса заказа
   ========================================================================== */

(function () {
  const lookupForm = document.getElementById('order-lookup-form');
  const orderIdInput = document.getElementById('order-id-input');
  const lookupBtn = document.getElementById('order-lookup-btn');
  const demoOrderBtn = document.getElementById('demo-order-btn');
  const orderError = document.getElementById('order-error');
  const orderResult = document.getElementById('order-result');

  // Поля результата
  const resultOrderId = document.getElementById('result-order-id');
  const resultOrderDate = document.getElementById('result-order-date');
  const resultOrderStatus = document.getElementById('result-order-status');
  const resultCustomerName = document.getElementById('result-customer-name');
  const resultCustomerPhone = document.getElementById('result-customer-phone');
  const resultEmailWrap = document.getElementById('result-email-wrap');
  const resultCustomerEmail = document.getElementById('result-customer-email');
  const resultCustomerAddress = document.getElementById('result-customer-address');
  const resultCommentWrap = document.getElementById('result-comment-wrap');
  const resultCustomerComment = document.getElementById('result-customer-comment');
  const resultItemsBody = document.getElementById('result-items-body');
  const resultSubtotal = document.getElementById('result-subtotal');
  const resultDiscountRow = document.getElementById('result-discount-row');
  const resultDiscountLabel = document.getElementById('result-discount-label');
  const resultDiscount = document.getElementById('result-discount');
  const resultTotal = document.getElementById('result-total');

  /**
   * Загружает заказ по номеру и отображает его данные.
   * @param {string} orderId
   */
  async function loadOrder(orderId) {
    const cleanId = (orderId || '').trim();
    if (!cleanId) return;

    orderError.hidden = true;
    lookupBtn.disabled = true;
    lookupBtn.textContent = 'Поиск...';

    try {
      const order = await fetchOrderById(cleanId);
      renderOrder(order);

      // Обновляем параметр ?id=... в адресной строке без перезагрузки страницы
      const url = new URL(window.location.href);
      url.searchParams.set('id', order.id);
      window.history.replaceState({}, '', url.toString());
    } catch (err) {
      orderResult.hidden = true;
      orderError.textContent = err.message || 'Заказ с таким номером не найден.';
      orderError.hidden = false;
    } finally {
      lookupBtn.disabled = false;
      lookupBtn.textContent = 'Проверить';
    }
  }

  /**
   * Заполняет карточку заказа данными с сервера.
   */
  function renderOrder(order) {
    resultOrderId.textContent = 'Заказ № ' + order.id;
    resultOrderDate.textContent = 'Оформлен: ' + (order.created_at || '—');
    resultOrderStatus.textContent = order.status || 'Принят';

    resultCustomerName.textContent = order.customer_name || '—';
    resultCustomerPhone.textContent = order.phone || '—';
    resultCustomerAddress.textContent = order.address || '—';

    if (order.email) {
      resultCustomerEmail.textContent = order.email;
      resultEmailWrap.hidden = false;
    } else {
      resultEmailWrap.hidden = true;
    }

    if (order.comment) {
      resultCustomerComment.textContent = order.comment;
      resultCommentWrap.hidden = false;
    } else {
      resultCommentWrap.hidden = true;
    }

    // Состав заказа
    resultItemsBody.innerHTML = '';
    const items = Array.isArray(order.items) ? order.items : [];
    items.forEach(function (item) {
      const tr = document.createElement('tr');

      const nameTd = document.createElement('td');
      nameTd.textContent = item.name;

      const qtyTd = document.createElement('td');
      qtyTd.textContent = item.quantity + ' шт. × ' + formatPrice(item.price);

      const sumTd = document.createElement('td');
      sumTd.textContent = formatPrice(item.price * item.quantity);

      tr.appendChild(nameTd);
      tr.appendChild(qtyTd);
      tr.appendChild(sumTd);
      resultItemsBody.appendChild(tr);
    });

    // Итоги
    resultSubtotal.textContent = formatPrice(order.subtotal);

    if (order.discount_amount && order.discount_amount > 0) {
      const promoInfo = order.promo_code
        ? ' (' + order.promo_code + ', −' + order.discount_percent + '%)'
        : '';
      resultDiscountLabel.textContent = 'Скидка' + promoInfo;
      resultDiscount.textContent = '−' + formatPrice(order.discount_amount);
      resultDiscountRow.hidden = false;
    } else {
      resultDiscountRow.hidden = true;
    }

    resultTotal.textContent = formatPrice(order.total);
    orderResult.hidden = false;
  }

  // Отправка формы поиска
  lookupForm.addEventListener('submit', function (event) {
    event.preventDefault();
    loadOrder(orderIdInput.value);
  });

  // Кнопка быстрого просмотра демо-заказа XMAS-1001
  demoOrderBtn.addEventListener('click', function () {
    orderIdInput.value = 'XMAS-1001';
    loadOrder('XMAS-1001');
  });

  // Автозагрузка, если в URL передан ?id=...
  document.addEventListener('DOMContentLoaded', function () {
    const params = new URLSearchParams(window.location.search);
    const idFromUrl = params.get('id');
    if (idFromUrl) {
      orderIdInput.value = idFromUrl;
      loadOrder(idFromUrl);
    }
  });
})();

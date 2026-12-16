/* ==========================================================================
   catalog.js — Логика главной страницы каталога и модального окна товара
   ========================================================================== */

(function () {
  // Текущее состояние фильтров
  const filterState = {
    category: '',
    search: '',
    sort: '',
  };

  let currentProducts = [];
  let activeModalProduct = null;
  let searchDebounceTimer = null;

  // Элементы страницы
  const categoryPills = document.getElementById('category-pills');
  const searchInput = document.getElementById('search-input');
  const sortSelect = document.getElementById('sort-select');
  const productsGrid = document.getElementById('products-grid');
  const catalogCount = document.getElementById('catalog-count');
  const catalogEmpty = document.getElementById('catalog-empty');
  const catalogError = document.getElementById('catalog-error');
  const resetFiltersBtn = document.getElementById('reset-filters-btn');

  // Элементы модального окна
  const modal = document.getElementById('product-modal');
  const modalClose = document.getElementById('modal-close');
  const modalImage = document.getElementById('modal-image');
  const modalBadge = document.getElementById('modal-badge');
  const modalCategory = document.getElementById('modal-category');
  const modalTitle = document.getElementById('modal-title');
  const modalStock = document.getElementById('modal-stock');
  const modalDescription = document.getElementById('modal-description');
  const modalPrice = document.getElementById('modal-price');
  const modalOldPrice = document.getElementById('modal-old-price');
  const modalAddBtn = document.getElementById('modal-add-btn');

  /**
   * Возвращает CSS-класс для бейджа товара в зависимости от текста.
   */
  function getBadgeClass(badgeText) {
    if (badgeText === 'Новинка') return 'product-badge product-badge--new';
    if (badgeText === 'Хит') return 'product-badge product-badge--hit';
    return 'product-badge';
  }

  /**
   * Склонение слова "товар" для счётчика каталога.
   */
  function formatProductCount(count) {
    const mod10 = count % 10;
    const mod100 = count % 100;
    if (mod10 === 1 && mod100 !== 11) return count + ' товар';
    if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return count + ' товара';
    return count + ' товаров';
  }

  /**
   * Загружает товары с сервера и перерисовывает сетку.
   */
  async function loadProducts() {
    catalogError.hidden = true;

    try {
      const products = await fetchProducts(filterState);
      currentProducts = Array.isArray(products) ? products : [];
      renderProducts(currentProducts);
    } catch (err) {
      productsGrid.innerHTML = '';
      catalogEmpty.hidden = true;
      catalogCount.textContent = '';
      catalogError.textContent = err.message || 'Ошибка при загрузке каталога.';
      catalogError.hidden = false;
    }
  }

  /**
   * Отрисовывает карточки товаров в сетке.
   */
  function renderProducts(products) {
    productsGrid.innerHTML = '';

    if (products.length === 0) {
      catalogCount.textContent = '0 товаров';
      catalogEmpty.hidden = false;
      return;
    }

    catalogEmpty.hidden = true;
    catalogCount.textContent = 'Найдено: ' + formatProductCount(products.length);

    products.forEach(function (product) {
      const card = document.createElement('article');
      card.className = 'product-card';
      card.tabIndex = 0;
      card.setAttribute('aria-label', product.name);

      // Блок изображения
      const imageWrap = document.createElement('div');
      imageWrap.className = 'product-image-wrap';

      const img = document.createElement('img');
      img.className = 'product-image';
      img.src = product.image;
      img.alt = product.name;
      img.loading = 'lazy';
      imageWrap.appendChild(img);

      if (product.badge) {
        const badge = document.createElement('span');
        badge.className = getBadgeClass(product.badge);
        badge.textContent = product.badge;
        imageWrap.appendChild(badge);
      }

      // Тело карточки
      const body = document.createElement('div');
      body.className = 'product-body';

      const category = document.createElement('div');
      category.className = 'product-category';
      category.textContent = product.category_label || product.category;

      const title = document.createElement('h3');
      title.className = 'product-title';
      title.textContent = product.name;

      const footer = document.createElement('div');
      footer.className = 'product-footer';

      const priceRow = document.createElement('div');
      priceRow.className = 'price-row';

      const currentPrice = document.createElement('span');
      currentPrice.className = 'price-current';
      currentPrice.textContent = formatPrice(product.price);
      priceRow.appendChild(currentPrice);

      if (product.old_price && product.old_price > product.price) {
        const oldPrice = document.createElement('span');
        oldPrice.className = 'price-old';
        oldPrice.textContent = formatPrice(product.old_price);
        priceRow.appendChild(oldPrice);
      }

      footer.appendChild(priceRow);

      if (!product.in_stock) {
        const stockLabel = document.createElement('div');
        stockLabel.className = 'stock-out-label';
        stockLabel.textContent = 'Нет в наличии';
        footer.appendChild(stockLabel);
      }

      const addBtn = document.createElement('button');
      addBtn.type = 'button';
      addBtn.className = 'btn btn-primary btn-block';
      addBtn.textContent = product.in_stock ? 'В корзину' : 'Нет в наличии';
      addBtn.disabled = !product.in_stock;

      addBtn.addEventListener('click', function (event) {
        event.stopPropagation();
        addToCart(product, 1);
      });

      footer.appendChild(addBtn);

      body.appendChild(category);
      body.appendChild(title);
      body.appendChild(footer);

      card.appendChild(imageWrap);
      card.appendChild(body);

      // Клик по карточке открывает модальное окно с подробностями
      card.addEventListener('click', function () {
        openProductModal(product);
      });

      card.addEventListener('keydown', function (event) {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault();
          openProductModal(product);
        }
      });

      productsGrid.appendChild(card);
    });
  }

  /**
   * Заполняет и открывает модальное окно товара.
   */
  function populateModal(product) {
    activeModalProduct = product;

    modalImage.src = product.image;
    modalImage.alt = product.name;
    modalCategory.textContent = product.category_label || product.category;
    modalTitle.textContent = product.name;
    modalDescription.textContent = product.description;
    modalPrice.textContent = formatPrice(product.price);

    if (product.badge) {
      modalBadge.className = getBadgeClass(product.badge);
      modalBadge.textContent = product.badge;
      modalBadge.hidden = false;
    } else {
      modalBadge.hidden = true;
    }

    if (product.old_price && product.old_price > product.price) {
      modalOldPrice.textContent = formatPrice(product.old_price);
      modalOldPrice.hidden = false;
    } else {
      modalOldPrice.hidden = true;
    }

    if (product.in_stock) {
      modalStock.className = 'modal-stock modal-stock--in';
      modalStock.textContent = '● В наличии';
      modalAddBtn.disabled = false;
      modalAddBtn.textContent = 'В корзину';
    } else {
      modalStock.className = 'modal-stock modal-stock--out';
      modalStock.textContent = '● Нет в наличии';
      modalAddBtn.disabled = true;
      modalAddBtn.textContent = 'Нет в наличии';
    }
  }

  async function openProductModal(product) {
    // Показываем сразу данные из списка, а затем подтягиваем свежие с /api/products/{id}
    populateModal(product);
    modal.hidden = false;
    document.body.style.overflow = 'hidden';

    try {
      const freshProduct = await fetchProductById(product.id);
      if (activeModalProduct && activeModalProduct.id === freshProduct.id && !modal.hidden) {
        populateModal(freshProduct);
      }
    } catch (err) {
      // Если запрос не прошёл, оставляем уже показанные данные
    }
  }

  function closeProductModal() {
    modal.hidden = true;
    activeModalProduct = null;
    document.body.style.overflow = '';
  }

  // Обработчики фильтров
  categoryPills.addEventListener('click', function (event) {
    const btn = event.target.closest('.pill-btn');
    if (!btn) return;

    categoryPills.querySelectorAll('.pill-btn').forEach(function (el) {
      el.classList.remove('active');
    });
    btn.classList.add('active');

    filterState.category = btn.dataset.category || '';
    loadProducts();
  });

  searchInput.addEventListener('input', function () {
    clearTimeout(searchDebounceTimer);
    searchDebounceTimer = setTimeout(function () {
      filterState.search = searchInput.value.trim();
      loadProducts();
    }, 220);
  });

  sortSelect.addEventListener('change', function () {
    filterState.sort = sortSelect.value;
    loadProducts();
  });

  resetFiltersBtn.addEventListener('click', function () {
    filterState.category = '';
    filterState.search = '';
    filterState.sort = '';
    searchInput.value = '';
    sortSelect.value = '';

    categoryPills.querySelectorAll('.pill-btn').forEach(function (el) {
      el.classList.toggle('active', el.dataset.category === '');
    });

    loadProducts();
  });

  // Обработчики модального окна
  modalClose.addEventListener('click', closeProductModal);

  modal.addEventListener('click', function (event) {
    if (event.target === modal) {
      closeProductModal();
    }
  });

  document.addEventListener('keydown', function (event) {
    if (event.key === 'Escape' && !modal.hidden) {
      closeProductModal();
    }
  });

  modalAddBtn.addEventListener('click', function () {
    if (!activeModalProduct || !activeModalProduct.in_stock) return;
    addToCart(activeModalProduct, 1);
    closeProductModal();
  });

  // Первичная загрузка каталога
  document.addEventListener('DOMContentLoaded', loadProducts);
})();

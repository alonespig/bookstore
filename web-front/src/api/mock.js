// 简单的本地存储 mock：购物车与订单

const CART_KEY = 'mock_cart_items';
const ORDERS_KEY = 'mock_orders';

const readJSON = (key, fallback) => {
  try {
    const text = localStorage.getItem(key);
    return text ? JSON.parse(text) : fallback;
  } catch {
    return fallback;
  }
};

const writeJSON = (key, value) => {
  localStorage.setItem(key, JSON.stringify(value));
};

export const cartAPI = {
  getItems: () => {
    return readJSON(CART_KEY, []);
  },
  addItem: (book, quantity = 1) => {
    const items = readJSON(CART_KEY, []);
    const idx = items.findIndex((i) => i.book.id === book.id);
    if (idx >= 0) {
      items[idx].quantity += quantity;
    } else {
      items.push({ book, quantity });
    }
    writeJSON(CART_KEY, items);
    return items;
  },
  updateQuantity: (bookId, quantity) => {
    const items = readJSON(CART_KEY, []);
    const next = items.map((i) => (i.book.id === bookId ? { ...i, quantity } : i)).filter((i) => i.quantity > 0);
    writeJSON(CART_KEY, next);
    return next;
  },
  removeItem: (bookId) => {
    const items = readJSON(CART_KEY, []);
    const next = items.filter((i) => i.book.id !== bookId);
    writeJSON(CART_KEY, next);
    return next;
  },
  clear: () => {
    writeJSON(CART_KEY, []);
    return [];
  },
};

export const orderAPI = {
  createOrder: (items, address) => {
    const orders = readJSON(ORDERS_KEY, []);
    const id = `O${Date.now()}`;
    const total_price = items.reduce((sum, it) => sum + Number(it.book.price || 0) * it.quantity, 0);
    const order = {
      id,
      items,
      address,
      status: '待支付',
      total_price,
      created_at: new Date().toISOString(),
    };
    orders.unshift(order);
    writeJSON(ORDERS_KEY, orders);
    // 清空购物车
    writeJSON(CART_KEY, []);
    return order;
  },
  listOrders: () => readJSON(ORDERS_KEY, []),
  getOrder: (id) => readJSON(ORDERS_KEY, []).find((o) => o.id === id) || null,
  payOrder: (id) => {
    const orders = readJSON(ORDERS_KEY, []);
    const idx = orders.findIndex((o) => o.id === id);
    if (idx >= 0) {
      orders[idx] = { ...orders[idx], status: '已支付', paid_at: new Date().toISOString() };
      writeJSON(ORDERS_KEY, orders);
      return orders[idx];
    }
    return null;
  },
};

export const favoriteLocal = {
  // 游客收藏（未登录）
  getAll: () => readJSON('guest_favorites', []),
  add: (book) => {
    const list = readJSON('guest_favorites', []);
    if (!list.find((b) => b.id === book.id)) {
      list.push(book);
      writeJSON('guest_favorites', list);
    }
    return list;
  },
  remove: (bookId) => {
    const list = readJSON('guest_favorites', []);
    const next = list.filter((b) => b.id !== bookId);
    writeJSON('guest_favorites', next);
    return next;
  },
  has: (bookId) => readJSON('guest_favorites', []).some((b) => b.id === bookId),
};








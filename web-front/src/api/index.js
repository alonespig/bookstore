import axios from 'axios';

// 创建axios实例
const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
});

// 请求拦截器 - 添加JWT token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// 响应拦截器 - 处理错误
api.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    if (error.response?.status === 401) {
      // Token过期，清除本地存储并跳转到登录页
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error.response?.data || error);
  }
);

// 用户相关API
export const userAPI = {
  // 用户注册
  register: (data) => api.post('/user/register', data),
  
  // 用户登录
  login: (data) => api.post('/user/login', data),
  
  // 获取用户信息
  getProfile: () => api.get('/user/profile'),
  // 更新用户信息（除密码）
  updateProfile: (data) => api.put('/user/profile', data),
  // 注销
  logout: () => api.delete('/user/logout'),
};

// 验证码相关API
export const captchaAPI = {
  // 生成验证码
  generate: () => api.get('/captcha/generate'),
};

// 书籍相关API
export const bookAPI = {
  getHot: (limit = 10) => api.get(`/book/hot`, { params: { limit } }),
  getNew: (limit = 10) => api.get(`/book/new`, { params: { limit } }),
  getList: (page = 1, page_size = 12, category_id = '') => api.get(`/book/list`, { params: { page, page_size, category_id } }),
  search: (q, page = 1, page_size = 12) => api.get(`/book/search`, { params: { q, page, page_size } }),
  getDetail: (id) => api.get(`/book/detail/${id}`),
};

// 分类相关API
export const categoryAPI = {
  list: (only_active = true, page = 1, page_size = 50) => api.get(`/category/list`, { params: { only_active, page, page_size } }),
  create: (data) => api.post('/admin/category/create', data),
  update: (data) => api.put('/admin/category/update', data),
  remove: (id) => api.delete(`/admin/category/${id}`),
};

// 收藏相关API（需登录）
export const favoriteAPI = {
  add: (bookId) => api.post(`/favorite/${bookId}`),
  remove: (bookId) => api.delete(`/favorite/${bookId}`),
  list: (page = 1, page_size = 10, time_filter = 'all') =>
    api.get(`/favorite/list`, { params: { page, page_size, time_filter } }),
  count: () => api.get(`/favorite/count`),
  check: (bookId) => api.get(`/favorite/${bookId}/check`),
};

// 订单相关API（需登录）
export const orderAPI = {
  create: async (items) => {
    // items: [{ book_id, quantity, price }]
    try {
      return await api.post(`/order/create`, { items });
    } catch (e) {
      // 兼容后端路由少了斜杠的情况：/api/v1/ordercreate
      return await api.post(`/ordercreate`, { items });
    }
  },
  list: (page = 1, page_size = 10) => api.get(`/order/list`, { params: { page, page_size } }),
  pay: (orderId) => api.post(`/order/${orderId}/pay`),
};

export default api;



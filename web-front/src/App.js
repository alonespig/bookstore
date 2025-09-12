import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { message } from 'antd';
import LoginForm from './components/LoginForm';
import RegisterForm from './components/RegisterForm';
import UserProfile from './components/UserProfile';
import Layout from './components/Layout';
import HomePage from './pages/HomePage';
import SearchPage from './pages/SearchPage';
import BookDetailPage from './pages/BookDetailPage';
import FavoritesPage from './pages/FavoritesPage';
import CartPage from './pages/CartPage';
import OrdersPage from './pages/OrdersPage';
import SettingsPage from './pages/SettingsPage';
import { cartAPI } from './api/mock';

function App() {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [currentView, setCurrentView] = useState('login'); // 'login' or 'register'
  const [loading, setLoading] = useState(true);
  const [cartCount, setCartCount] = useState(0);
  const [user, setUser] = useState(null);

  // 检查用户是否已登录
  useEffect(() => {
    const token = localStorage.getItem('token');
    if (token) {
      setIsAuthenticated(true);
    }
    const u = localStorage.getItem('user');
    if (u) setUser(JSON.parse(u));
    setCartCount(cartAPI.getItems().reduce((sum, it) => sum + it.quantity, 0));
    setLoading(false);
  }, []);

  // 处理登录成功
  const handleLoginSuccess = () => {
    setIsAuthenticated(true);
    message.success('登录成功！');
    const u = localStorage.getItem('user');
    if (u) setUser(JSON.parse(u));
    // 登录后跳转主页（使用路由跳转，避免白屏）
    window.setTimeout(() => { window.history.pushState({}, '', '/'); window.dispatchEvent(new PopStateEvent('popstate')); }, 100);
  };

  // 处理注册成功
  const handleRegisterSuccess = () => {
    setCurrentView('login');
    message.success('注册成功！请登录');
  };

  // 处理登出
  const handleLogout = () => {
    setIsAuthenticated(false);
    setCurrentView('login');
    setUser(null);
  };

  // 切换到注册页面
  const switchToRegister = () => {
    setCurrentView('register');
  };

  // 切换到登录页面
  const switchToLogin = () => {
    setCurrentView('login');
  };

  if (loading) {
    return (
      <div style={{ 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center', 
        height: '100vh',
        fontSize: '18px',
        color: 'white'
      }}>
        加载中...
      </div>
    );
  }

  // 如果已认证，显示用户信息页面
  return (
    <Router>
      <Routes>
        <Route path="/login" element={currentView === 'login' ? <LoginForm onSwitchToRegister={switchToRegister} onLoginSuccess={handleLoginSuccess} /> : <RegisterForm onSwitchToLogin={switchToLogin} onRegisterSuccess={handleRegisterSuccess} />} />
        <Route path="/register" element={<RegisterForm onSwitchToLogin={switchToLogin} onRegisterSuccess={handleRegisterSuccess} />} />

        <Route path="/" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><HomePage onCartChange={() => setCartCount(cartAPI.getItems().reduce((s,i)=>s+i.quantity,0))} /></Layout>} />
        <Route path="/search" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><SearchPage onCartChange={() => setCartCount(cartAPI.getItems().reduce((s,i)=>s+i.quantity,0))} /></Layout>} />
        <Route path="/book/:id" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><BookDetailPage onCartChange={() => setCartCount(cartAPI.getItems().reduce((s,i)=>s+i.quantity,0))} /></Layout>} />
        <Route path="/favorites" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><FavoritesPage /></Layout>} />
        <Route path="/cart" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><CartPage onCartChange={() => setCartCount(cartAPI.getItems().reduce((s,i)=>s+i.quantity,0))} /></Layout>} />
        <Route path="/orders" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><OrdersPage /></Layout>} />
        <Route path="/settings" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><SettingsPage /></Layout>} />
        <Route path="/profile" element={<Layout headerProps={{ user, cartCount, onSearch: (q) => window.location.href = `/search?q=${encodeURIComponent(q)}` }}><UserProfile onLogout={handleLogout} /></Layout>} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </Router>
  );
}

export default App;



import React, { useState, useEffect } from 'react';
import { Card, Avatar, Button, message, Spin, Descriptions } from 'antd';
import { UserOutlined, LogoutOutlined } from '@ant-design/icons';
import { userAPI } from '../api';

const UserProfile = ({ onLogout }) => {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [logoutLoading, setLogoutLoading] = useState(false);

  useEffect(() => {
    fetchUserProfile();
  }, []);

  // 获取用户信息
  const fetchUserProfile = async () => {
    try {
      setLoading(true);
      const response = await userAPI.getProfile();
      if (response.code === 0) {
        setUser(response.data);
      } else {
        message.error(response.message || '获取用户信息失败');
      }
    } catch (error) {
      message.error('获取用户信息失败，请检查网络连接');
    } finally {
      setLoading(false);
    }
  };

  // 处理登出
  const handleLogout = async () => {
    try {
      setLogoutLoading(true);
      // 清除本地存储
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      message.success('已成功登出');
      onLogout();
    } catch (error) {
      message.error('登出失败');
    } finally {
      setLogoutLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="loading-container">
        <Spin size="large" />
      </div>
    );
  }

  if (!user) {
    return (
      <div className="error-message">
        无法获取用户信息
      </div>
    );
  }

  return (
    <div className="profile-container">
      <div className="profile-card">
        <div className="profile-header">
          <div className="profile-avatar">
            {user.avatar ? (
              <Avatar size={100} src={user.avatar} />
            ) : (
              <UserOutlined style={{ fontSize: '48px' }} />
            )}
          </div>
          <h2>{user.username}</h2>
          <p>欢迎使用书店管理系统</p>
        </div>

        <div className="profile-info">
          <div className="info-item">
            <div className="info-label">用户ID</div>
            <div className="info-value">{user.id}</div>
          </div>
          
          <div className="info-item">
            <div className="info-label">用户名</div>
            <div className="info-value">{user.username}</div>
          </div>
          
          <div className="info-item">
            <div className="info-label">邮箱地址</div>
            <div className="info-value">{user.email}</div>
          </div>
          
          <div className="info-item">
            <div className="info-label">手机号码</div>
            <div className="info-value">{user.phone}</div>
          </div>
          
          <div className="info-item">
            <div className="info-label">注册时间</div>
            <div className="info-value">{user.created_at}</div>
          </div>
          
          <div className="info-item">
            <div className="info-label">最后更新</div>
            <div className="info-value">{user.updated_at}</div>
          </div>
        </div>

        <Button
          type="primary"
          danger
          icon={<LogoutOutlined />}
          onClick={handleLogout}
          loading={logoutLoading}
          className="logout-button"
          size="large"
        >
          退出登录
        </Button>
      </div>
    </div>
  );
};

export default UserProfile;








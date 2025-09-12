import React, { useMemo } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Badge, Avatar, Input, Dropdown, Space } from 'antd';
import { ShoppingCartOutlined, HeartOutlined, UserOutlined, SearchOutlined } from '@ant-design/icons';

const { Search } = Input;

const HeaderBar = ({ user, cartCount, onSearch }) => {
  const items = useMemo(() => (
    [
      { key: 'profile', label: <Link to="/profile">个人中心</Link> },
      { key: 'settings', label: <Link to="/settings">资料编辑</Link> },
      { key: 'login', label: <Link to="/login">登录/注册</Link> },
    ]
  ), []);

  return (
    <div className="site-header">
      <div className="logo"><Link to="/">书店</Link></div>
      <div className="search">
        <Search
          placeholder="搜索书名/作者/关键词"
          enterButton={<SearchOutlined />}
          size="large"
          onSearch={onSearch}
        />
      </div>
      <div className="actions">
        <Link to="/favorites" className="action-item">
          <HeartOutlined />
        </Link>
        <Link to="/cart" className="action-item">
          <Badge count={cartCount} size="small">
            <ShoppingCartOutlined />
          </Badge>
        </Link>
        <Dropdown menu={{ items }} placement="bottomRight" trigger={["click"]}>
          <div className="user">
            <Space>
              {user?.avatar ? <Avatar src={user.avatar} /> : <Avatar icon={<UserOutlined />} />}
              <span className="uid">{user?.username || '游客'}</span>
            </Space>
          </div>
        </Dropdown>
      </div>
    </div>
  );
};

const Layout = ({ headerProps, children }) => {
  return (
    <div className="site-wrap">
      <HeaderBar {...headerProps} />
      <div className="site-content">{children}</div>
    </div>
  );
};

export default Layout;




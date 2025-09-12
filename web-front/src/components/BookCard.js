import React from 'react';
import { Card, Button, Tooltip } from 'antd';
import { HeartOutlined, HeartFilled, ShoppingCartOutlined } from '@ant-design/icons';
import { Link } from 'react-router-dom';

const normalizeCoverUrl = (url) => {
  if (!url) return url;
  try {
    // GitHub blob -> raw
    if (url.includes('github.com') && url.includes('/blob/')) {
      url = url
        .replace('https://github.com/', 'https://raw.githubusercontent.com/')
        .replace('/blob/', '/');
    }
    // 统一编码（不对 : / ? & = 等保留字符编码）
    const u = new URL(url);
    u.pathname = u.pathname
      .split('/')
      .map((seg) => encodeURIComponent(decodeURIComponent(seg)))
      .join('/');
    return u.toString();
  } catch (_) {
    return url;
  }
};

const BookCard = ({ book, onAddToCart, onToggleFavorite, isFavorited }) => {
  const imgSrc = normalizeCoverUrl(book.cover_url || book.cover) || 'https://placehold.co/160x200?text=Book';
  return (
    <Card hoverable className="book-card">
      <div className="book-row">
        <Link to={`/book/${book.id}`} className="cover-link">
          <img
            alt={book.title}
            src={imgSrc}
            onError={(e) => { e.currentTarget.src = 'https://placehold.co/160x200?text=Book'; }}
          />
        </Link>
        <div className="meta-col">
          <Link to={`/book/${book.id}`} className="book-title" title={book.title}>{book.title}</Link>
          <div className="book-author">{book.author || '佚名'}</div>
          <div className="book-bottom">
            <div className="price">¥{book.price || '0.00'}</div>
            <div className="ops" style={{ display: 'flex', alignItems: 'center' }}>
              <Tooltip title={isFavorited ? '已收藏' : '收藏'}>
                <Button
                  shape="circle"
                  icon={isFavorited ? <HeartFilled style={{ color: '#ff4d4f' }} /> : <HeartOutlined />}
                  type={isFavorited ? 'default' : 'default'}
                  onClick={() => onToggleFavorite(book)}
                />
              </Tooltip>
              <Tooltip title="加入购物车">
                <Button shape="circle" icon={<ShoppingCartOutlined />} onClick={() => onAddToCart(book)} style={{ marginLeft: 8 }} />
              </Tooltip>
            </div>
          </div>
        </div>
      </div>
    </Card>
  );
};

export default BookCard;



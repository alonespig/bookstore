import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Button, Card, message, Skeleton, Tag } from 'antd';
import { bookAPI, favoriteAPI } from '../api';
import { cartAPI, favoriteLocal } from '../api/mock';

const BookDetailPage = ({ onCartChange }) => {
  const { id } = useParams();
  const [book, setBook] = useState(null);
  const [loading, setLoading] = useState(true);
  const token = localStorage.getItem('token');

  useEffect(() => {
    const load = async () => {
      try {
        setLoading(true);
        const res = await bookAPI.getDetail(id);
        if (res.code === 0) setBook(res.data);
      } catch (e) {
        message.error('加载书籍详情失败');
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [id]);

  const addToCart = () => {
    if (!book) return;
    cartAPI.addItem(book, 1);
    onCartChange?.();
    message.success('已加入购物车');
  };

  const toggleFavorite = async () => {
    if (!book) return;
    try {
      if (token) {
        const checked = await favoriteAPI.check(book.id);
        const isFav = checked?.data?.is_favorited;
        if (isFav) {
          await favoriteAPI.remove(book.id);
          message.success('已取消收藏');
        } else {
          await favoriteAPI.add(book.id);
          message.success('已加入收藏');
        }
      } else {
        if (favoriteLocal.has(book.id)) {
          favoriteLocal.remove(book.id);
          message.success('已取消收藏');
        } else {
          favoriteLocal.add(book);
          message.success('已加入收藏');
        }
      }
    } catch (e) {
      message.error('操作失败');
    }
  };

  if (loading) {
    return <Skeleton active paragraph={{ rows: 8 }} />;
  }

  if (!book) return null;

  return (
    <div className="book-detail">
      <div className="cover">
        <img
          src={(book.cover_url && book.cover_url.replace('https://github.com/', 'https://raw.githubusercontent.com/').replace('/blob/', '/')) ||
               (book.cover && book.cover.replace('https://github.com/', 'https://raw.githubusercontent.com/').replace('/blob/', '/')) ||
               'https://placehold.co/320x420?text=Book'}
          alt={book.title}
          onError={(e) => { e.currentTarget.src = 'https://placehold.co/320x420?text=Book'; }}
        />
      </div>
      <div className="info">
        <h1>{book.title}</h1>
        <div className="meta">
          <span>作者：{book.author || '佚名'}</span>
          <span>价格：¥{book.price || '0.00'}</span>
        </div>
        <div className="tags">
          {book.category && <Tag color="blue">{book.category}</Tag>}
          {book.publisher && <Tag>{book.publisher}</Tag>}
        </div>
        <div className="actions">
          <Button type="primary" onClick={addToCart}>
            加入购物车
          </Button>
          <Button onClick={toggleFavorite} style={{ marginLeft: 12 }}>
            收藏/取消收藏
          </Button>
        </div>
        {book.description && (
          <Card title="内容简介" style={{ marginTop: 16 }}>
            <div style={{ whiteSpace: 'pre-wrap' }}>{book.description}</div>
          </Card>
        )}
      </div>
    </div>
  );
};

export default BookDetailPage;




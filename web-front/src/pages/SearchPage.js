import React, { useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Pagination, Row, Col, message, Empty } from 'antd';
import { bookAPI, favoriteAPI } from '../api';
import { cartAPI, favoriteLocal } from '../api/mock';
import BookCard from '../components/BookCard';

const SearchPage = ({ onCartChange }) => {
  const [params, setParams] = useSearchParams();
  const q = params.get('q') || '';
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(12);
  const [data, setData] = useState({ books: [], total: 0 });
  const [loading, setLoading] = useState(false);
  const token = localStorage.getItem('token');

  useEffect(() => {
    const load = async () => {
      if (!q) return;
      try {
        setLoading(true);
        const res = await bookAPI.search(q, page, pageSize);
        if (res.code === 0) setData(res.data || { books: [], total: 0 });
      } catch (e) {
        message.error('搜索失败');
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [q, page, pageSize]);

  const addToCart = (book) => {
    cartAPI.addItem(book, 1);
    onCartChange?.();
    message.success('已加入购物车');
  };

  const toggleFavorite = async (book) => {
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

  return (
    <div className="search-page">
      {data.books.length === 0 && !loading ? (
        <Empty description="没有找到相关书籍" />
      ) : (
        <Row gutter={[16, 16]}>
          {data.books.map((b) => (
            <Col xs={12} sm={8} md={6} lg={6} key={b.id}>
              <BookCard
                book={b}
                onAddToCart={addToCart}
                onToggleFavorite={toggleFavorite}
                isFavorited={token ? undefined : favoriteLocal.has(b.id)}
              />
            </Col>
          ))}
        </Row>
      )}
      <div style={{ marginTop: 16, textAlign: 'center' }}>
        <Pagination
          current={page}
          pageSize={pageSize}
          total={data.total}
          onChange={(p, ps) => {
            setPage(p);
            setPageSize(ps);
          }}
          showSizeChanger
          showTotal={(t) => `共 ${t} 条`}
        />
      </div>
    </div>
  );
};

export default SearchPage;








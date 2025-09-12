import React, { useEffect, useState } from 'react';
import { Row, Col, message, Pagination, Empty } from 'antd';
import { favoriteAPI } from '../api';
import { favoriteLocal, cartAPI } from '../api/mock';
import BookCard from '../components/BookCard';

const FavoritesPage = () => {
  const [list, setList] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(12);
  const token = localStorage.getItem('token');

  const load = async () => {
    try {
      if (token) {
        const res = await favoriteAPI.list(page, pageSize, 'all');
        if (res.code === 0) {
          setList((res.data?.favorites || []).map((f) => f.book || f));
          setTotal(res.data?.total || 0);
        }
      } else {
        const local = favoriteLocal.getAll();
        setList(local);
        setTotal(local.length);
      }
    } catch (e) {
      message.error('加载收藏失败');
    }
  };

  useEffect(() => { load(); }, [page, pageSize]);

  const removeOrToggle = async (book) => {
    try {
      if (token) {
        await favoriteAPI.remove(book.id);
      } else {
        favoriteLocal.remove(book.id);
      }
      await load();
      message.success('已取消收藏');
    } catch (e) {
      message.error('操作失败');
    }
  };

  const addToCart = (book) => {
    cartAPI.addItem(book, 1);
    message.success('已加入购物车');
  };

  if (list.length === 0) {
    return <Empty description="暂无收藏" />;
  }

  return (
    <div className="favorites-page">
      <Row gutter={[16, 16]}>
        {list.map((b) => (
          <Col xs={12} sm={8} md={6} lg={6} key={b.id}>
            <BookCard
              book={b}
              onAddToCart={addToCart}
              onToggleFavorite={removeOrToggle}
              isFavorited
            />
          </Col>
        ))}
      </Row>
      <div style={{ marginTop: 16, textAlign: 'center' }}>
        <Pagination
          current={page}
          pageSize={pageSize}
          total={total}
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

export default FavoritesPage;








import React, { useEffect, useState } from 'react';
import { Row, Col, message, Skeleton, List, Typography, Pagination, Tag, Space } from 'antd';
import { bookAPI, favoriteAPI, categoryAPI } from '../api';
import { cartAPI, favoriteLocal } from '../api/mock';
import BookCard from '../components/BookCard';

const HomePage = ({ onCartChange }) => {
  const [hot, setHot] = useState([]);
  const [news, setNews] = useState([]);
  const [loading, setLoading] = useState(true);
  const [main, setMain] = useState({ books: [], total: 0, page: 1, page_size: 12 });
  const [categories, setCategories] = useState([]);
  const [activeCat, setActiveCat] = useState('');
  const [favoritedMap, setFavoritedMap] = useState({});

  const token = localStorage.getItem('token');

  const loadMain = async (p = 1, ps = 12, cid = activeCat) => {
    try {
      const ml = await bookAPI.getList(p, ps, cid);
      if (ml.code === 0) setMain(ml.data || { books: [], total: 0, page: p, page_size: ps });
    } catch (e) {
      // ignore
    }
  };

  useEffect(() => {
    const load = async () => {
      try {
        setLoading(true);
        const [h, n, cats] = await Promise.all([
          bookAPI.getHot(8),
          bookAPI.getNew(8),
          categoryAPI.list(true, 1, 100),
        ]);
        if (h.code === 0) setHot(h.data || []);
        if (n.code === 0) setNews(n.data || []);
        if (cats.code === 0) setCategories(cats.data?.categories || []);
        await loadMain(1, 12);
      } catch (e) {
        message.error('加载首页数据失败');
      } finally {
        setLoading(false);
      }
    };
    load();
  }, []);
  const renderCategories = () => (
    <div className="section">
      <h2 className="section-title">图书分类</h2>
      <Space size={[8, 8]} wrap>
        <Tag.CheckableTag checked={activeCat === ''} onChange={() => { setActiveCat(''); loadMain(1, main.page_size, ''); }}>全部</Tag.CheckableTag>
        {categories.map((c) => (
          <Tag.CheckableTag key={c.id} checked={activeCat === String(c.id)} onChange={() => { setActiveCat(String(c.id)); loadMain(1, main.page_size, String(c.id)); }}>
            {c.name}
          </Tag.CheckableTag>
        ))}
      </Space>
    </div>
  );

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
          setFavoritedMap((prev) => ({ ...prev, [book.id]: false }));
        } else {
          await favoriteAPI.add(book.id);
          message.success('已加入收藏');
          setFavoritedMap((prev) => ({ ...prev, [book.id]: true }));
        }
      } else {
        if (favoriteLocal.has(book.id)) {
          favoriteLocal.remove(book.id);
          message.success('已取消收藏');
          setFavoritedMap((prev) => ({ ...prev, [book.id]: false }));
        } else {
          favoriteLocal.add(book);
          message.success('已加入收藏');
          setFavoritedMap((prev) => ({ ...prev, [book.id]: true }));
        }
      }
    } catch (e) {
      message.error('操作失败');
    }
  };

  const renderRightList = (title, list) => (
    <div className="section">
      <h2 className="section-title">{title}</h2>
      <List
        size="small"
        dataSource={list.slice(0, 10)}
        renderItem={(b) => (
          <List.Item>
            <Typography.Link href={`/book/${b.id}`}>{b.title}</Typography.Link>
          </List.Item>
        )}
      />
    </div>
  );

  return (
    <div className="home-page grid-two">
      <div className="main">
        <Row gutter={[16, 16]}>
          {loading
            ? Array.from({ length: 12 }).map((_, i) => (
                <Col xs={24} sm={12} md={8} key={i}><Skeleton active avatar paragraph={{ rows: 4 }} /></Col>
              ))
            : main.books.map((b) => (
                <Col xs={24} sm={12} md={8} key={b.id}>
                  <BookCard
                    book={b}
                    onAddToCart={addToCart}
                    onToggleFavorite={toggleFavorite}
                    isFavorited={token ? !!favoritedMap[b.id] : favoriteLocal.has(b.id)}
                  />
                </Col>
              ))}
        </Row>
        {!loading && (
          <div style={{ marginTop: 16, textAlign: 'center' }}>
            <Pagination
              current={main.page}
              pageSize={main.page_size}
              total={main.total}
              showSizeChanger
              showTotal={(t) => `共 ${t} 条`}
              onChange={(p, ps) => loadMain(p, ps)}
            />
          </div>
        )}
      </div>
      <div className="sidebar">
        {renderCategories()}
        {renderRightList('热门图书 Top 10', hot)}
        {renderRightList('新书上架 Top 10', news)}
      </div>
    </div>
  );
};

export default HomePage;



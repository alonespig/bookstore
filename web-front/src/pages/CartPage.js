import React, { useEffect, useState } from 'react';
import { Table, InputNumber, Button, message, Empty } from 'antd';
import { cartAPI } from '../api/mock';
import { orderAPI } from '../api';

const CartPage = ({ onCartChange }) => {
  const [items, setItems] = useState([]);

  const load = () => {
    const list = cartAPI.getItems();
    setItems(list);
  };

  useEffect(() => { load(); }, []);

  const updateQty = (id, qty) => {
    const next = cartAPI.updateQuantity(id, qty);
    setItems(next);
    onCartChange?.();
  };

  const remove = (id) => {
    const next = cartAPI.removeItem(id);
    setItems(next);
    onCartChange?.();
  };

  const total = items.reduce((sum, it) => sum + (Number(it.book.price || 0) * it.quantity), 0);

  const checkout = async () => {
    if (items.length === 0) return message.warning('购物车为空');
    const token = localStorage.getItem('token');
    try {
      if (token) {
        // 调用后端创建订单
        const payloadItems = items.map((it) => ({
          book_id: it.book.id,
          quantity: it.quantity,
          price: Math.round(Number(it.book.price || 0)),
        }));
        const res = await orderAPI.create(payloadItems);
        if (res.code === 0) {
          message.success('订单已创建，前往订单页支付');
          // 清空购物车
          setItems([]);
          onCartChange?.();
          window.location.href = `/orders`;
        } else {
          message.error(res.message || '创建订单失败');
        }
      } else {
        // 游客：使用本地模拟订单
        const { orderAPI: mockOrderAPI } = await import('../api/mock');
        const order = await mockOrderAPI.createOrder(items, { receiver: '张三', address: '示例地址', phone: '13800000000' });
        message.success('订单已创建，前往订单页支付');
        setItems([]);
        onCartChange?.();
        window.location.href = `/orders?id=${order.id}`;
      }
    } catch (e) {
      message.error('创建订单失败');
    }
  };

  if (items.length === 0) return <Empty description="购物车空空如也" />;

  const columns = [
    { title: '书籍', dataIndex: ['book', 'title'], key: 'title' },
    { title: '价格', dataIndex: ['book', 'price'], key: 'price', render: (v) => `¥${v || '0.00'}` },
    {
      title: '数量', key: 'qty', render: (_, r) => (
        <InputNumber min={1} value={r.quantity} onChange={(v) => updateQty(r.book.id, v)} />
      )
    },
    { title: '小计', key: 'subtotal', render: (_, r) => `¥${(Number(r.book.price || 0) * r.quantity).toFixed(2)}` },
    { title: '操作', key: 'op', render: (_, r) => <Button danger onClick={() => remove(r.book.id)}>删除</Button> },
  ];

  return (
    <div className="cart-page">
      <Table rowKey={(r) => r.book.id} dataSource={items} columns={columns} pagination={false} />
      <div style={{ textAlign: 'right', marginTop: 16 }}>
        合计：<b>¥{total.toFixed(2)}</b>
        <Button type="primary" style={{ marginLeft: 12 }} onClick={checkout}>去结算</Button>
      </div>
    </div>
  );
};

export default CartPage;








import React, { useEffect, useState } from 'react';
import { List, Card, Button, Tag, message, Empty } from 'antd';
import { orderAPI as realOrderAPI } from '../api';
import { orderAPI as mockOrderAPI } from '../api/mock';

const OrdersPage = () => {
  const [orders, setOrders] = useState([]);

  const load = async () => {
    const token = localStorage.getItem('token');
    if (token) {
      try {
        const res = await realOrderAPI.list(1, 100);
        if (res.code === 0) {
          setOrders(res.data?.orders || []);
        }
      } catch (e) {
        message.error('加载订单失败');
      }
    } else {
      setOrders(mockOrderAPI.listOrders());
    }
  };
  useEffect(() => { load(); }, []);

  const pay = async (id) => {
    const token = localStorage.getItem('token');
    if (token) {
      try {
        const res = await realOrderAPI.pay(id);
        if (res.code === 0) {
          message.success('支付成功');
          load();
        } else {
          message.error(res.message || '支付失败');
        }
      } catch (e) {
        message.error('支付失败');
      }
    } else {
      const o = mockOrderAPI.payOrder(id);
      if (o) {
        message.success('支付成功');
        load();
      }
    }
  };

  if (orders.length === 0) return <Empty description="暂无订单" />;

  return (
    <List
      dataSource={orders}
      renderItem={(o) => (
        <List.Item>
          <Card title={`订单号：${o.order_no || o.id}`} extra={<Tag color={(o.status === 1 || o.status === '已支付') ? 'green' : 'orange'}>{(o.status === 1 || o.is_paid) ? '已支付' : '待支付'}</Tag>} style={{ width: '100%' }}>
            <div>创建时间：{new Date(o.created_at).toLocaleString()}</div>
            <div style={{ margin: '8px 0' }}>共 {(o.order_items ? o.order_items.length : (o.items ? o.items.length : 0))} 件商品，合计：¥{(o.total_amount != null ? o.total_amount : (o.total_price || 0)).toFixed ? (o.total_amount != null ? o.total_amount : (o.total_price || 0)).toFixed(2) : Number(o.total_amount != null ? o.total_amount : (o.total_price || 0)).toFixed(2)}</div>
            {!(o.status === 1 || o.is_paid || o.status === '已支付') && <Button type="primary" onClick={() => pay(o.id)}>立即支付</Button>}
          </Card>
        </List.Item>
      )}
    />
  );
};

export default OrdersPage;








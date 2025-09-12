import React, { useEffect, useState } from 'react';
import { Form, Input, Button, Card, message, Table, Modal, Switch, InputNumber, Space } from 'antd';
import { userAPI, categoryAPI } from '../api';

const SettingsPage = () => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const u = localStorage.getItem('user');
    if (u) {
      const user = JSON.parse(u);
      form.setFieldsValue({
        username: user.username,
        email: user.email,
        phone: user.phone,
        avatar: user.avatar,
      });
    }
  }, []);

  const onFinish = async (values) => {
    try {
      setLoading(true);
      const res = await userAPI.updateProfile(values);
      if (res.code === 0) {
        message.success('资料已更新');
        localStorage.setItem('user', JSON.stringify(res.data));
      } else {
        message.error(res.message || '更新失败');
      }
    } catch (e) {
      message.error('更新失败');
    } finally {
      setLoading(false);
    }
  };

  // 分类管理（简易后台）
  const [catOpen, setCatOpen] = useState(false);
  const [catList, setCatList] = useState([]);
  const [catLoading, setCatLoading] = useState(false);
  const [catForm] = Form.useForm();

  const loadCats = async () => {
    setCatLoading(true);
    try {
      const res = await categoryAPI.list(false, 1, 200);
      if (res.code === 0) setCatList(res.data?.categories || []);
    } finally {
      setCatLoading(false);
    }
  };

  useEffect(() => { loadCats(); }, []);

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '名称', dataIndex: 'name' },
    { title: '描述', dataIndex: 'description' },
    { title: '排序', dataIndex: 'sort', width: 80 },
    { title: '启用', dataIndex: 'is_active', width: 80, render: (v)=> v? '是':'否' },
    { title: '操作', width: 180, render: (_, row) => (
      <Space>
        <Button size="small" onClick={() => { catForm.setFieldsValue(row); setCatOpen(true); }}>编辑</Button>
        <Button size="small" danger onClick={async ()=>{ await categoryAPI.remove(row.id); message.success('已删除'); loadCats(); }}>删除</Button>
      </Space>
    ) },
  ];

  return (
    <>
      <Card title="资料编辑" style={{ marginBottom: 16 }}>
        <Form form={form} layout="vertical" onFinish={onFinish}>
          <Form.Item label="用户名" name="username" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input />
          </Form.Item>
          <Form.Item label="邮箱" name="email" rules={[{ type: 'email', message: '请输入合法邮箱' }]}>
            <Input />
          </Form.Item>
          <Form.Item label="手机号" name="phone">
            <Input />
          </Form.Item>
          <Form.Item label="头像URL" name="avatar">
            <Input />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={loading}>保存</Button>
          </Form.Item>
        </Form>
      </Card>

      <Card title="后台 - 分类管理" extra={<Button type="primary" onClick={()=>{ catForm.resetFields(); setCatOpen(true);}}>新建分类</Button>}>
        <Table rowKey="id" dataSource={catList} columns={columns} loading={catLoading} pagination={false} />
        <Modal title="分类" open={catOpen} onOk={async ()=>{
          const v = await catForm.validateFields();
          if (v.id) { await categoryAPI.update(v); message.success('已更新'); }
          else { await categoryAPI.create(v); message.success('已创建'); }
          setCatOpen(false); loadCats();
        }} onCancel={()=> setCatOpen(false)}>
          <Form form={catForm} layout="vertical">
            <Form.Item name="id" hidden><Input /></Form.Item>
            <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
            <Form.Item name="description" label="描述"><Input /></Form.Item>
            <Form.Item name="icon" label="图标"><Input /></Form.Item>
            <Form.Item name="color" label="颜色"><Input /></Form.Item>
            <Form.Item name="gradient" label="渐变"><Input /></Form.Item>
            <Form.Item name="sort" label="排序"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="is_active" label="启用" valuePropName="checked"><Switch /></Form.Item>
          </Form>
        </Modal>
      </Card>
    </>
  );
};

export default SettingsPage;




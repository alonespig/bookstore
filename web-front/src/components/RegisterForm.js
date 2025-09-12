import React, { useState, useEffect } from 'react';
import { Form, Input, Button, message, Spin } from 'antd';
import { UserOutlined, LockOutlined, MailOutlined, PhoneOutlined, SafetyOutlined } from '@ant-design/icons';
import { userAPI, captchaAPI } from '../api';

const RegisterForm = ({ onSwitchToLogin, onRegisterSuccess }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [captchaLoading, setCaptchaLoading] = useState(false);
  const [captchaData, setCaptchaData] = useState(null);

  // 组件加载时获取验证码
  useEffect(() => {
    generateCaptcha();
  }, []);

  // 生成验证码
  const generateCaptcha = async () => {
    try {
      setCaptchaLoading(true);
      const response = await captchaAPI.generate();
      if (response.code === 0) {
        setCaptchaData(response.data);
        form.setFieldsValue({ captcha_id: response.data.captcha_id });
      }
    } catch (error) {
      message.error('获取验证码失败');
    } finally {
      setCaptchaLoading(false);
    }
  };

  // 处理注册
  const handleRegister = async (values) => {
    try {
      setLoading(true);
      const response = await userAPI.register({
        username: values.username,
        password: values.password,
        confirm_password: values.confirm_password,
        email: values.email,
        phone: values.phone,
        captcha_id: values.captcha_id,
        captcha_value: values.captcha_value,
      });

      if (response.message === 'User registered successfully') {
        message.success('注册成功！请登录');
        onRegisterSuccess();
      } else {
        message.error(response.message || '注册失败');
        // 注册失败时刷新验证码
        generateCaptcha();
        form.setFieldsValue({ captcha_value: '' });
      }
    } catch (error) {
      message.error(error.message || '注册失败，请检查网络连接');
      // 注册失败时刷新验证码
      generateCaptcha();
      form.setFieldsValue({ captcha_value: '' });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth-container">
      <div className="auth-card">
        <div className="auth-header">
          <h1 className="auth-title">创建账户</h1>
          <p className="auth-subtitle">请填写以下信息完成注册</p>
        </div>

        <Form
          form={form}
          name="register"
          onFinish={handleRegister}
          autoComplete="off"
          layout="vertical"
        >
          <div className="form-item">
            <Form.Item
              name="username"
              rules={[
                { required: true, message: '请输入用户名！' },
                { min: 3, message: '用户名至少3个字符！' }
              ]}
            >
              <Input
                prefix={<UserOutlined />}
                placeholder="用户名"
                size="large"
                style={{ height: '45px' }}
              />
            </Form.Item>
          </div>

          <div className="form-item">
            <Form.Item
              name="email"
              rules={[
                { required: true, message: '请输入邮箱！' },
                { type: 'email', message: '请输入有效的邮箱地址！' }
              ]}
            >
              <Input
                prefix={<MailOutlined />}
                placeholder="邮箱地址"
                size="large"
                style={{ height: '45px' }}
              />
            </Form.Item>
          </div>

          <div className="form-item">
            <Form.Item
              name="phone"
              rules={[
                { required: true, message: '请输入手机号！' },
                { pattern: /^1[3-9]\d{9}$/, message: '请输入有效的手机号！' }
              ]}
            >
              <Input
                prefix={<PhoneOutlined />}
                placeholder="手机号码"
                size="large"
                style={{ height: '45px' }}
              />
            </Form.Item>
          </div>

          <div className="form-item">
            <Form.Item
              name="password"
              rules={[
                { required: true, message: '请输入密码！' },
                { min: 6, message: '密码至少6个字符！' }
              ]}
            >
              <Input.Password
                prefix={<LockOutlined />}
                placeholder="密码"
                size="large"
                style={{ height: '45px' }}
              />
            </Form.Item>
          </div>

          <div className="form-item">
            <Form.Item
              name="confirm_password"
              dependencies={['password']}
              rules={[
                { required: true, message: '请确认密码！' },
                ({ getFieldValue }) => ({
                  validator(_, value) {
                    if (!value || getFieldValue('password') === value) {
                      return Promise.resolve();
                    }
                    return Promise.reject(new Error('两次输入的密码不一致！'));
                  },
                }),
              ]}
            >
              <Input.Password
                prefix={<LockOutlined />}
                placeholder="确认密码"
                size="large"
                style={{ height: '45px' }}
              />
            </Form.Item>
          </div>

          <div className="form-item">
            <Form.Item
              name="captcha_value"
              rules={[{ required: true, message: '请输入验证码！' }]}
            >
              <div className="captcha-container">
                <Input
                  prefix={<SafetyOutlined />}
                  placeholder="验证码"
                  size="large"
                  style={{ height: '45px' }}
                  className="captcha-input"
                />
                {captchaData && (
                  <img
                    src={captchaData.captcha_image}
                    alt="验证码"
                    className="captcha-image"
                    onClick={generateCaptcha}
                    title="点击刷新验证码"
                  />
                )}
                {captchaLoading && (
                  <div style={{ width: '120px', height: '40px', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <Spin size="small" />
                  </div>
                )}
              </div>
            </Form.Item>
          </div>

          {/* 隐藏的captcha_id字段 */}
          <Form.Item name="captcha_id" hidden>
            <Input />
          </Form.Item>

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              className="submit-button"
              loading={loading}
              size="large"
            >
              注册
            </Button>
          </Form.Item>
        </Form>

        <div className="switch-form">
          已有账户？
          <span className="switch-link" onClick={onSwitchToLogin}>
            立即登录
          </span>
        </div>
      </div>
    </div>
  );
};

export default RegisterForm;

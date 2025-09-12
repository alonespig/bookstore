import React, { useState, useEffect } from 'react';
import { Form, Input, Button, message, Spin } from 'antd';
import { UserOutlined, LockOutlined, SafetyOutlined } from '@ant-design/icons';
import { userAPI, captchaAPI } from '../api';

const LoginForm = ({ onSwitchToRegister, onLoginSuccess }) => {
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

  // 处理登录
  const handleLogin = async (values) => {
    try {
      setLoading(true);
      const response = await userAPI.login({
        username: values.username,
        password: values.password,
        captcha_id: values.captcha_id,
        captcha_value: values.captcha_value,
      });

      if (response.code === 0) {
        message.success('登录成功！');
        // 保存token和用户信息
        localStorage.setItem('token', response.data.access_token);
        localStorage.setItem('user', JSON.stringify(response.data.user_info));
        onLoginSuccess();
      } else {
        message.error(response.message || '登录失败');
        // 登录失败时刷新验证码
        generateCaptcha();
        form.setFieldsValue({ captcha_value: '' });
      }
    } catch (error) {
      message.error(error.message || '登录失败，请检查网络连接');
      // 登录失败时刷新验证码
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
          <h1 className="auth-title">欢迎回来</h1>
          <p className="auth-subtitle">请登录您的账户</p>
        </div>

        <Form
          form={form}
          name="login"
          onFinish={handleLogin}
          autoComplete="off"
          layout="vertical"
        >
          <div className="form-item">
            <Form.Item
              name="username"
              rules={[{ required: true, message: '请输入用户名！' }]}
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
              name="password"
              rules={[{ required: true, message: '请输入密码！' }]}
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
              登录
            </Button>
          </Form.Item>
        </Form>

        <div className="switch-form">
          还没有账户？
          <span className="switch-link" onClick={onSwitchToRegister}>
            立即注册
          </span>
        </div>
      </div>
    </div>
  );
};

export default LoginForm;

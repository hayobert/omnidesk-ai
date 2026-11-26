import { useState } from 'react'
import { Alert, Button, Card, Form, Input, Typography, App } from 'antd'
import { CustomerServiceOutlined, LockOutlined, MailOutlined, SafetyCertificateOutlined } from '@ant-design/icons'
import { useLocation, useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import { useAuthStore } from '../store/auth'
import type { AuthResult } from '../types/api'

const { Title, Text } = Typography

export default function LoginPage() {
const { message } = App.useApp()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const setSession = useAuthStore((s) => s.setSession)
  const navigate = useNavigate()
  const location = useLocation()

  async function submit(values: { tenant_slug?: string; tenant_name?: string; display_name?: string; email: string; password: string }) {
    setLoading(true); setError('')
    try {
      const result = mode === 'login'
        ? await api.login<AuthResult>({ email: values.email, password: values.password })
        : await api.register<AuthResult>({ tenant_name: values.tenant_name, tenant_slug: values.tenant_slug, display_name: values.display_name, email: values.email, password: values.password })
      setSession(result)
      message.success(mode === 'login' ? '登录成功' : '工作空间创建成功')
      navigate((location.state as { from?: string } | null)?.from || '/', { replace: true })
    } catch (e) {
      setError(e instanceof Error ? e.message : '登录失败，请检查账号信息')
    } finally { setLoading(false) }
  }

  return (
    <div className="login-page">
      <div className="login-backdrop login-backdrop-one" /><div className="login-backdrop login-backdrop-two" />
      <div className="login-brand"><div className="brand-mark"><CustomerServiceOutlined /></div><span>OmniDesk</span><span className="login-brand-ai">AI</span></div>
      <Card className="login-card" bordered={false}>
        <div className="login-card-top"><div className="login-icon"><SafetyCertificateOutlined /></div><Text className="eyebrow">WELCOME BACK</Text><Title level={2}>登录工作空间</Title><Text type="secondary">{mode === 'login' ? '登录 OmniDesk AI 客服管理平台' : '创建企业工作空间并开始使用 OmniDesk'}</Text></div>
        {error && <Alert type="error" showIcon message={error} className="login-alert" />}
        <Form layout="vertical" size="large" onFinish={submit} initialValues={{ email: '' }}>
          {mode === 'register' && <><Form.Item label="企业名称" name="tenant_name" rules={[{ required: true, message: '请输入企业名称' }]}><Input placeholder="例如：Acme 客服团队" /></Form.Item><Form.Item label="企业标识" name="tenant_slug" rules={[{ required: true, message: '请输入企业标识' }]}><Input prefix={<CustomerServiceOutlined />} placeholder="例如：acme-support" autoComplete="organization" /></Form.Item><Form.Item label="管理员姓名" name="display_name" rules={[{ required: true, message: '请输入管理员姓名' }]}><Input placeholder="请输入姓名" /></Form.Item></>}
          <Form.Item label="邮箱地址" name="email" rules={[{ required: true, type: 'email', message: '请输入有效邮箱' }]}><Input prefix={<MailOutlined />} placeholder="name@company.com" autoComplete="username" /></Form.Item>
          <Form.Item label="密码" name="password" rules={[{ required: true, message: '请输入密码' }]}><Input.Password prefix={<LockOutlined />} placeholder="输入登录密码" autoComplete="current-password" /></Form.Item>
          <Button type="primary" htmlType="submit" block loading={loading} className="login-submit">{mode === 'login' ? '登录工作空间' : '创建工作空间'}</Button>
        </Form>
        <div className="login-foot"><Text type="secondary">{mode === 'login' ? '还没有工作空间？' : '已经有工作空间？'} </Text><Button type="link" size="small" onClick={() => { setMode(mode === 'login' ? 'register' : 'login'); setError('') }}>{mode === 'login' ? '立即注册' : '返回登录'}</Button></div>
      </Card>
      <div className="login-copyright">© {new Date().getFullYear()} OmniDesk AI · Customer Experience Platform</div>
    </div>
  )
}

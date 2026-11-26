import { useEffect, useState } from 'react'
import { Alert, Button, Card, Form, Input, Space, Spin, Tag, Typography, App } from 'antd'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api/client'
import { useAuthStore } from '../store/auth'
import type { InvitationPreview } from '../types/api'

const { Title, Text } = Typography

type RedeemValues = {
  email: string
  display_name: string
  password: string
  confirm_password: string
}

export default function AcceptInvitationPage() {
const { message } = App.useApp()
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const token = params.get('token') || ''
  const accessToken = useAuthStore((s) => s.accessToken)
  const user = useAuthStore((s) => s.user)
  const setSession = useAuthStore((s) => s.setSession)

  const [preview, setPreview] = useState<InvitationPreview | null>(null)
  const [previewLoading, setPreviewLoading] = useState(Boolean(token))
  const [previewError, setPreviewError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState('')

  useEffect(() => {
    let active = true
    setPreview(null)
    setSubmitError('')
    if (!token) {
      setPreviewError('邀请链接缺少令牌，请联系管理员重新发送邀请')
      setPreviewLoading(false)
      return () => { active = false }
    }
    setPreviewError('')
    setPreviewLoading(true)
    api.previewInvitation(token)
      .then((data) => { if (active) setPreview(data) })
      .catch((e: unknown) => {
        if (active) setPreviewError(e instanceof Error ? e.message : '邀请信息加载失败，请检查链接是否有效')
      })
      .finally(() => { if (active) setPreviewLoading(false) })
    return () => { active = false }
  }, [token])

  async function bind() {
    if (!token) {
      message.error('邀请链接缺少令牌，请联系管理员重新发送邀请')
      return
    }
    setSubmitting(true)
    setSubmitError('')
    try {
      const result = await api.bindInvitation(token)
      setSession(result)
      message.success('已加入工作空间')
      navigate('/', { replace: true })
    } catch (e) {
      setSubmitError(e instanceof Error ? e.message : '加入工作空间失败，请稍后重试')
    } finally {
      setSubmitting(false)
    }
  }

  async function redeem(values: RedeemValues) {
    if (!token) {
      message.error('邀请链接缺少令牌，请联系管理员重新发送邀请')
      return
    }
    setSubmitting(true)
    setSubmitError('')
    try {
      const result = await api.redeemInvitation({
        token,
        email: values.email.trim(),
        display_name: values.display_name.trim(),
        password: values.password,
      })
      setSession(result)
      message.success('加入工作空间成功')
      navigate('/', { replace: true })
    } catch (e) {
      setSubmitError(e instanceof Error ? e.message : '接受邀请失败，请稍后重试')
    } finally {
      setSubmitting(false)
    }
  }

  const currentAccount = user?.display_name
    ? `${user.display_name}${user.email ? `（${user.email}）` : ''}`
    : user?.email || '已登录用户'

  return <div className="login-page">
    <div className="login-backdrop login-backdrop-one" /><div className="login-backdrop login-backdrop-two" />
    <div className="login-brand"><span>OmniDesk</span><span className="login-brand-ai">AI</span></div>
    <Card className="login-card" bordered={false}>
      <div className="login-card-top"><div className="login-icon">✦</div><Title level={2}>接受团队邀请</Title><Text type="secondary">确认邀请信息后加入 OmniDesk AI 工作空间。</Text></div>

      {!token && <Alert type="error" showIcon message="邀请链接无效" description="链接中没有找到邀请令牌，请联系管理员重新发送。" className="login-alert" />}
      {token && previewLoading && <div style={{ textAlign: 'center', padding: 24 }}><Spin tip="正在读取邀请信息…" /></div>}
      {token && !previewLoading && previewError && <Alert type="error" showIcon message="邀请信息加载失败" description={previewError} className="login-alert" />}

      {preview && <div style={{ padding: 16, borderRadius: 12, background: '#fafbfe', border: '1px solid #edf0f5' }}>
        <Text strong style={{ fontSize: 16 }}>{preview.tenant_name}</Text>
        <div><Text type="secondary">工作空间标识：{preview.tenant_slug}</Text></div>
        <div style={{ marginTop: 10 }}>
          <Text type="secondary" style={{ fontSize: 12 }}>加入后角色</Text>
          <Space wrap size={[6, 6]} style={{ marginTop: 6, display: 'flex' }}>
            {preview.role_names.length > 0
              ? preview.role_names.map((name) => <Tag key={name} color="blue">{name}</Tag>)
              : <Tag>默认成员角色</Tag>}
          </Space>
        </div>
      </div>}

      {preview && (accessToken ? <>
        <Alert type="info" showIcon className="login-alert" message="使用当前账号加入" description={`当前账号：${currentAccount}`} />
        {submitError && <Alert type="error" showIcon message={submitError} className="login-alert" />}
        <Button type="primary" block className="login-submit" loading={submitting} onClick={() => void bind()}>加入当前工作空间</Button>
      </> : <>
        {submitError && <Alert type="error" showIcon message={submitError} className="login-alert" />}
        <Form layout="vertical" size="large" onFinish={(values: RedeemValues) => void redeem(values)} disabled={submitting}>
          <Form.Item name="email" label="邮箱" rules={[{ required: true, type: 'email', message: '请输入有效邮箱' }]}>
            <Input placeholder="name@company.com" autoComplete="email" />
          </Form.Item>
          <Form.Item name="display_name" label="姓名" rules={[{ required: true, whitespace: true, max: 128, message: '请输入你的姓名' }]}>
            <Input placeholder="请输入你的姓名" />
          </Form.Item>
          <Form.Item name="password" label="设置密码" rules={[{ required: true, min: 12, max: 128, message: '密码长度必须为 12–128 个字符' }]}>
            <Input.Password placeholder="至少 12 个字符" />
          </Form.Item>
          <Form.Item name="confirm_password" label="确认密码" dependencies={['password']} rules={[
            { required: true, message: '请再次输入密码' },
            ({ getFieldValue }) => ({
              validator(_, value: string) {
                return !value || getFieldValue('password') === value
                  ? Promise.resolve()
                  : Promise.reject(new Error('两次输入的密码不一致'))
              },
            }),
          ]}>
            <Input.Password placeholder="再次输入密码" />
          </Form.Item>
          <Button type="primary" htmlType="submit" block className="login-submit" loading={submitting}>接受邀请并加入</Button>
        </Form>
      </>)}

      <div className="login-foot"><Text type="secondary">如果你没有预期收到此邀请，请联系企业管理员。</Text></div>
    </Card>
  </div>
}

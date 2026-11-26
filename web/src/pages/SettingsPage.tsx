import { useState } from 'react'
import { Avatar, Button, Card, Col, Form, Input, Modal, Row, Space, Typography, App, Upload } from 'antd'
import { LockOutlined, UserOutlined } from '@ant-design/icons'
import { api } from '../api/client'
import { useAuthStore } from '../store/auth'

const { Title, Text } = Typography
const AVATAR_PRESETS = ['#635bdb', '#1aa777', '#e98a1a', '#e5484d', '#3b82f6', '#0ea5e9', '#8b5cf6', '#ec4899']

function presetAvatarUrl(color: string, label: string): string {
  const initial = (label || 'U').slice(0, 1).toUpperCase()
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="96"><rect width="96" height="96" rx="48" fill="${color}"/><text x="48" y="60" text-anchor="middle" font-family="Arial,sans-serif" font-size="40" fill="#fff">${initial}</text></svg>`
  return `data:image/svg+xml,${encodeURIComponent(svg)}`
}

export default function SettingsPage() {
const { message } = App.useApp()
  const user = useAuthStore((s) => s.user)
  const tenant = useAuthStore((s) => s.tenant)
  const setIdentity = useAuthStore((s) => s.setIdentity)
  const [profileForm] = Form.useForm()
  const [passwordForm] = Form.useForm()
  const [renameOpen, setRenameOpen] = useState(false)
  const [passwordOpen, setPasswordOpen] = useState(false)
  const [workspaceForm] = Form.useForm()
  const [avatarUrl, setAvatarUrl] = useState(user?.avatar || '')
  const [preset, setPreset] = useState(AVATAR_PRESETS[0])

  const refreshSession = async () => {
    const identity = await api.getMe()
    setIdentity(identity.user, identity.tenant)
  }

  const selectPreset = async (color: string) => {
    const avatar = presetAvatarUrl(color, user?.display_name || user?.email || 'U')
    try {
      await api.updateProfile({ avatar })
      setPreset(color)
      setAvatarUrl(avatar)
      await refreshSession()
      message.success('头像已切换')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '头像切换失败')
    }
  }

  const saveProfile = async (values: { display_name?: string; avatar?: string }) => {
    try {
      await api.updateProfile({ display_name: values.display_name, avatar: values.avatar })
      message.success('个人资料已保存')
      profileForm.resetFields()
      await refreshSession()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    }
  }

  const savePassword = async (values: { current_password: string; new_password: string }) => {
    try {
      await api.changePassword(values)
      message.success('密码已修改，请重新登录')
      setPasswordOpen(false)
      passwordForm.resetFields()
      // 密码修改后撤销会话，强制重新登录
      useAuthStore.getState().clearSession()
      window.location.href = '/login'
    } catch (e) {
      message.error(e instanceof Error ? e.message : '密码修改失败')
    }
  }

  const saveWorkspace = async (values: { name: string }) => {
    try {
      await api.renameWorkspace(values.name)
      message.success('工作空间已更名')
      setRenameOpen(false)
      workspaceForm.resetFields()
      await refreshSession()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '更名失败')
    }
  }

  const handleAvatarUpload = async (file: File) => {
    try {
      const base64 = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(reader.result as string)
        reader.onerror = reject
        reader.readAsDataURL(file)
      })
      await api.updateProfile({ avatar: base64 })
      setAvatarUrl(base64)
      await refreshSession()
      message.success('头像已更新')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '头像上传失败')
    }
    return false
  }

  return (
    <div className="page-wrap">
      <div className="page-heading">
        <div>
          <Text className="eyebrow">SETTINGS</Text>
          <Title level={2}>个人与工作空间设置</Title>
          <Text type="secondary">管理个人资料、头像、工作空间名称与密码。</Text>
        </div>
      </div>
      <Row gutter={[16, 16]}>
        <Col xs={24} md={12}>
          <Card title="个人资料" className="surface-card" style={{ height: '100%' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 20, marginBottom: 20 }}>
              <Avatar size={72} src={avatarUrl || user?.avatar || undefined} icon={<UserOutlined />} style={{ background: preset }}>
                {(user?.display_name || user?.email || 'U').slice(0, 1).toUpperCase()}
              </Avatar>
              <div>
                <Text strong>{user?.display_name}</Text>
                <div><Text type="secondary">{user?.email}</Text></div>
              </div>
            </div>
            <div style={{ marginBottom: 16 }}>
              <Text type="secondary" style={{ fontSize: 12, display: 'block', marginBottom: 8 }}>预设头像</Text>
              <Space wrap>
                {AVATAR_PRESETS.map((color) => (
                  <Avatar key={color} size={32} style={{ background: color, cursor: 'pointer' }} icon={<UserOutlined />}
                    onClick={() => void selectPreset(color)} />
                ))}
              </Space>
            </div>
            <div style={{ marginBottom: 16 }}>
              <Text type="secondary" style={{ fontSize: 12 }}>上传头像（支持本地图片）</Text>
              <Upload accept="image/*" showUploadList={false} beforeUpload={handleAvatarUpload} style={{ marginTop: 8 }}>
                <Button icon={<UserOutlined />}>选择图片</Button>
              </Upload>
            </div>
            <Form form={profileForm} layout="vertical" onFinish={saveProfile} initialValues={{ display_name: user?.display_name }}>
              <Form.Item name="display_name" label="显示名称" rules={[{ required: true, max: 128 }]}>
                <Input placeholder="输入显示名称" />
              </Form.Item>
              <Form.Item>
                <Button type="primary" htmlType="submit">保存资料</Button>
              </Form.Item>
            </Form>
          </Card>
        </Col>
        <Col xs={24} md={12}>
          <Card title="工作空间" className="surface-card" style={{ height: '100%' }}>
            <div style={{ marginBottom: 16 }}>
              <Text strong>{tenant?.name}</Text>
              <div><Text type="secondary">{tenant?.slug}</Text></div>
            </div>
            <Button icon={<UserOutlined />} onClick={() => { workspaceForm.setFieldsValue({ name: tenant?.name }); setRenameOpen(true) }}>
              更名工作空间
            </Button>
          </Card>
          <Card title="修改密码" className="surface-card" style={{ marginTop: 16, height: 'calc(100% - 80px)' }}>
            <Button type="primary" icon={<LockOutlined />} onClick={() => setPasswordOpen(true)}>修改密码</Button>
          </Card>
        </Col>
      </Row>
      <Modal title="更名工作空间" open={renameOpen} onCancel={() => setRenameOpen(false)} onOk={() => workspaceForm.submit()} okText="保存" cancelText="取消">
        <Form form={workspaceForm} layout="vertical" onFinish={saveWorkspace}>
          <Form.Item name="name" label="工作空间名称" rules={[{ required: true, max: 128 }]}>
            <Input placeholder="输入新名称" />
          </Form.Item>
        </Form>
      </Modal>
      <Modal title="修改密码" open={passwordOpen} onCancel={() => setPasswordOpen(false)} onOk={() => passwordForm.submit()} okText="修改" cancelText="取消">
        <Form form={passwordForm} layout="vertical" onFinish={savePassword}>
          <Form.Item name="current_password" label="当前密码" rules={[{ required: true }]}>
            <Input.Password placeholder="输入当前密码" autoComplete="current-password" />
          </Form.Item>
          <Form.Item name="new_password" label="新密码" rules={[{ required: true, min: 12, message: '至少 12 位' }]}>
            <Input.Password placeholder="输入新密码（至少 12 位）" autoComplete="new-password" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

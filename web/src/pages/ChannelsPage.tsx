import { useMemo, useState } from 'react'
import { Alert, Button, Card, ColorPicker, Form, Input, Modal, Select, Space, Table, Tag, Typography, App } from 'antd'
import { ApiOutlined, CodeOutlined, EyeOutlined, PlusOutlined, SettingOutlined, WechatOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'
import type { Channel } from '../types/api'

const { Title, Text, Paragraph } = Typography

type WidgetSettings = {
  title: string
  subtitle: string
  welcome_message: string
  primary_color: string
  position: 'right' | 'left'
}

const defaultWidgetSettings: WidgetSettings = {
  title: '在线客服',
  subtitle: '通常会尽快回复您',
  welcome_message: '您好！欢迎咨询。请留下您的称呼和邮箱（选填），开始与客服沟通。',
  primary_color: '#635bdb',
  position: 'right',
}

function apiBaseForEmbed() {
  const configured = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '')
  return new URL(configured, window.location.origin).toString()
}

function widgetSettings(channel: Channel): WidgetSettings {
  const config = channel.config && typeof channel.config === 'object' ? channel.config as Record<string, unknown> : {}
  const widget = config.widget && typeof config.widget === 'object' ? config.widget as Record<string, unknown> : {}
  return {
    title: typeof widget.title === 'string' ? widget.title : defaultWidgetSettings.title,
    subtitle: typeof widget.subtitle === 'string' ? widget.subtitle : defaultWidgetSettings.subtitle,
    welcome_message: typeof widget.welcome_message === 'string' ? widget.welcome_message : defaultWidgetSettings.welcome_message,
    primary_color: typeof widget.primary_color === 'string' ? widget.primary_color : defaultWidgetSettings.primary_color,
    position: widget.position === 'left' ? 'left' : 'right',
  }
}

export default function ChannelsPage() {
const { message } = App.useApp()
  const [open, setOpen] = useState(false)
  const [integrationTarget, setIntegrationTarget] = useState<Channel | null>(null)
  const [widgetTarget, setWidgetTarget] = useState<Channel | null>(null)
  const [embedTarget, setEmbedTarget] = useState<Channel | null>(null)
  const [form] = Form.useForm()
  const [integrationForm] = Form.useForm()
  const [widgetForm] = Form.useForm<WidgetSettings>()
  const qc = useQueryClient()
  const query = useQuery({ queryKey: ['channels'], queryFn: () => api.get<unknown>('/channels') })
  const channels = unwrapItems<Channel>(query.data)

  const create = useMutation({
    mutationFn: (values: Record<string, unknown>) => {
      const allowedOrigins = Array.isArray(values.allowed_origins)
        ? values.allowed_origins.map((value) => String(value).trim()).filter(Boolean)
        : []
      const payload = {
        name: values.name,
        type: values.type,
        allowed_origins: allowedOrigins,
        config: values.type === 'web' ? { widget: defaultWidgetSettings } : {},
      }
      return api.post('/channels', payload)
    },
    onSuccess: () => {
      message.success('渠道创建成功')
      setOpen(false)
      form.resetFields()
      void qc.invalidateQueries({ queryKey: ['channels'] })
    },
    onError: (error) => message.error(error instanceof Error ? error.message : '创建失败'),
  })

  const configure = useMutation({
    mutationFn: ({ channelID, value }: { channelID: string; value: object }) => api.post(`/channels/${channelID}/integrations`, value),
    onSuccess: () => {
      message.success('渠道集成配置已加密保存')
      setIntegrationTarget(null)
      integrationForm.resetFields()
      void qc.invalidateQueries({ queryKey: ['channels'] })
    },
    onError: (error) => message.error(error instanceof Error ? error.message : '集成配置失败'),
  })

  const saveWidget = useMutation({
    mutationFn: ({ channel, value }: { channel: Channel; value: WidgetSettings }) => {
      const current = channel.config && typeof channel.config === 'object' ? channel.config : {}
      return api.patch(`/channels/${channel.id}`, { config: { ...current, widget: value } })
    },
    onSuccess: () => {
      message.success('客服组件设置已保存')
      setWidgetTarget(null)
      void qc.invalidateQueries({ queryKey: ['channels'] })
    },
    onError: (error) => message.error(error instanceof Error ? error.message : '保存组件设置失败'),
  })

  const embedCode = useMemo(() => {
    if (!embedTarget?.public_key) return ''
    const scriptURL = `${window.location.origin}/omnidesk-widget.js`
    const apiBase = apiBaseForEmbed()
    return `<script\n  src="${scriptURL}"\n  data-public-key="${embedTarget.public_key}"\n  data-api-base="${apiBase}"\n  async\n></script>`
  }, [embedTarget])

  const previewURL = embedTarget?.public_key
    ? `${window.location.origin}/widget-preview.html?publicKey=${encodeURIComponent(embedTarget.public_key)}&apiBase=${encodeURIComponent(apiBaseForEmbed())}`
    : ''

  const columns = [
    {
      title: '渠道名称', dataIndex: 'name', render: (value: string, row: Channel) => (
        <Space>
          <div className="channel-icon">{row.type === 'whatsapp' ? <WechatOutlined /> : <ApiOutlined />}</div>
          <div><Text strong>{value}</Text><div className="table-secondary">{row.type.toUpperCase()}</div></div>
        </Space>
      ),
    },
    { title: '类型', dataIndex: 'type', render: (value: string) => <Tag color={value === 'web' ? 'blue' : value === 'api' ? 'purple' : 'green'}>{value}</Tag> },
    { title: '状态', dataIndex: 'status', render: (value: string) => <Tag color={value === 'active' ? 'success' : 'default'}>{value}</Tag> },
    { title: 'Public Key', dataIndex: 'public_key', render: (value: string) => value ? <Text copyable>{value}</Text> : '—' },
    { title: '创建时间', dataIndex: 'created_at', render: (value: string) => value ? new Date(value).toLocaleDateString('zh-CN') : '—' },
    {
      title: '操作', render: (_: unknown, row: Channel) => row.type === 'web'
        ? <Space wrap>
            <Button size="small" icon={<SettingOutlined />} onClick={() => { setWidgetTarget(row); widgetForm.setFieldsValue(widgetSettings(row)) }}>组件设置</Button>
            <Button size="small" icon={<CodeOutlined />} onClick={() => setEmbedTarget(row)}>安装代码</Button>
          </Space>
        : row.type === 'whatsapp' || row.type === 'telegram'
          ? <Button size="small" onClick={() => { setIntegrationTarget(row); integrationForm.setFieldsValue({ provider: row.type }) }}>配置集成</Button>
          : <Text type="secondary">—</Text>,
    },
  ]

  return (
    <div className="page-wrap">
      <div className="page-heading">
        <div><Text className="eyebrow">OMNICHANNEL</Text><Title level={2}>渠道管理</Title><Text type="secondary">管理 Web、API、WhatsApp 与 Telegram 接入渠道。</Text></div>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>创建渠道</Button>
      </div>
      <Card className="surface-card">
        <Table rowKey="id" columns={columns} dataSource={channels} loading={query.isLoading} pagination={{ pageSize: 10 }} />
      </Card>

      <Modal title="创建渠道" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={create.isPending} okText="创建" cancelText="取消">
        <Form form={form} layout="vertical" onFinish={(values) => create.mutate(values)}>
          <Form.Item name="name" label="渠道名称" rules={[{ required: true }]}><Input placeholder="例如：官网客服" /></Form.Item>
          <Form.Item name="type" label="渠道类型" rules={[{ required: true }]}><Select placeholder="选择渠道类型" options={[{ value: 'web', label: 'Web Widget' }, { value: 'api', label: 'Server API' }, { value: 'whatsapp', label: 'WhatsApp Cloud API' }, { value: 'telegram', label: 'Telegram Bot' }]} /></Form.Item>
          <Form.Item name="allowed_origins" label="允许访问的域名（Web 渠道必填，回车或逗号分隔）" rules={[({ getFieldValue }) => ({ validator(_, value) { if (getFieldValue('type') === 'web' && (!Array.isArray(value) || !value.length)) return Promise.reject(new Error('Web 渠道必须配置至少一个允许域名')); return Promise.resolve() } })]}><Select mode="tags" tokenSeparators={[',']} placeholder="输入域名后回车" /></Form.Item>
        </Form>
      </Modal>

      <Modal title={`配置 ${integrationTarget?.type === 'whatsapp' ? 'WhatsApp' : 'Telegram'} 集成`} open={!!integrationTarget} onCancel={() => setIntegrationTarget(null)} onOk={() => integrationForm.submit()} confirmLoading={configure.isPending} okText="加密保存" cancelText="取消">
        <Form form={integrationForm} layout="vertical" onFinish={(values) => { const { provider, webhook_secret, ...credentials } = values; configure.mutate({ channelID: integrationTarget!.id, value: { provider, credentials, webhook_secret } }) }}>
          <Form.Item name="provider" hidden><Input /></Form.Item>
          {integrationTarget?.type === 'whatsapp' ? <>
            <Form.Item name="access_token" label="Access Token" rules={[{ required: true }]}><Input.Password /></Form.Item>
            <Form.Item name="phone_number_id" label="Phone Number ID" rules={[{ required: true }]}><Input /></Form.Item>
            <Form.Item name="app_secret" label="App Secret" rules={[{ required: true }]}><Input.Password /></Form.Item>
            <Form.Item name="verify_token" label="Verify Token" rules={[{ required: true }]}><Input.Password /></Form.Item>
          </> : <>
            <Form.Item name="bot_token" label="Bot Token" rules={[{ required: true }]}><Input.Password /></Form.Item>
            <Form.Item name="webhook_secret" label="Webhook Secret" rules={[{ required: true }]}><Input.Password /></Form.Item>
          </>}
        </Form>
      </Modal>

      <Modal title="在线客服组件设置" open={!!widgetTarget} onCancel={() => setWidgetTarget(null)} onOk={() => widgetForm.submit()} confirmLoading={saveWidget.isPending} okText="保存设置" cancelText="取消">
        <Form form={widgetForm} layout="vertical" onFinish={(value) => widgetTarget && saveWidget.mutate({ channel: widgetTarget, value })}>
          <Form.Item name="title" label="组件标题" rules={[{ required: true, max: 40 }]}><Input maxLength={40} placeholder="在线客服" /></Form.Item>
          <Form.Item name="subtitle" label="副标题" rules={[{ max: 80 }]}><Input maxLength={80} placeholder="通常会尽快回复您" /></Form.Item>
          <Form.Item name="welcome_message" label="欢迎语" rules={[{ required: true, max: 500 }]}><Input.TextArea rows={3} maxLength={500} showCount /></Form.Item>
          <Form.Item name="primary_color" label="主题色" rules={[{ required: true }]} normalize={(value: unknown) => typeof value === 'string' ? value : String((value as { toHexString?: () => string }).toHexString?.() ?? '')}><ColorPicker showText /></Form.Item>
          <Form.Item name="position" label="组件位置" rules={[{ required: true }]}><Select options={[{ value: 'right', label: '右下角' }, { value: 'left', label: '左下角' }]} /></Form.Item>
        </Form>
      </Modal>

      <Modal title="安装在线客服组件" open={!!embedTarget} onCancel={() => setEmbedTarget(null)} footer={[
        <Button key="preview" icon={<EyeOutlined />} onClick={() => previewURL && window.open(previewURL, '_blank', 'noopener,noreferrer')}>打开预览</Button>,
        <Text key="copy" copyable={{ text: embedCode, onCopy: () => message.success('安装代码已复制') }} strong style={{ alignSelf: 'center' }}>复制安装代码</Text>,
      ]} width={680}>
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          <Alert type="info" showIcon message="将下面的代码放到企业网站页面的 </body> 前。" description="请确认已在创建渠道时填写当前网站的完整 Origin（包含 https://，不包含路径）。" />
          <Input.TextArea value={embedCode} readOnly rows={5} style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace', fontSize: 12 }} />
          <Paragraph type="secondary" style={{ marginBottom: 0 }}>渠道：{embedTarget?.name} · Public Key：{embedTarget?.public_key}</Paragraph>
          <Paragraph type="secondary" style={{ marginBottom: 0 }}>组件使用访客专用 Token，不会暴露企业管理员 JWT 或渠道集成密钥。消息通过现有公开 Web API 发送。</Paragraph>
        </Space>
      </Modal>
    </div>
  )
}

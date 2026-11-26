import { useQuery } from '@tanstack/react-query'
import { Alert, Card, Col, List, Progress, Row, Skeleton, Space, Statistic, Tag, Typography } from 'antd'
import { ArrowUpOutlined, RobotOutlined, MessageOutlined, TeamOutlined, ReconciliationOutlined } from '@ant-design/icons'
import { api, unwrapItems } from '../api/client'
import type { Conversation, Ticket as TicketModel } from '../types/api'

const { Title, Text } = Typography

export default function DashboardPage() {
  const conversations = useQuery({ queryKey: ['dashboard', 'conversations'], queryFn: () => api.get<unknown>('/conversations?page=1&page_size=8') })
  const customers = useQuery({ queryKey: ['dashboard', 'customers'], queryFn: () => api.get<unknown>('/customers?page=1&page_size=1') })
  const tickets = useQuery({ queryKey: ['dashboard', 'tickets'], queryFn: () => api.get<unknown>('/tickets?page=1&page_size=8') })
  const models = useQuery({ queryKey: ['dashboard', 'ai-models'], queryFn: () => api.get<unknown>('/ai/models') })
  const readiness = useQuery({ queryKey: ['dashboard', 'readiness'], queryFn: async () => {
    const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
    const origin = /^https?:\/\//i.test(base) ? new URL(base).origin : window.location.origin
    const response = await fetch(`${origin}/readyz`)
    return response.ok
  }, refetchInterval: 30000 })
  const convItems = unwrapItems<Conversation>(conversations.data)
  const customerTotal = (customers.data as { pagination?: { total?: number } } | undefined)?.pagination?.total ?? (customers.data as { total?: number } | undefined)?.total ?? 0
  const ticketItems = unwrapItems<TicketModel>(tickets.data)
  const conversationTotal = (conversations.data as { pagination?: { total?: number } } | undefined)?.pagination?.total ?? convItems.length
  const ticketTotal = (tickets.data as { pagination?: { total?: number } } | undefined)?.pagination?.total ?? ticketItems.length
  const aiModelCount = unwrapItems<{ status: string }>(models.data).filter((model) => model.status === 'active').length
  const aiStatus = models.isError ? '无权限' : models.isLoading ? '检测中' : aiModelCount > 0 ? '已配置' : '待配置'
  const openCount = convItems.filter((item) => item.status === 'open').length
  const urgentCount = ticketItems.filter((item) => item.priority === 'urgent').length

  return <div className="page-wrap">
    <div className="page-heading"><div><Text className="eyebrow">OVERVIEW</Text><Title level={2}>工作概览</Title><Text type="secondary">查看客服运营、AI 会话与客户服务的实时概况。</Text></div><div className="heading-date">{new Intl.DateTimeFormat('zh-CN', { dateStyle: 'full' }).format(new Date())}</div></div>
    {(conversations.isError || customers.isError || tickets.isError || models.isError || readiness.isError) && <Alert type="warning" showIcon message="部分运营数据暂不可用" description="请确认账号具有对应模块权限，或稍后刷新。" className="mb-16" />}
    <Row gutter={[16, 16]}>
      <Col xs={24} sm={12} xl={6}><MetricCard title="客户总数" value={customerTotal} icon={<TeamOutlined />} tone="blue" foot="已纳入客户档案" loading={customers.isLoading} /></Col>
      <Col xs={24} sm={12} xl={6}><MetricCard title="近期会话" value={conversationTotal} icon={<MessageOutlined />} tone="violet" foot={`${openCount} 个会话处于开放状态`} loading={conversations.isLoading} /></Col>
      <Col xs={24} sm={12} xl={6}><MetricCard title="工单总览" value={ticketTotal} icon={<ReconciliationOutlined />} tone="orange" foot={`${urgentCount} 个紧急工单`} loading={tickets.isLoading} /></Col>
      <Col xs={24} sm={12} xl={6}><MetricCard title="AI 服务" value={aiStatus} icon={<RobotOutlined />} tone="green" foot={models.isError ? '无法读取模型配置，请检查权限' : `${aiModelCount} 个启用模型`} /></Col>
    </Row>
    <Row gutter={[16, 16]} className="dashboard-lower">
      <Col xs={24} xl={15}><Card className="surface-card" title="最近会话" extra={<a href="/inbox">查看全部 <ArrowUpOutlined /></a>}>
        {conversations.isLoading ? <Skeleton active /> : <List dataSource={convItems.slice(0, 6)} locale={{ emptyText: '暂无会话数据' }} renderItem={(item) => <List.Item><List.Item.Meta avatar={<div className="list-avatar">{(item.customer_name || '访').slice(0, 1)}</div>} title={<span className="list-title">{item.customer_name || '访客'} <Text type="secondary" className="list-subject">{item.subject || '未命名会话'}</Text></span>} description={<Space size={8}><Tag color={item.handling_mode === 'ai' ? 'purple' : 'blue'}>{item.handling_mode === 'ai' ? 'AI 接待' : '人工接待'}</Tag><Text type="secondary">{item.channel_name || '未知渠道'}</Text></Space>} /> <Tag color={item.status === 'open' ? 'success' : 'default'}>{statusLabel(item.status)}</Tag></List.Item>} />}
      </Card></Col>
      <Col xs={24} xl={9}><Card className="surface-card" title="平台能力" extra={<Tag color={readiness.data ? 'success' : 'error'}>{readiness.isLoading ? '检测中' : readiness.data ? '依赖就绪' : '依赖异常'}</Tag>}>
        <div className="capability-item"><div className="capability-icon purple"><RobotOutlined /></div><div className="capability-copy"><Text strong>AI Agent Runtime</Text><Text type="secondary">Eino · 模型调用与工具执行</Text></div><Tag color={models.isError ? 'error' : aiModelCount > 0 ? 'success' : 'warning'}>{aiStatus}</Tag></div>
        <div className="capability-item"><div className="capability-icon blue"><MessageOutlined /></div><div className="capability-copy"><Text strong>消息事件总线</Text><Text type="secondary">Redis Streams · Outbox</Text></div><Tag color={readiness.data ? 'success' : 'error'}>{readiness.data ? '就绪' : '异常'}</Tag></div>
        <div className="capability-item"><div className="capability-icon green"><TeamOutlined /></div><div className="capability-copy"><Text strong>多租户隔离</Text><Text type="secondary">JWT · PostgreSQL RLS</Text></div><Tag color="blue">已启用</Tag></div>
        <div className="usage-block"><div className="usage-head"><Text strong>当前工作空间</Text><Text type="secondary">服务状态</Text></div><Progress percent={100} showInfo={false} strokeColor="#20a779" trailColor="#edf1f5" /><Text type="secondary" className="usage-caption">{readiness.data ? 'API、PostgreSQL 与 Redis 健康检查通过' : '正在检查 API 依赖服务'}</Text></div>
      </Card></Col>
    </Row>
  </div>
}

function MetricCard({ title, value, icon, tone, foot, loading }: { title: string; value: string | number; icon: React.ReactNode; tone: string; foot: string; loading?: boolean }) {
  return <Card className="metric-card" bordered={false}><div className="metric-top"><Text type="secondary">{title}</Text><div className={`metric-icon ${tone}`}>{icon}</div></div>{loading ? <Skeleton active paragraph={false} /> : <Statistic value={value} valueStyle={{ fontSize: 29, fontWeight: 650, color: '#172235' }} />}<Text type="secondary" className="metric-foot">{foot}</Text></Card>
}
function statusLabel(status: string) { return ({ open: '开放', pending: '待处理', resolved: '已解决', closed: '已关闭' } as Record<string, string>)[status] || status }

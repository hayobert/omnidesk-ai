import { Card, Col, Descriptions, Empty, Row, Statistic, Table, Tag, Typography } from 'antd'
import { useQuery } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'

const { Title, Text } = Typography

type Usage = { metric: string; quantity: number; unit: string }
type Invoice = { id: string; invoice_no?: string; status: string; currency: string; total_minor: number; issued_at?: string; created_at: string }
type SubscriptionResponse = { status?: string; subscription?: { status: string }; plan?: { name?: string; code?: string } }

export default function BillingPage() {
  const usage = useQuery({ queryKey: ['billing', 'usage'], queryFn: () => api.get<unknown>('/billing/usage') })
  const subscription = useQuery({ queryKey: ['billing', 'subscription'], queryFn: () => api.get<SubscriptionResponse>('/billing/subscription') })
  const plans = useQuery({ queryKey: ['billing', 'plans'], queryFn: () => api.get<unknown>('/billing/plans') })
  const invoices = useQuery({ queryKey: ['billing', 'invoices'], queryFn: () => api.get<unknown>('/billing/invoices') })
  const usageItems = unwrapItems<Usage>((usage.data as { items?: Usage[] } | undefined)?.items || usage.data)
  const invoiceItems = unwrapItems<Invoice>(invoices.data)
  const planItems = unwrapItems<Record<string, unknown>>(plans.data)
  const columns = [
    { title: '账单编号', dataIndex: 'invoice_no', render: (v: string, row: Invoice) => v || row.id.slice(0, 12) },
    { title: '金额', dataIndex: 'total_minor', render: (v: number, row: Invoice) => `${(v / 100).toFixed(2)} ${(row.currency || 'USD').toUpperCase()}` },
    { title: '状态', dataIndex: 'status', render: (v: string) => <Tag color={v === 'paid' ? 'success' : 'default'}>{v}</Tag> },
    { title: '创建时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleDateString('zh-CN') },
  ]
  return <div className="page-wrap"><div className="page-heading"><div><Text className="eyebrow">BILLING & USAGE</Text><Title level={2}>套餐与用量</Title><Text type="secondary">查看当前订阅、资源消耗与账单记录。</Text></div></div>
    <Row gutter={[16, 16]}><Col xs={24} md={8}><Card className="metric-card"><Text type="secondary">当前套餐</Text><Title level={3}>{subscription.data?.plan?.name || subscription.data?.plan?.code || '未订阅套餐'}</Title><Tag color={(subscription.data?.subscription?.status || subscription.data?.status) === 'active' ? 'success' : 'default'}>{subscription.data?.subscription?.status || subscription.data?.status || 'unknown'}</Tag></Card></Col><Col xs={24} md={8}><Card className="metric-card"><Statistic title="用量指标" value={usageItems.length} suffix="项" /></Card></Col><Col xs={24} md={8}><Card className="metric-card"><Statistic title="账单记录" value={invoiceItems.length} suffix="张" /></Card></Col></Row>
    <Row gutter={[16, 16]} className="dashboard-lower"><Col xs={24} xl={12}><Card className="surface-card" title="用量明细">{usage.isLoading ? <Text type="secondary">加载中…</Text> : usageItems.length ? <Table rowKey={(r) => r.metric} columns={[{ title: '指标', dataIndex: 'metric' }, { title: '用量', dataIndex: 'quantity' }, { title: '单位', dataIndex: 'unit' }]} dataSource={usageItems} pagination={false} /> : <Empty description="暂无用量记录" />}</Card></Col><Col xs={24} xl={12}><Card className="surface-card" title="可用套餐">{planItems.length ? <Descriptions column={1} items={planItems.map((p, i) => ({ key: String(p.id || i), label: String(p.name || p.code || `套餐 ${i + 1}`), children: String(p.description || p.status || '—') }))} /> : <Empty description="暂无套餐信息" />}</Card></Col></Row>
    <Card className="surface-card billing-invoices" title="账单记录"><Table rowKey="id" columns={columns} dataSource={invoiceItems} loading={invoices.isLoading} locale={{ emptyText: '暂无账单' }} pagination={{ pageSize: 8 }} /></Card>
  </div>
}

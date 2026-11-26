import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, Button, Card, Col, DatePicker, Empty, Form, Input, App, Modal, Progress, Row, Select, Segmented, Space, Statistic, Table, Tabs, Tag, Typography } from 'antd'
import { BarChartOutlined, DownloadOutlined, FileAddOutlined, ReloadOutlined, RobotOutlined, TeamOutlined, MessageOutlined } from '@ant-design/icons'
import dayjs, { Dayjs } from 'dayjs'
import { api, downloadFile, unwrapItems } from '../api/client'

const { Title, Text } = Typography
type Envelope<T> = { range?: { from: string; to: string; timezone: string }; items?: T[] }
type Overview = {
  conversations: { created: number; resolved: number; active_now: number; customers_contacted: number }
  messages: { total: number; from_customers: number; from_agents: number; from_ai: number }
  ai: { runs: number; failed: number; input_tokens: number; output_tokens: number; total_tokens: number; avg_latency_ms: number }
  avg_first_response_seconds: number
}
type Trend = { date: string; created: number; resolved: number; messages: number }
type Channel = { name: string; type: string; conversations: number; resolved: number; messages: number; customers: number }
type Agent = { agent_id: string; name: string; email: string; assigned: number; resolved: number; active: number; messages: number; avg_first_response_seconds: number }
type AIModel = { provider: string; model: string; runs: number; succeeded: number; failed: number; input_tokens: number; output_tokens: number; avg_latency_ms: number }
type Customer = { customer_id: string; name: string; email: string; conversations: number; last_contact: string }
type SavedReport = { id: string; name: string; report_type: string; created_at: string; config?: { from?: string; to?: string } }

const number = (v?: number) => (v ?? 0).toLocaleString('zh-CN')
const seconds = (v?: number) => !v ? '—' : v < 60 ? `${Math.round(v)} 秒` : `${Math.round(v / 60)} 分钟`
const reportNames: Record<string, string> = { conversations: '会话明细', channels: '渠道表现', agents: '坐席绩效', ai_usage: 'AI 用量' }

export default function AnalyticsPage() {
const { message } = App.useApp()
  const [days, setDays] = useState<number>(30)
  const [from, setFrom] = useState<Dayjs>(() => dayjs().subtract(29, 'day').startOf('day'))
  const [to, setTo] = useState<Dayjs>(() => dayjs().startOf('day'))
  const [savedOpen, setSavedOpen] = useState(false)
  const [activeTab, setActiveTab] = useState('trend')
  const [form] = Form.useForm()
  const qc = useQueryClient()
  const range = useMemo(() => `from=${from.format('YYYY-MM-DD')}&to=${to.format('YYYY-MM-DD')}`, [from, to])
  const overviewQ = useQuery({ queryKey: ['analytics','overview',range], queryFn: () => api.get<Overview>(`/analytics/overview?${range}`) })
  const trendQ = useQuery({ queryKey: ['analytics','trend',range], queryFn: () => api.get<Envelope<Trend>>(`/analytics/conversations/trend?${range}`) })
  const channelsQ = useQuery({ queryKey: ['analytics','channels',range], queryFn: () => api.get<Envelope<Channel>>(`/analytics/channels?${range}`) })
  const agentsQ = useQuery({ queryKey: ['analytics','agents',range], queryFn: () => api.get<Envelope<Agent>>(`/analytics/agents?${range}`) })
  const aiQ = useQuery({ queryKey: ['analytics','ai',range], queryFn: () => api.get<Envelope<AIModel>>(`/analytics/ai-usage?${range}`) })
  const customersQ = useQuery({ queryKey: ['analytics','customers',range], queryFn: () => api.get<{summary:{new_customers:number;active_customers:number;repeat_customers:number};top_customers:Customer[]}>(`/analytics/customers?${range}`) })
  const savedQ = useQuery({ queryKey: ['analytics','saved-reports'], queryFn: () => api.get<unknown>('/analytics/saved-reports') })
  const saveMutation = useMutation({
    mutationFn: (v:{name:string;report_type:string;config:object}) => api.post('/analytics/saved-reports',v),
    onSuccess: async () => { message.success('报表视图已保存'); setSavedOpen(false); form.resetFields(); await qc.invalidateQueries({queryKey:['analytics','saved-reports']}) },
    onError: e => message.error(e instanceof Error ? e.message : '保存失败'),
  })
  const deleteMutation = useMutation({ mutationFn: (id:string) => api.delete(`/analytics/saved-reports/${id}`), onSuccess: async()=>{message.success('已删除');await qc.invalidateQueries({queryKey:['analytics','saved-reports']})}, onError:e=>message.error(e instanceof Error?e.message:'删除失败') })
  const overview = overviewQ.data
  const trend = unwrapItems<Trend>(trendQ.data)
  const channels = unwrapItems<Channel>(channelsQ.data)
  const agents = unwrapItems<Agent>(agentsQ.data)
  const aiModels = unwrapItems<AIModel>(aiQ.data)
  const customers = customersQ.data?.top_customers ?? []
  const saved = unwrapItems<SavedReport>(savedQ.data)
  const error = [overviewQ,trendQ,channelsQ,agentsQ,aiQ,customersQ].some(q=>q.isError)
  const refresh = () => { void qc.invalidateQueries({queryKey:['analytics']}) }
  const exportCSV = async (type:string) => { try { await downloadFile(`/analytics/export?type=${type}&${range}`,`omnidesk-${type}-${from.format('YYYYMMDD')}-${to.format('YYYYMMDD')}.csv`) } catch(e) { message.error(e instanceof Error?e.message:'导出失败') } }
  const setPreset = (v:number) => { setDays(v); setFrom(dayjs().subtract(v-1,'day').startOf('day')); setTo(dayjs().startOf('day')) }
  const applyReport = (item:SavedReport) => {
    const nextFrom = item.config?.from && dayjs(item.config.from).isValid() ? dayjs(item.config.from).startOf('day') : from
    const nextTo = item.config?.to && dayjs(item.config.to).isValid() ? dayjs(item.config.to).startOf('day') : to
    setFrom(nextFrom)
    setTo(nextTo)
    setDays(Math.max(1, nextTo.diff(nextFrom, 'day') + 1))
    const tabByReport: Record<string, string> = { conversations: 'trend', channels: 'channels', agents: 'agents', ai_usage: 'ai', customers: 'customers' }
    if (tabByReport[item.report_type]) setActiveTab(tabByReport[item.report_type])
    message.success(`已应用报表视图：${item.name}`)
  }
  const maxTrend = Math.max(1,...trend.map(x=>x.created))
  const tabs = [
    {key:'trend',label:'趋势分析',children:<Card bordered={false} className="surface-card"><div className="analytics-chart-head"><div><Text strong>每日会话新增</Text><div><Text type="secondary">同时展示每日已发送消息量</Text></div></div><Tag color="blue">UTC 日期</Tag></div>{trendQ.isLoading?<Empty description="加载中…" />:trend.length===0?<Empty description="暂无趋势数据" />:<div className="trend-bars">{trend.map(item=><div className="trend-bar-item" key={item.date} title={`${item.date} 新增 ${item.created} · 消息 ${item.messages}`}><div className="trend-bar-value">{item.created || ''}</div><div className="trend-bar" style={{height:`${Math.max(3,item.created/maxTrend*150)}px`}}/><Text type="secondary">{dayjs(item.date).format('MM/DD')}</Text></div>)}</div>}<div className="analytics-legend"><span><i className="legend-dot violet"/> 新增会话</span><span><i className="legend-dot blue"/> 消息量见悬浮详情</span></div></Card>},
    {key:'channels',label:'渠道分析',children:<Card bordered={false} className="surface-card"><Table rowKey="name" loading={channelsQ.isLoading} dataSource={channels} pagination={false} columns={[{title:'渠道',dataIndex:'name'},{title:'类型',dataIndex:'type',render:v=><Tag>{v}</Tag>},{title:'会话数',dataIndex:'conversations',sorter:(a:Channel,b:Channel)=>a.conversations-b.conversations},{title:'已解决',dataIndex:'resolved'},{title:'消息量',dataIndex:'messages'},{title:'客户数',dataIndex:'customers'},{title:'解决率',render:(_:unknown,r:Channel)=><Progress size="small" percent={r.conversations?Math.round(r.resolved/r.conversations*100):0} />}]}/></Card>},
    {key:'agents',label:'坐席绩效',children:<Card bordered={false} className="surface-card"><Table rowKey="agent_id" loading={agentsQ.isLoading} dataSource={agents} pagination={{pageSize:10}} columns={[{title:'坐席',dataIndex:'name',render:(v:string,r:Agent)=><div><Text strong>{v}</Text><div><Text type="secondary">{r.email}</Text></div></div>},{title:'分配会话',dataIndex:'assigned',sorter:(a:Agent,b:Agent)=>a.assigned-b.assigned},{title:'已解决',dataIndex:'resolved'},{title:'当前处理中',dataIndex:'active'},{title:'人工消息',dataIndex:'messages'},{title:'平均首次响应',dataIndex:'avg_first_response_seconds',render:seconds}]}/></Card>},
    {key:'ai',label:'AI 用量',children:<Card bordered={false} className="surface-card"><Table rowKey={r=>`${r.provider}-${r.model}`} loading={aiQ.isLoading} dataSource={aiModels} pagination={false} columns={[{title:'服务商',dataIndex:'provider'},{title:'模型',dataIndex:'model'},{title:'调用次数',dataIndex:'runs'},{title:'成功',dataIndex:'succeeded'},{title:'失败',dataIndex:'failed',render:v=><Text type={v?'danger':'secondary'}>{v}</Text>},{title:'输入 Tokens',dataIndex:'input_tokens',render:number},{title:'输出 Tokens',dataIndex:'output_tokens',render:number},{title:'平均延迟',dataIndex:'avg_latency_ms',render:(v:number)=>`${Math.round(v||0)} ms`}]}/></Card>},
    {key:'customers',label:'客户分析',children:<Card bordered={false} className="surface-card"><Row gutter={16} className="mb-16"><Col xs={24} sm={8}><Statistic title="新增客户" value={customersQ.data?.summary?.new_customers??0}/></Col><Col xs={24} sm={8}><Statistic title="活跃客户" value={customersQ.data?.summary?.active_customers??0}/></Col><Col xs={24} sm={8}><Statistic title="重复联系客户" value={customersQ.data?.summary?.repeat_customers??0}/></Col></Row><Table rowKey="customer_id" loading={customersQ.isLoading} dataSource={customers} pagination={false} columns={[{title:'客户',dataIndex:'name'},{title:'邮箱',dataIndex:'email'},{title:'会话数',dataIndex:'conversations'},{title:'最近联系',dataIndex:'last_contact',render:(v:string)=>v?dayjs(v).format('YYYY-MM-DD HH:mm'):'—'}]}/></Card>},
  ]
  return <div className="page-wrap">
    <div className="page-heading"><div><Text className="eyebrow">BUSINESS INTELLIGENCE</Text><Title level={2}>数据分析中心</Title><Text type="secondary">统一查看会话、渠道、坐席、客户与 AI 使用情况。</Text></div><Space wrap><Button icon={<ReloadOutlined/>} onClick={refresh}>刷新数据</Button><Button icon={<FileAddOutlined/>} onClick={()=>setSavedOpen(true)}>保存报表视图</Button></Space></div>
    <Card bordered={false} className="surface-card analytics-filter"><Space wrap align="center"><Segmented value={days} options={[{label:'近 7 天',value:7},{label:'近 30 天',value:30},{label:'近 90 天',value:90}]} onChange={v=>setPreset(Number(v))}/><DatePicker value={from} onChange={v=>v&&setFrom(v.startOf('day'))} allowClear={false}/><Text type="secondary">至</Text><DatePicker value={to} onChange={v=>v&&setTo(v.startOf('day'))} allowClear={false}/><Button type="primary" icon={<DownloadOutlined/>} onClick={()=>void exportCSV('conversations')}>导出会话 CSV</Button></Space></Card>
    {error&&<Alert type="warning" showIcon message="部分分析数据加载失败" description="请确认当前账号拥有 analytics.read 权限，并检查 API 日志。"/>}
    <Row gutter={[16,16]} className="analytics-kpis">
      <Col xs={24} sm={12} xl={6}><Card bordered={false} className="metric-card"><Statistic title="新增会话" value={overview?.conversations?.created??0} prefix={<MessageOutlined/>}/><Text type="secondary">所选周期创建</Text></Card></Col>
      <Col xs={24} sm={12} xl={6}><Card bordered={false} className="metric-card"><Statistic title="已解决会话" value={overview?.conversations?.resolved??0} prefix={<BarChartOutlined/>}/><Text type="secondary">周期内完成解决</Text></Card></Col>
      <Col xs={24} sm={12} xl={6}><Card bordered={false} className="metric-card"><Statistic title="消息总量" value={overview?.messages?.total??0} prefix={<TeamOutlined/>}/><Text type="secondary">客户、人工与 AI 消息</Text></Card></Col>
      <Col xs={24} sm={12} xl={6}><Card bordered={false} className="metric-card"><Statistic title="AI Tokens" value={overview?.ai?.total_tokens??0} prefix={<RobotOutlined/>}/><Text type="secondary">{number(overview?.ai?.runs)} 次模型调用</Text></Card></Col>
    </Row>
    <Row gutter={[16,16]} className="analytics-secondary">
      <Col xs={24} sm={8}><Card bordered={false} className="surface-card"><Statistic title="当前处理中" value={overview?.conversations?.active_now??0}/></Card></Col>
      <Col xs={24} sm={8}><Card bordered={false} className="surface-card"><Statistic title="平均首次响应" value={seconds(overview?.avg_first_response_seconds)}/></Card></Col>
      <Col xs={24} sm={8}><Card bordered={false} className="surface-card"><Statistic title="AI 平均延迟" value={`${Math.round(overview?.ai?.avg_latency_ms??0)} ms`} /></Card></Col>
    </Row>
    <Card bordered={false} className="surface-card analytics-tabs"><Tabs activeKey={activeTab} onChange={key => setActiveTab(key)} items={tabs}/></Card>
    <Card bordered={false} className="surface-card saved-reports" title="已保存的报表视图" extra={<Text type="secondary">{saved.length} 个视图</Text>}>
      {saved.length===0?<Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="还没有保存的报表视图"/>:<Space wrap>{saved.map(item=><Tag key={item.id} closable style={{cursor:'pointer'}} onClick={()=>applyReport(item)} onClose={e=>{e.preventDefault();deleteMutation.mutate(item.id)}}>{item.name} · {reportNames[item.report_type]||item.report_type}</Tag>)}</Space>}
    </Card>
    <div className="analytics-export"><Text type="secondary">数据导出：</Text>{(['conversations','channels','agents','ai_usage'] as const).map(type=><Button key={type} size="small" icon={<DownloadOutlined/>} onClick={()=>void exportCSV(type)}>{reportNames[type]}</Button>)}</div>
    <Modal title="保存报表视图" open={savedOpen} onCancel={()=>setSavedOpen(false)} onOk={()=>form.submit()} confirmLoading={saveMutation.isPending}>
      <Form form={form} layout="vertical" onFinish={v=>saveMutation.mutate({...v,config:{from:from.format('YYYY-MM-DD'),to:to.format('YYYY-MM-DD')}})}>
        <Form.Item name="name" label="视图名称" rules={[{required:true,max:120}]}><Input placeholder="例如：月度客服绩效"/></Form.Item>
        <Form.Item name="report_type" label="报表类型" rules={[{required:true}]}><Select options={Object.entries(reportNames).map(([value,label])=>({value,label}))}/></Form.Item>
      </Form>
    </Modal>
  </div>
}

import { useState } from 'react'
import { Alert, Button, Card, Checkbox, Descriptions, Drawer, Empty, Form, Input, List, Modal, Select, Skeleton, Space, Table, Tag, Typography, App } from 'antd'
import { EyeOutlined, PlusOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { Customer, PageData, Ticket, TicketComment } from '../types/api'

const { Title, Text } = Typography

export default function TicketsPage() {
const { message } = App.useApp()
  const [open, setOpen] = useState(false)
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState('')
  const [detailID, setDetailID] = useState('')
  const [commentDraft, setCommentDraft] = useState('')
  const [internal, setInternal] = useState(false)
  const [form] = Form.useForm()
  const qc = useQueryClient()
  const query = useQuery({ queryKey: ['tickets', page, status], queryFn: () => api.get<PageData<Ticket>>(`/tickets?page=${page}&page_size=20${status ? `&status=${status}` : ''}`) })
  const customers = useQuery({ queryKey: ['customers', 'ticket-options'], queryFn: () => api.get<PageData<Customer>>('/customers?page=1&page_size=100') })
  const detail = useQuery({ queryKey: ['ticket', detailID], enabled: !!detailID, queryFn: () => api.get<Ticket>(`/tickets/${detailID}`) })
  const comments = useQuery({ queryKey: ['ticket-comments', detailID], enabled: !!detailID, queryFn: () => api.get<TicketComment[]>(`/tickets/${detailID}/comments`) })
  const create = useMutation({ mutationFn: (v: object) => api.post('/tickets', v), onSuccess: () => { message.success('工单创建成功'); setOpen(false); form.resetFields(); void qc.invalidateQueries({ queryKey: ['tickets'] }) }, onError: (e) => message.error(e instanceof Error ? e.message : '创建失败') })
  const update = useMutation({ mutationFn: ({ id, value }: { id: string; value: object }) => api.patch(`/tickets/${id}`, value), onSuccess: () => { message.success('工单已更新'); void qc.invalidateQueries({ queryKey: ['tickets'] }); void qc.invalidateQueries({ queryKey: ['ticket', detailID] }) }, onError: (e) => message.error(e instanceof Error ? e.message : '更新失败') })
  const addComment = useMutation({
    mutationFn: ({ id, body, isInternal }: { id: string; body: string; isInternal: boolean }) => api.post(`/tickets/${id}/comments`, { body, is_internal: isInternal }),
    onSuccess: () => {
      message.success('备注已添加')
      setCommentDraft('')
      void qc.invalidateQueries({ queryKey: ['ticket-comments', detailID] })
      void qc.invalidateQueries({ queryKey: ['tickets'] })
    },
    onError: (e) => message.error(e instanceof Error ? e.message : '备注添加失败'),
  })

  function openDetail(id: string) {
    setDetailID(id)
    setCommentDraft('')
    setInternal(false)
  }

  const detailCustomer = customers.data?.items.find((c) => c.id === detail.data?.customer_id)
  const ticket = detail.data

  const columns = [
    { title: '工单', dataIndex: 'ticket_no', render: (v: number, row: Ticket) => <div><Button type="link" size="small" className="ticket-link" icon={<EyeOutlined />} onClick={() => openDetail(row.id)}>#{v}</Button><div className="table-secondary">{row.subject}</div></div> },
    { title: '优先级', dataIndex: 'priority', render: (v: string) => <Tag color={v === 'urgent' ? 'red' : v === 'high' ? 'orange' : 'default'}>{priorityLabel(v)}</Tag> },
    { title: '状态', dataIndex: 'status', render: (v: string, row: Ticket) => <span title={v === 'closed' ? '已关闭工单不可修改' : undefined}><Select size="small" disabled={v === 'closed'} value={v} style={{ width: 130 }} onChange={(value) => update.mutate({ id: row.id, value: { status: value } })} options={['open', 'pending', 'in_progress', 'resolved', 'closed'].map((s) => ({ value: s, label: ticketStatus(s) }))} /></span> },
    { title: '来源', dataIndex: 'source', render: (v: string) => v || '—' },
    { title: '更新时间', dataIndex: 'updated_at', render: (v: string) => formatDate(v) },
  ]

  return <div className="page-wrap">
    <div className="page-heading"><div><Text className="eyebrow">SERVICE OPERATIONS</Text><Title level={2}>工单中心</Title><Text type="secondary">跟踪问题处理、分派责任人与服务进度。</Text></div><Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>新建工单</Button></div>
    <Card className="surface-card">
      <div className="table-toolbar"><Select allowClear placeholder="全部状态" value={status || undefined} onChange={(v) => { setStatus(v || ''); setPage(1) }} style={{ width: 180 }} options={['open', 'pending', 'in_progress', 'resolved', 'closed'].map((s) => ({ value: s, label: ticketStatus(s) }))} /><Text type="secondary">共 {query.data?.pagination?.total ?? 0} 个工单</Text></div>
      <Table rowKey="id" columns={columns} dataSource={query.data?.items || []} loading={query.isLoading} pagination={{ current: page, pageSize: 20, total: query.data?.pagination?.total || 0, onChange: setPage, showSizeChanger: false }} />
    </Card>

    <Modal title="新建工单" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={create.isPending} okText="创建工单" cancelText="取消"><Form form={form} layout="vertical" onFinish={(v) => create.mutate(v)}>
      <Form.Item name="customer_id" label="关联客户" rules={[{ required: true }]}><Select showSearch optionFilterProp="label" placeholder="选择客户" options={(customers.data?.items || []).map((c) => ({ value: c.id, label: `${c.display_name || '未命名客户'} · ${c.email || c.phone || c.id.slice(0, 8)}` }))} /></Form.Item>
      <Form.Item name="subject" label="工单主题" rules={[{ required: true }]}><Input placeholder="简要描述客户问题" /></Form.Item>
      <Form.Item name="description" label="问题描述"><Input.TextArea rows={3} /></Form.Item>
      <Form.Item name="priority" label="优先级" initialValue="normal"><Select options={[{ value: 'low', label: '低' }, { value: 'normal', label: '普通' }, { value: 'high', label: '高' }, { value: 'urgent', label: '紧急' }]} /></Form.Item>
    </Form></Modal>

    <Drawer className="ticket-detail-drawer" title={ticket ? `工单 #${ticket.ticket_no}` : '工单详情'} width={560} open={!!detailID} onClose={() => setDetailID('')} destroyOnClose>
      {detail.isLoading ? <Skeleton active /> : !ticket ? <Empty description="工单不存在或已删除" /> : <>
        {ticket.status === 'closed' && <Alert className="ticket-locked-alert" type="info" showIcon message="工单已关闭，信息已锁定，不可再修改。" />}
        <div className="ticket-section-title">基本信息</div>
        <Descriptions column={1} bordered size="small" items={[
          { key: 'subject', label: '主题', children: ticket.subject },
          { key: 'status', label: '状态', children: <Tag color={ticket.status === 'closed' ? 'default' : 'blue'}>{ticketStatus(ticket.status)}</Tag> },
          { key: 'priority', label: '优先级', children: <Tag color={ticket.priority === 'urgent' ? 'red' : ticket.priority === 'high' ? 'orange' : 'default'}>{priorityLabel(ticket.priority)}</Tag> },
          { key: 'customer', label: '客户', children: detailCustomer ? <>{detailCustomer.display_name || '未命名客户'}<div className="table-secondary">{detailCustomer.email || detailCustomer.phone || detailCustomer.id}</div></> : ticket.customer_id },
          { key: 'source', label: '来源', children: ticket.source || '—' },
          { key: 'assignee', label: '负责人', children: ticket.assigned_user_id || '未分配' },
          { key: 'conversation', label: '关联会话', children: ticket.conversation_id || '—' },
          { key: 'due', label: '截止时间', children: formatDate(ticket.due_at) },
          { key: 'created', label: '创建时间', children: formatDate(ticket.created_at) },
          { key: 'resolved', label: '解决时间', children: formatDate(ticket.resolved_at) },
          { key: 'closed', label: '关闭时间', children: formatDate(ticket.closed_at) },
          { key: 'updated', label: '更新时间', children: formatDate(ticket.updated_at) },
        ]} />
        <div className="ticket-section-title">问题描述</div>
        <div className="ticket-description">{ticket.description || '暂无描述'}</div>
        <div className="ticket-section-title">处理备注</div>
        {comments.data?.length ? <List className="ticket-comment-list" dataSource={comments.data} renderItem={(item) => <List.Item key={item.id}>
          <List.Item.Meta title={<Space size={6}><Text strong>{item.author_type === 'agent' ? '团队成员' : item.author_type || '系统'}</Text>{item.is_internal ? <Tag color="orange">内部备注</Tag> : <Tag color="blue">客户可见</Tag>}<Text type="secondary" className="ticket-comment-time">{formatDate(item.created_at)}</Text></Space>} description={<div className="ticket-comment-body">{item.body}</div>} />
        </List.Item>} /> : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无备注" />}
        {ticket.status !== 'closed' && <div className="ticket-comment-form">
          <Input.TextArea rows={3} maxLength={20000} value={commentDraft} onChange={(e) => setCommentDraft(e.target.value)} placeholder="记录处理进展；勾选内部备注后仅团队可见" />
          <div className="ticket-comment-actions"><Checkbox checked={internal} onChange={(e) => setInternal(e.target.checked)}>内部备注</Checkbox><Button type="primary" disabled={!commentDraft.trim()} loading={addComment.isPending} onClick={() => addComment.mutate({ id: detailID, body: commentDraft.trim(), isInternal: internal })}>添加备注</Button></div>
        </div>}
      </>}
    </Drawer>
  </div>
}

function ticketStatus(v: string) { return ({ open: '待处理', pending: '等待中', in_progress: '处理中', resolved: '已解决', closed: '已关闭' } as Record<string, string>)[v] || v }
function priorityLabel(v: string) { return ({ low: '低', normal: '普通', high: '高', urgent: '紧急' } as Record<string, string>)[v] || v }
function formatDate(value?: string | null) { return value ? new Date(value).toLocaleString('zh-CN') : '—' }

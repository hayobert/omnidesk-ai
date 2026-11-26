import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Card, Form, Input, Modal, Table, Tag, Typography, App } from 'antd'
import { PlusOutlined, SearchOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { Customer, PageData } from '../types/api'

const { Title, Text } = Typography

export default function CustomersPage() {
const { message } = App.useApp()
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm()
  const qc = useQueryClient()
  const query = useQuery({ queryKey: ['customers', page, search], queryFn: () => api.get<PageData<Customer>>(`/customers?page=${page}&page_size=20${search ? `&keyword=${encodeURIComponent(search)}` : ''}`) })
  const create = useMutation({ mutationFn: (values: object) => api.post<Customer>('/customers', values), onSuccess: () => { message.success('客户创建成功'); setOpen(false); form.resetFields(); void qc.invalidateQueries({ queryKey: ['customers'] }) }, onError: (e) => message.error(e instanceof Error ? e.message : '创建失败') })
  const columns = [
    { title: '客户', dataIndex: 'display_name', render: (v: string | null, row: Customer) => <div className="table-primary"><span className="table-avatar">{(v || row.email || '客').slice(0, 1).toUpperCase()}</span><div><Text strong>{v || '未命名客户'}</Text><Text type="secondary" className="table-secondary">{row.id.slice(0, 8)}</Text></div></div> },
    { title: '邮箱', dataIndex: 'email', render: (v: string) => v || '—' },
    { title: '电话', dataIndex: 'phone', render: (v: string) => v || '—' },
    { title: '创建时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleDateString('zh-CN') },
    { title: '状态', render: () => <Tag color="success">正常</Tag> },
    { title: '操作', render: (_: unknown, row: Customer) => <Button type="link" onClick={() => navigate(`/customers/${row.id}`)}>查看档案</Button> },
  ]
  return <div className="page-wrap"><div className="page-heading"><div><Text className="eyebrow">CUSTOMER RELATIONSHIP</Text><Title level={2}>客户管理</Title><Text type="secondary">统一管理客户档案、联系方式、标签与服务历史。</Text></div><Button type="primary" icon={<PlusOutlined />} onClick={() => setOpen(true)}>新增客户</Button></div>
    <Card className="surface-card"><div className="table-toolbar"><Input allowClear prefix={<SearchOutlined />} placeholder="搜索姓名、邮箱或电话" value={search} onChange={(e) => { setSearch(e.target.value); setPage(1) }} className="table-search" /><Text type="secondary">共 {query.data?.pagination?.total ?? 0} 位客户</Text></div><Table rowKey="id" columns={columns} dataSource={query.data?.items || []} loading={query.isLoading} pagination={{ current: page, pageSize: 20, total: query.data?.pagination?.total || 0, onChange: setPage, showSizeChanger: false }} /></Card>
    <Modal title="新增客户" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={create.isPending} okText="创建客户" cancelText="取消"><Form form={form} layout="vertical" onFinish={(values) => create.mutate(values)}><Form.Item name="display_name" label="客户姓名"><Input placeholder="请输入客户姓名" /></Form.Item><Form.Item name="email" label="邮箱"><Input type="email" placeholder="customer@example.com" /></Form.Item><Form.Item name="phone" label="电话"><Input placeholder="请输入联系电话" /></Form.Item></Form></Modal>
  </div>
}

import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Avatar, Button, Card, ColorPicker, Descriptions, Empty, Form, Input, Modal, Popconfirm, Select, Space, Table, Tabs, Tag, Timeline, Typography, App, Spin } from 'antd'
import { ArrowLeftOutlined, DeleteOutlined, PlusOutlined, StarFilled } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'
import type { Customer, Channel } from '../types/api'

const { Title, Text } = Typography

type Contact = { id: string; contact_type: string; value: string; label?: string | null; is_primary: boolean; is_verified: boolean }
type Identity = { id: string; channel_id: string; channel_name: string; channel_type: string; external_id: string; created_at: string }
type CustomerTag = { id: string; name: string; color?: string | null; description?: string | null }
type Note = { id: string; author_id: string; content: string; created_at: string; updated_at: string }
type TimelineEvent = { id: string; actor_type: string; event_type: string; title: string; payload: unknown; occurred_at: string }
type Attribute = { attribute_key: string; value: unknown; updated_at: string }

export default function CustomerDetailPage() {
const { message } = App.useApp()
  const { customerID = '' } = useParams()
  const navigate = useNavigate()
  const qc = useQueryClient()
  const [editOpen, setEditOpen] = useState(false)
  const [contactOpen, setContactOpen] = useState(false)
  const [noteOpen, setNoteOpen] = useState(false)
  const [identityOpen, setIdentityOpen] = useState(false)
  const [tagOpen, setTagOpen] = useState(false)
  const [tagCreateOpen, setTagCreateOpen] = useState(false)
  const [attributeOpen, setAttributeOpen] = useState(false)
  const [editForm] = Form.useForm()
  const [contactForm] = Form.useForm()
  const [noteForm] = Form.useForm()
  const [identityForm] = Form.useForm()
  const [tagForm] = Form.useForm()
  const [tagCreateForm] = Form.useForm()
  const [attributeForm] = Form.useForm()

  const customerQ = useQuery({ queryKey: ['customer', customerID], queryFn: () => api.get<Customer>(`/customers/${customerID}`), enabled: !!customerID })
  const contactsQ = useQuery({ queryKey: ['customer-contacts', customerID], queryFn: () => api.get<unknown>(`/customers/${customerID}/contacts`), enabled: !!customerID })
  const identitiesQ = useQuery({ queryKey: ['customer-identities', customerID], queryFn: () => api.get<unknown>(`/customers/${customerID}/identities`), enabled: !!customerID })
  const tagsQ = useQuery({ queryKey: ['customer-tags', customerID], queryFn: () => api.get<unknown>(`/customers/${customerID}/tags`), enabled: !!customerID })
  const allTagsQ = useQuery({ queryKey: ['customer-tags-all'], queryFn: () => api.get<unknown>('/customer-tags?page=1&page_size=100') })
  const notesQ = useQuery({ queryKey: ['customer-notes', customerID], queryFn: () => api.get<unknown>(`/customers/${customerID}/notes?page=1&page_size=100`), enabled: !!customerID })
  const timelineQ = useQuery({ queryKey: ['customer-timeline', customerID], queryFn: () => api.get<unknown>(`/customers/${customerID}/timeline`), enabled: !!customerID })
  const attrsQ = useQuery({ queryKey: ['customer-attributes', customerID], queryFn: () => api.get<unknown>(`/customers/${customerID}/attributes`), enabled: !!customerID })
  const channelsQ = useQuery({ queryKey: ['channels'], queryFn: () => api.get<unknown>('/channels') })
  const agentsQ = useQuery({ queryKey: ['support-agents'], queryFn: () => api.get<unknown>('/support/agents') })

  const customer = customerQ.data
  const lifecycleOptions = [{value:'new',label:'新客户'},{value:'active',label:'活跃客户'},{value:'at_risk',label:'流失风险'},{value:'dormant',label:'沉睡客户'},{value:'churned',label:'已流失'}]
  const changeOwner = async (ownerID:string|undefined) => {
    try {
      await api.put(`/customers/${customerID}/owner`,{owner_user_id:ownerID||''})
      message.success('客户负责人已更新')
      await refresh()
    } catch(e) { message.error(e instanceof Error ? e.message : '更新客户负责人失败') }
  }
  const changeLifecycle = async (stage:string) => {
    try {
      await api.put(`/customers/${customerID}/lifecycle`,{stage,reason:'客户档案手动调整'})
      message.success('客户生命周期已更新')
      await refresh()
    } catch(e) { message.error(e instanceof Error ? e.message : '更新客户阶段失败') }
  }
  const contacts = unwrapItems<Contact>(contactsQ.data)
  const identities = unwrapItems<Identity>(identitiesQ.data)
  const tags = unwrapItems<CustomerTag>(tagsQ.data)
  const allTags = unwrapItems<CustomerTag>(allTagsQ.data)
  const notes = unwrapItems<Note>(notesQ.data)
  const timeline = unwrapItems<TimelineEvent>(timelineQ.data)
  const attributes = unwrapItems<Attribute>(attrsQ.data)
  const channels = unwrapItems<Channel>(channelsQ.data)
  const agents = unwrapItems<{id:string;display_name:string;email:string}>(agentsQ.data)
  const refresh = async () => Promise.all([
    qc.invalidateQueries({ queryKey: ['customer', customerID] }),
    qc.invalidateQueries({ queryKey: ['customer-contacts', customerID] }),
    qc.invalidateQueries({ queryKey: ['customer-identities', customerID] }),
    qc.invalidateQueries({ queryKey: ['customer-tags', customerID] }),
    qc.invalidateQueries({ queryKey: ['customer-tags-all'] }),
    qc.invalidateQueries({ queryKey: ['customer-tags'] }),
    qc.invalidateQueries({ queryKey: ['customer-notes', customerID] }),
    qc.invalidateQueries({ queryKey: ['customer-timeline', customerID] }),
    qc.invalidateQueries({ queryKey: ['customer-attributes', customerID] }),
    qc.invalidateQueries({ queryKey: ['customers'] }),
  ])
  const action = useMutation({ mutationFn: (fn: () => Promise<unknown>) => fn(), onSuccess: refresh, onError: (e) => message.error(e instanceof Error ? e.message : '操作失败') })
  const updateCustomer = useMutation({ mutationFn: (v: object) => api.put(`/customers/${customerID}`, v), onSuccess: async () => { message.success('客户资料已更新'); setEditOpen(false); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '更新失败') })
  const createContact = useMutation({ mutationFn: (v: object) => api.post(`/customers/${customerID}/contacts`, v), onSuccess: async () => { message.success('联系方式已添加'); setContactOpen(false); contactForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '添加失败') })
  const createNote = useMutation({ mutationFn: (v: object) => api.post(`/customers/${customerID}/notes`, v), onSuccess: async () => { message.success('备注已保存'); setNoteOpen(false); noteForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '保存失败') })
  const attachIdentity = useMutation({ mutationFn: (v: object) => api.post(`/customers/${customerID}/identities`, v), onSuccess: async () => { message.success('渠道身份已关联'); setIdentityOpen(false); identityForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '关联失败') })
  const attachTag = useMutation({ mutationFn: (tagID: string) => api.post(`/customers/${customerID}/tags`, { tag_ids: [tagID] }), onSuccess: async () => { message.success('标签已添加'); setTagOpen(false); tagForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '标签添加失败') })
  const createTag = useMutation({
    mutationFn: (v: { name: string; color?: string; description?: string }) => api.post<CustomerTag>('/customer-tags', v),
    onSuccess: async (tag) => {
      message.success('标签已创建');
      setTagCreateOpen(false);
      tagCreateForm.resetFields();
      await qc.invalidateQueries({ queryKey: ['customer-tags-all'] });
      await qc.invalidateQueries({ queryKey: ['customer-tags'] });
      tagForm.setFieldsValue({ tag_id: tag.id });
      setTagOpen(true);
    },
    onError: (e) => message.error(e instanceof Error ? e.message : '创建标签失败'),
  })
  const saveAttribute = useMutation({ mutationFn: ({ key, value }: { key: string; value: unknown }) => api.put(`/customers/${customerID}/attributes/${encodeURIComponent(key)}`, { value }), onSuccess: async () => { message.success('自定义属性已保存'); setAttributeOpen(false); attributeForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '保存失败') })

  if (customerQ.isLoading) return <div className="page-wrap"><Spin /></div>
  if (!customer) return <div className="page-wrap"><Empty description="客户不存在或无权访问" /><Button onClick={() => navigate('/customers')}>返回客户列表</Button></div>

  const contactColumns = [
    { title: '类型', dataIndex: 'contact_type', render: (v: string) => ({ email: '邮箱', phone: '电话', other: '其他' }[v] || v) },
    { title: '联系方式', dataIndex: 'value' },
    { title: '备注', dataIndex: 'label', render: (v: string) => v || '—' },
    { title: '状态', render: (_: unknown, r: Contact) => <Space>{r.is_primary && <Tag color="blue">主要</Tag>}{r.is_verified ? <Tag color="success">已验证</Tag> : <Tag>未验证</Tag>}</Space> },
    { title: '操作', render: (_: unknown, r: Contact) => <Space><Button type="link" size="small" icon={<StarFilled />} disabled={r.is_primary} onClick={() => action.mutate(() => api.put(`/customers/${customerID}/contacts/${r.id}/primary`))}>设为主要</Button><Popconfirm title="确定删除此联系方式？" onConfirm={() => action.mutate(() => api.delete(`/customers/${customerID}/contacts/${r.id}`))}><Button type="link" danger size="small" icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ]
  const identityColumns = [
    { title: '渠道', render: (_: unknown, r: Identity) => <Space><Tag color="blue">{r.channel_type}</Tag>{r.channel_name}</Space> },
    { title: '外部身份 ID', dataIndex: 'external_id' },
    { title: '关联时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleString('zh-CN') },
    { title: '操作', render: (_: unknown, r: Identity) => <Popconfirm title="确定解除该渠道身份关联？" onConfirm={() => action.mutate(() => api.delete(`/customers/${customerID}/identities/${r.id}`))}><Button danger type="link" size="small">解除关联</Button></Popconfirm> },
  ]
  const availableTags = allTags.filter((t) => !tags.some((x) => x.id === t.id))

  return <div className="page-wrap">
    <div className="page-heading"><div><Button type="link" icon={<ArrowLeftOutlined />} onClick={() => navigate('/customers')} style={{ paddingInline: 0 }}>返回客户列表</Button><div style={{ display: 'flex', alignItems: 'center', gap: 14, marginTop: 8 }}><Avatar size={52} style={{ background: '#eeefff', color: '#655bd3' }}>{(customer.display_name || customer.email || '客').slice(0, 1).toUpperCase()}</Avatar><div><Title level={2} style={{ margin: 0 }}>{customer.display_name || '未命名客户'}</Title><Text type="secondary">客户 ID：{customer.id}</Text></div></div></div><Space wrap><Select value={customer.lifecycle_stage||'new'} style={{width:130}} options={lifecycleOptions} onChange={(v)=>void changeLifecycle(v)}/><Select allowClear showSearch optionFilterProp="label" value={customer.owner_user_id||undefined} placeholder="客户负责人" style={{width:170}} options={agents.map(a=>({value:a.id,label:a.display_name||a.email}))} onChange={(v)=>void changeOwner(v)}/><Button onClick={() => navigate('/inbox')}>打开会话收件箱</Button><Button type="primary" onClick={() => { editForm.setFieldsValue({ display_name: customer.display_name || '', email: customer.email || '', phone: customer.phone || '' }); setEditOpen(true) }}>编辑资料</Button></Space></div>
    <Card className="surface-card" style={{ marginBottom: 16 }}><Descriptions column={{ xs: 1, sm: 2, md: 3 }}><Descriptions.Item label="邮箱">{customer.email || '—'}</Descriptions.Item><Descriptions.Item label="电话">{customer.phone || '—'}</Descriptions.Item><Descriptions.Item label="创建时间">{new Date(customer.created_at).toLocaleString('zh-CN')}</Descriptions.Item><Descriptions.Item label="更新时间">{new Date(customer.updated_at).toLocaleString('zh-CN')}</Descriptions.Item><Descriptions.Item label="客户编号"><Text copyable>{customer.id}</Text></Descriptions.Item></Descriptions></Card>
    <Card className="surface-card"><Tabs items={[
      { key: 'timeline', label: '客户动态', children: timeline.length ? <Timeline items={timeline.map((e) => ({ children: <div><Text strong>{e.title}</Text><div><Text type="secondary">{e.event_type} · {e.actor_type} · {new Date(e.occurred_at).toLocaleString('zh-CN')}</Text></div></div> }))} /> : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无客户动态" /> },
      { key: 'contacts', label: `联系方式 (${contacts.length})`, children: <><div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12 }}><Button type="primary" icon={<PlusOutlined />} onClick={() => setContactOpen(true)}>添加联系方式</Button></div><Table rowKey="id" size="small" dataSource={contacts} columns={contactColumns} pagination={false} loading={contactsQ.isLoading} /></> },
      { key: 'identities', label: `渠道身份 (${identities.length})`, children: <><div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12 }}><Button type="primary" icon={<PlusOutlined />} onClick={() => setIdentityOpen(true)}>关联渠道身份</Button></div><Table rowKey="id" size="small" dataSource={identities} columns={identityColumns} pagination={false} loading={identitiesQ.isLoading} /></> },
      { key: 'tags', label: `客户标签 (${tags.length})`, children: <><div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12, gap: 12 }}><Space wrap>{tags.map((t) => <Tag key={t.id} color={t.color || 'purple'}>{t.name}<Button type="text" size="small" danger onClick={() => action.mutate(() => api.delete(`/customers/${customerID}/tags/${t.id}`))}>×</Button></Tag>)}</Space><Space><Button icon={<PlusOutlined />} onClick={() => { tagCreateForm.resetFields(); setTagCreateOpen(true) }}>新建标签</Button><Button type="primary" icon={<PlusOutlined />} onClick={() => setTagOpen(true)}>添加标签</Button></Space></div>{!tags.length && <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="尚未添加标签" />}</> },
      { key: 'notes', label: `内部备注 (${notes.length})`, children: <><div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12 }}><Button type="primary" icon={<PlusOutlined />} onClick={() => setNoteOpen(true)}>添加备注</Button></div>{notes.length ? <Timeline items={notes.map((n) => ({ children: <div><Text>{n.content}</Text><div><Text type="secondary">{new Date(n.created_at).toLocaleString('zh-CN')} · 作者 {n.author_id.slice(0, 8)}</Text></div></div> }))} /> : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无内部备注" />}</> },
      { key: 'attributes', label: `自定义属性 (${attributes.length})`, children: <><div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12 }}><Button type="primary" icon={<PlusOutlined />} onClick={() => setAttributeOpen(true)}>添加属性</Button></div><Table rowKey="attribute_key" size="small" dataSource={attributes} pagination={false} columns={[{ title: '属性名称', dataIndex: 'attribute_key' }, { title: '属性值', dataIndex: 'value', render: (v: unknown) => <Text code>{JSON.stringify(v)}</Text> }, { title: '更新时间', dataIndex: 'updated_at', render: (v: string) => new Date(v).toLocaleString('zh-CN') }, { title: '操作', render: (_: unknown, r: Attribute) => <Popconfirm title="删除该属性？" onConfirm={() => action.mutate(() => api.delete(`/customers/${customerID}/attributes/${encodeURIComponent(r.attribute_key)}`))}><Button type="link" danger>删除</Button></Popconfirm> }]} /></> },
    ]} /></Card>
    <Modal title="编辑客户资料" open={editOpen} onCancel={() => setEditOpen(false)} onOk={() => editForm.submit()} confirmLoading={updateCustomer.isPending} okText="保存资料" cancelText="取消"><Form form={editForm} layout="vertical" onFinish={(v) => updateCustomer.mutate(v)}><Form.Item name="display_name" label="客户姓名"><Input maxLength={128} /></Form.Item><Form.Item name="email" label="邮箱"><Input type="email" /></Form.Item><Form.Item name="phone" label="电话"><Input maxLength={32} /></Form.Item></Form></Modal>
    <Modal title="添加联系方式" open={contactOpen} onCancel={() => setContactOpen(false)} onOk={() => contactForm.submit()} confirmLoading={createContact.isPending} okText="保存" cancelText="取消"><Form form={contactForm} layout="vertical" onFinish={(v) => createContact.mutate(v)}><Form.Item name="contact_type" label="类型" rules={[{ required: true }]}><Select options={[{ value: 'email', label: '邮箱' }, { value: 'phone', label: '电话' }, { value: 'other', label: '其他' }]} /></Form.Item><Form.Item name="value" label="联系方式" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="label" label="备注"><Input /></Form.Item><Form.Item name="is_primary" label="主要联系方式"><Select options={[{ value: true, label: '是' }, { value: false, label: '否' }]} /></Form.Item></Form></Modal>
    <Modal title="添加内部备注" open={noteOpen} onCancel={() => setNoteOpen(false)} onOk={() => noteForm.submit()} confirmLoading={createNote.isPending} okText="保存备注" cancelText="取消"><Form form={noteForm} layout="vertical" onFinish={(v) => createNote.mutate(v)}><Form.Item name="content" rules={[{ required: true, whitespace: true, max: 20000 }]}><Input.TextArea rows={5} placeholder="仅内部客服团队可见" /></Form.Item></Form></Modal>
    <Modal title="关联渠道身份" open={identityOpen} onCancel={() => setIdentityOpen(false)} onOk={() => identityForm.submit()} confirmLoading={attachIdentity.isPending} okText="关联" cancelText="取消"><Form form={identityForm} layout="vertical" onFinish={(v) => attachIdentity.mutate(v)}><Form.Item name="channel_id" label="渠道" rules={[{ required: true }]}><Select options={channels.map((c) => ({ value: c.id, label: `${c.name}（${c.type}）` }))} /></Form.Item><Form.Item name="external_id" label="渠道用户 ID" rules={[{ required: true }]}><Input /></Form.Item></Form></Modal>
    <Modal title="添加客户标签" open={tagOpen} onCancel={() => setTagOpen(false)} onOk={() => tagForm.submit()} confirmLoading={attachTag.isPending} okText="添加" cancelText="取消"><Form form={tagForm} layout="vertical" onFinish={(v) => attachTag.mutate(v.tag_id)}><Form.Item name="tag_id" label="选择标签" rules={[{ required: true, message: '请选择标签' }]}><Select showSearch optionFilterProp="label" placeholder={availableTags.length ? '选择已有标签' : '暂无可用标签，请先新建'} options={availableTags.map((t) => ({ value: t.id, label: t.name }))} /></Form.Item>{!availableTags.length && <div style={{ marginTop: -8, marginBottom: 12 }}><Text type="secondary">当前没有可添加的标签。</Text><Button type="link" onClick={() => { setTagOpen(false); tagCreateForm.resetFields(); setTagCreateOpen(true) }}>新建一个标签</Button></div>}</Form></Modal>
    <Modal title="新建客户标签" open={tagCreateOpen} onCancel={() => setTagCreateOpen(false)} onOk={() => tagCreateForm.submit()} confirmLoading={createTag.isPending} okText="创建" cancelText="取消"><Form form={tagCreateForm} layout="vertical" onFinish={(v) => createTag.mutate(v)}><Form.Item name="name" label="标签名称" rules={[{ required: true, whitespace: true, max: 64 }]}><Input placeholder="例如：VIP客户" maxLength={64} /></Form.Item><Form.Item name="color" label="颜色" normalize={(value: unknown) => typeof value === 'string' ? value : String((value as { toHexString?: () => string }).toHexString?.() ?? '')}><ColorPicker showText /></Form.Item><Form.Item name="description" label="说明"><Input.TextArea rows={2} maxLength={255} /></Form.Item></Form></Modal>
    <Modal title="添加自定义属性" open={attributeOpen} onCancel={() => setAttributeOpen(false)} onOk={() => attributeForm.submit()} confirmLoading={saveAttribute.isPending} okText="保存属性" cancelText="取消"><Form form={attributeForm} layout="vertical" onFinish={(v) => { try { saveAttribute.mutate({ key: v.key, value: JSON.parse(v.value_json) }) } catch { message.error('属性值必须是合法 JSON，例如字符串请加双引号') } }}><Form.Item name="key" label="属性键" rules={[{ required: true, max: 100 }]}><Input /></Form.Item><Form.Item name="value_json" label="属性值（JSON）" rules={[{ required: true }]}><Input.TextArea rows={3} placeholder={'例如："VIP"、123、true 或 {"tier":"gold"}'} /></Form.Item></Form></Modal>
  </div>
}

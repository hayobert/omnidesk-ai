import { useMemo, useState } from 'react'
import { Avatar, Button, Card, Checkbox, Descriptions, Form, Input, Modal, Popconfirm, QRCode, Select, Space, Table, Tabs, Tag, Tooltip, Typography, App } from 'antd'
import { PlusOutlined, ReloadOutlined, SafetyCertificateOutlined, TeamOutlined, UserOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'
import { useAuthStore } from '../store/auth'
import type { InviteLinkResult } from '../types/api'

const { Title, Text } = Typography

type InviteMode = 'link' | 'email'
type Role = { id: string; code: string; name: string; description?: string | null; is_system: boolean; created_at?: string }
type Permission = { id: string; code: string; description: string }
type Member = { id: string; email: string; display_name: string; avatar?: string; status: string; last_login_at?: string | null; created_at: string; roles: Role[] }
type Invitation = { id: string; email: string; user_id: string; expires_at: string; created_at: string }
type PageResult<T> = { items: T[]; pagination?: { total: number; page: number; pageSize: number } }
type InviteResult = { invitation_id: string; member_id: string; email: string; expires_at: string; invite_token: string; invite_url: string }

const ROLE_NAMES: Record<string, string> = {
  owner: '所有者', admin: '管理员', supervisor: '客服主管', agent: '客服坐席', viewer: '只读成员',
}
const ROLE_DESCRIPTIONS: Record<string, string> = {
  owner: '拥有当前工作空间的全部权限，可管理成员、账单与平台设置。',
  admin: '负责日常运营，可管理团队、会话、知识库与工作流。',
  supervisor: '负责客服团队管理，可查看会话、质检、坐席状态与绩效。',
  agent: '负责处理分配给自己的客户会话、工单与客户资料。',
  viewer: '仅查看有权限的运营数据和报表，不能修改配置。',
}
const PERMISSION_NAMES: Record<string, string> = {
  'ai.config.manage': 'AI 配置管理',
  'analytics.read': '数据分析查看',
  'analytics.reports.manage': '报表视图管理',
  'api_keys.manage': 'API 密钥管理',
  'audit.read': '审计日志查看',
  'billing.manage': '套餐账单管理',
  'billing.read': '套餐用量查看',
  'channels.manage': '渠道管理',
  'channels.read': '渠道查看',
  'conversations.assign': '会话分配',
  'conversations.manage': '会话管理',
  'conversations.read': '会话查看',
  'conversations.reply': '会话回复',
  'crm.analytics.read': '客户运营指标查看',
  'crm.followups.manage': '客户跟进管理',
  'crm.lifecycle.manage': '客户阶段管理',
  'crm.segments.manage': '客户分群管理',
  'customers.manage': '客户管理',
  'customers.read': '客户查看',
  'integrations.manage': '集成管理',
  'knowledge.manage': '知识库管理',
  'knowledge.read': '知识库查看',
  'knowledge.search': '知识库搜索',
  'marketing.consent.manage': '营销授权管理',
  'marketing.manage': '营销活动管理',
  'marketing.providers.manage': '营销渠道管理',
  'marketing.read': '营销活动查看',
  'marketing.send': '营销发送',
  'marketing.templates.manage': '营销模板管理',
  'quality.manage': '质检管理',
  'quality.read': '质检查看',
  'roles.manage': '角色权限管理',
  'support.analytics.read': '客服运营分析查看',
  'support.notes.read': '内部备注查看',
  'support.notes.write': '内部备注编辑',
  'support.presence.manage': '坐席状态管理',
  'support.quick_replies.manage': '快捷回复管理',
  'support.sla.manage': 'SLA 策略管理',
  'support.teams.manage': '客服团队管理',
  'tenant.read': '租户信息查看',
  'tenant.update': '租户信息修改',
  'tickets.manage': '工单管理',
  'tickets.read': '工单查看',
  'users.manage': '成员管理',
  'users.read': '成员查看',
  'workflows.manage': '工作流管理',
  'workflows.read': '工作流查看',
  'workflows.runs.read': '运行历史查看',
}
const PERMISSION_DESCRIPTIONS: Record<string, string> = {
  'ai.config.manage': '创建、修改并测试 AI 模型与提示词配置。',
  'analytics.read': '查看会话、坐席与运营分析报表。',
  'analytics.reports.manage': '创建和删除保存的分析报表视图。',
  'api_keys.manage': '创建和吊销租户 API 密钥。',
  'audit.read': '查看成员操作与系统审计日志。',
  'billing.manage': '管理订阅方案和发票。',
  'billing.read': '查看账单、套餐与用量信息。',
  'channels.manage': '创建并管理接入渠道。',
  'channels.read': '查看和检查已接入的渠道。',
  'conversations.assign': '将会话分配或转派给坐席。',
  'conversations.manage': '创建、更新、解决和关闭会话。',
  'conversations.read': '查看会话列表与详情。',
  'conversations.reply': '以客服身份回复客户消息。',
  'crm.analytics.read': '查看客户运营与生命周期指标。',
  'crm.followups.manage': '创建和管理客户跟进任务。',
  'crm.lifecycle.manage': '修改客户生命周期阶段。',
  'crm.segments.manage': '创建和管理客户分群。',
  'customers.manage': '创建、编辑和维护客户资料。',
  'customers.read': '查看客户档案与相关信息。',
  'integrations.manage': '管理外部渠道和第三方集成。',
  'knowledge.manage': '创建和维护知识库与文档。',
  'knowledge.read': '查看知识库和文档内容。',
  'knowledge.search': '搜索知识库内容用于智能问答。',
  'marketing.consent.manage': '管理客户的营销同意与退订状态。',
  'marketing.manage': '创建和管理营销活动。',
  'marketing.providers.manage': '管理邮件、短信等营销通道配置。',
  'marketing.read': '查看营销活动与互动数据。',
  'marketing.send': '发送和定时执行营销活动。',
  'marketing.templates.manage': '创建和管理营销消息模板。',
  'quality.manage': '创建评分卡并管理质检记录。',
  'quality.read': '查看客服质检记录与报告。',
  'roles.manage': '创建角色并配置角色权限。',
  'support.analytics.read': '查看客服工作台的运营指标。',
  'support.notes.read': '查看会话内部备注。',
  'support.notes.write': '新增会话内部备注，客户不可见。',
  'support.presence.manage': '修改自己的接待状态与并发容量。',
  'support.quick_replies.manage': '创建和维护团队共享快捷回复。',
  'support.sla.manage': '创建和修改服务时效策略。',
  'support.teams.manage': '管理客服团队及团队成员。',
  'tenant.read': '查看当前工作空间基本信息。',
  'tenant.update': '修改当前工作空间的名称与设置。',
  'tickets.manage': '创建、更新和处理工单。',
  'tickets.read': '查看工单列表与详情。',
  'users.manage': '邀请、停用和管理工作空间成员。',
  'users.read': '查看成员列表与资料。',
  'workflows.manage': '创建、更新、启用和归档自动化工作流。',
  'workflows.read': '查看工作流定义。',
  'workflows.runs.read': '查看工作流执行记录与历史。',
}

function roleName(role: Role) { return ROLE_NAMES[role.code] || role.name || role.code }
function roleDescription(role: Role) { return ROLE_DESCRIPTIONS[role.code] || role.description || '—' }
function permissionName(permission: Permission) { return PERMISSION_NAMES[permission.code] || permission.code }
function permissionDescription(permission: Permission) { return PERMISSION_DESCRIPTIONS[permission.code] || permission.description || '' }

function buildInviteLink(url: string, token: string) {
  return url || `${window.location.origin}/accept-invitation?token=${encodeURIComponent(token)}`
}

function roleLabels(ids: string[] | undefined, roles: Role[]): string[] {
  return (ids || []).map((id) => {
    const role = roles.find((r) => r.id === id)
    return role ? roleName(role) : id
  })
}

function InviteResultPanel({ inviteLink, email, expiresAt, inviteToken, roleNames, singleUse }: {
  inviteLink: string
  email?: string
  expiresAt: string
  inviteToken: string
  roleNames: string[]
  singleUse?: boolean
}) {
  const { message } = App.useApp()
  return <div style={{ display: 'flex', gap: 20, alignItems: 'flex-start' }}>
    <div style={{ flex: 'none', textAlign: 'center', padding: 12, border: '1px solid #edf0f5', borderRadius: 12, background: '#fafbfe' }}>
      <QRCode value={inviteLink} size={144} type="svg" errorLevel="M" bordered />
      <div style={{ marginTop: 8, fontSize: 12, color: '#667085' }}>扫码加入</div>
    </div>
    <div style={{ flex: 1, minWidth: 0 }}>
      <Descriptions column={1} size="small">
        {email !== undefined && <Descriptions.Item label="邮箱">{email}</Descriptions.Item>}
        {roleNames.length > 0 && <Descriptions.Item label="初始角色"><Space wrap>{roleNames.map((name) => <Tag key={name} color="blue">{name}</Tag>)}</Space></Descriptions.Item>}
        <Descriptions.Item label="有效期至">{new Date(expiresAt).toLocaleString('zh-CN')}</Descriptions.Item>
      </Descriptions>
      <div style={{ marginBottom: 10 }}>
        <Text type="secondary" style={{ fontSize: 12 }}>邀请网页链接</Text>
        <div style={{ display: 'flex', gap: 8, marginTop: 4 }}>
          <Input value={inviteLink} readOnly style={{ flex: 1 }} />
          <Text copyable={{ text: inviteLink, onCopy: () => message.success('邀请链接已复制') }}>复制</Text>
        </div>
      </div>
      <div style={{ marginBottom: 10 }}>
        <Text type="secondary" style={{ fontSize: 12 }}>邀请令牌</Text>
        <div><Text copyable code style={{ wordBreak: 'break-all' }}>{inviteToken}</Text></div>
      </div>
      <Text type="secondary">成员扫码或打开链接后，填写姓名和密码即可完成绑定；{singleUse ? '链接有效期 72 小时且只能使用一次。' : '链接有效期 72 小时，有效期内可重复使用。'}</Text>
    </div>
  </div>
}

export default function TeamPage() {
const { message } = App.useApp()
  const qc = useQueryClient()
  const currentUserId = useAuthStore((s) => s.user?.id)
  const isOwner = (m: Member) => (m.roles || []).some((r) => r.code === 'owner')
  const isProtected = (m: Member) => isOwner(m) || m.id === currentUserId
  const [inviteOpen, setInviteOpen] = useState(false)
  const [inviteMode, setInviteMode] = useState<InviteMode>('link')
  const [roleOpen, setRoleOpen] = useState(false)
  const [assignTarget, setAssignTarget] = useState<Member | null>(null)
  const [permissionTarget, setPermissionTarget] = useState<Role | null>(null)
  const [inviteResult, setInviteResult] = useState<InviteResult | null>(null)
  const [inviteLinkResult, setInviteLinkResult] = useState<InviteLinkResult | null>(null)
  const [linkForm] = Form.useForm()
  const [inviteForm] = Form.useForm()
  const [roleForm] = Form.useForm()
  const [assignForm] = Form.useForm()
  const [permissionForm] = Form.useForm()

  const membersQ = useQuery({ queryKey: ['team-members'], queryFn: () => api.get<PageResult<Member>>('/members?page=1&page_size=100') })
  const invitationsQ = useQuery({ queryKey: ['team-invitations'], queryFn: () => api.get<unknown>('/members/invitations') })
  const rolesQ = useQuery({ queryKey: ['rbac-roles'], queryFn: () => api.get<unknown>('/rbac/roles') })
  const permissionsQ = useQuery({ queryKey: ['rbac-permissions'], queryFn: () => api.get<unknown>('/rbac/permissions') })
  const members = membersQ.data?.items || []
  const invitations = unwrapItems<Invitation>(invitationsQ.data)
  const roles = unwrapItems<Role>(rolesQ.data)
  const permissions = unwrapItems<Permission>(permissionsQ.data)
  const roleOptions = useMemo(() => roles.filter((r) => r.code !== 'owner').map((r) => ({ value: r.id, label: `${roleName(r)}（${r.code}）` })), [roles])

  const refresh = async () => Promise.all([
    qc.invalidateQueries({ queryKey: ['team-members'] }),
    qc.invalidateQueries({ queryKey: ['team-invitations'] }),
    qc.invalidateQueries({ queryKey: ['rbac-roles'] }),
  ])
  const createInviteLink = useMutation({ mutationFn: (v: { role_ids: string[] }) => api.createInviteLink(v.role_ids), onSuccess: async (data) => { setInviteLinkResult(data); linkForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '生成邀请链接失败') })
  const invite = useMutation({ mutationFn: (v: object) => api.post<InviteResult>('/members/invitations', v), onSuccess: async (data) => { setInviteResult(data); inviteForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '邀请失败') })
  const updateStatus = useMutation({ mutationFn: ({ id, status }: { id: string; status: string }) => api.patch(`/members/${id}/status`, { status }), onSuccess: async () => { message.success('成员状态已更新'); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '更新失败') })
  const remove = useMutation({ mutationFn: (id: string) => api.delete(`/members/${id}`), onSuccess: async () => { message.success('成员已移除'); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '操作失败') })
  const revoke = useMutation({ mutationFn: (id: string) => api.post(`/members/invitations/${id}/revoke`), onSuccess: async () => { message.success('邀请已撤销'); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '撤销失败') })
  const assign = useMutation({ mutationFn: ({ id, role_ids }: { id: string; role_ids: string[] }) => api.put(`/rbac/members/${id}/roles`, { role_ids }), onSuccess: async () => { message.success('成员角色已更新'); setAssignTarget(null); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '角色更新失败') })
  const createRole = useMutation({ mutationFn: (v: object) => api.post('/rbac/roles', v), onSuccess: async () => { message.success('自定义角色已创建'); setRoleOpen(false); roleForm.resetFields(); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '创建角色失败') })
  const deleteRole = useMutation({ mutationFn: (id: string) => api.delete(`/rbac/roles/${id}`), onSuccess: async () => { message.success('角色已删除'); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '删除失败') })
  const savePermissions = useMutation({ mutationFn: ({ id, codes }: { id: string; codes: string[] }) => api.put(`/rbac/roles/${id}/permissions`, { permission_codes: codes }), onSuccess: async () => { message.success('角色权限已保存'); setPermissionTarget(null); await refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '权限保存失败') })

  const memberColumns = [
    { title: '成员', render: (_: unknown, r: Member) => <div className="table-primary"><Avatar size={32} src={r.avatar || undefined} icon={<UserOutlined />} style={{ background: '#635bdb' }}>{(r.display_name || r.email || 'U').slice(0, 1).toUpperCase()}</Avatar><div style={{ marginLeft: 10 }}><Text strong>{r.display_name}</Text><Text type="secondary" className="table-secondary">{r.email}</Text></div></div> },
    { title: '角色', dataIndex: 'roles', render: (v: Role[]) => <Space wrap>{(v || []).map((r) => <Tag key={r.id} color={r.code === 'owner' ? 'gold' : 'blue'} title={r.code}>{roleName(r)}</Tag>)}</Space> },
    { title: '状态', dataIndex: 'status', render: (v: string) => <Tag color={v === 'active' ? 'success' : v === 'invited' ? 'processing' : 'default'}>{statusLabel(v)}</Tag> },
    { title: '最近登录', dataIndex: 'last_login_at', render: (v: string | null) => v ? new Date(v).toLocaleString('zh-CN') : '从未登录' },
    { title: '加入时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleDateString('zh-CN') },
    { title: '操作', render: (_: unknown, r: Member) => <Space wrap>
      {!isOwner(r) && <Button size="small" onClick={() => { setAssignTarget(r); assignForm.setFieldsValue({ role_ids: (r.roles || []).map((x) => x.id) }) }}>分配角色</Button>}
      {isOwner(r) ? <Tooltip title="所有者不能停用或移除，请先转移所有权"><Tag color="gold">受保护</Tag></Tooltip> : <>
        {r.status === 'active' ? <Popconfirm title="停用该成员？其现有登录会话将被撤销。" onConfirm={() => updateStatus.mutate({ id: r.id, status: 'disabled' })}><Button size="small" danger>停用</Button></Popconfirm> : r.status === 'disabled' ? <Button size="small" onClick={() => updateStatus.mutate({ id: r.id, status: 'active' })}>启用</Button> : null}
        {r.status !== 'invited' && !isProtected(r) && <Popconfirm title="确定移除此成员？移除后该成员将不再出现在团队成员列表中，其个人空间保留可切换。" onConfirm={() => remove.mutate(r.id)}><Button size="small" type="link" danger>移除</Button></Popconfirm>}
      </>}
    </Space> },
  ]
  const roleColumns = [
    { title: '角色', render: (_: unknown, r: Role) => <div><Text strong>{roleName(r)}</Text><div><Text type="secondary" className="table-secondary">{r.code}</Text></div></div> },
    { title: '类型', render: (_: unknown, r: Role) => <Tag color={r.is_system ? 'blue' : 'purple'}>{r.is_system ? '系统内置' : '自定义'}</Tag> },
    { title: '说明', render: (_: unknown, r: Role) => roleDescription(r) },
    { title: '操作', render: (_: unknown, r: Role) => <Space><Button size="small" onClick={async () => { try { const data = await api.get<{ role: Role; permission_codes: string[] }>(`/rbac/roles/${r.id}/permissions`); setPermissionTarget(r); permissionForm.setFieldsValue({ permission_codes: data.permission_codes || [] }) } catch (e) { message.error(e instanceof Error ? e.message : '权限加载失败') } }}>配置权限</Button>{!r.is_system && <Popconfirm title="删除自定义角色？仅未分配成员的角色可以删除。" onConfirm={() => deleteRole.mutate(r.id)}><Button size="small" danger>删除</Button></Popconfirm>}</Space> },
  ]

  return <div className="page-wrap">
    <div className="page-heading"><div><Text className="eyebrow">WORKSPACE ADMINISTRATION</Text><Title level={2}>团队与权限</Title><Text type="secondary">管理企业成员、邀请、角色与权限。权限变更由后端 RBAC 校验。</Text></div><Space><Button icon={<ReloadOutlined />} onClick={() => void refresh()}>刷新</Button><Button type="primary" icon={<PlusOutlined />} onClick={() => { setInviteResult(null); setInviteLinkResult(null); setInviteMode('link'); setInviteOpen(true) }}>邀请成员</Button></Space></div>
    <div className="stats-grid" style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit,minmax(160px,1fr))', gap: 14, marginBottom: 16 }}><Card className="surface-card"><Text type="secondary">团队成员</Text><Title level={3}>{members.length}</Title></Card><Card className="surface-card"><Text type="secondary">正常成员</Text><Title level={3}>{members.filter((m) => m.status === 'active').length}</Title></Card><Card className="surface-card"><Text type="secondary">待接受邀请</Text><Title level={3}>{invitations.length}</Title></Card><Card className="surface-card"><Text type="secondary">角色数量</Text><Title level={3}>{roles.length}</Title></Card></div>
    <Card className="surface-card"><Tabs items={[
      { key: 'members', label: <Space><TeamOutlined />成员管理</Space>, children: <Table rowKey="id" columns={memberColumns} dataSource={members} loading={membersQ.isLoading} pagination={{ pageSize: 10 }} /> },
      { key: 'invitations', label: `邀请记录 (${invitations.length})`, children: <Table rowKey="id" dataSource={invitations} loading={invitationsQ.isLoading} pagination={false} columns={[{ title: '邮箱', dataIndex: 'email' }, { title: '邀请时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleString('zh-CN') }, { title: '过期时间', dataIndex: 'expires_at', render: (v: string) => new Date(v).toLocaleString('zh-CN') }, { title: '操作', render: (_: unknown, r: Invitation) => <Popconfirm title="撤销该邀请？" onConfirm={() => revoke.mutate(r.id)}><Button danger type="link">撤销邀请</Button></Popconfirm> }]} /> },
      { key: 'roles', label: <Space><SafetyCertificateOutlined />角色与权限</Space>, children: <><div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12 }}><Button type="primary" icon={<PlusOutlined />} onClick={() => setRoleOpen(true)}>创建自定义角色</Button></div><Table rowKey="id" columns={roleColumns} dataSource={roles} loading={rolesQ.isLoading} pagination={false} /></> },
    ]} /></Card>

    <Modal title={(inviteMode === 'link' ? inviteLinkResult : inviteResult) ? '邀请已创建' : '邀请新成员'} open={inviteOpen} onCancel={() => setInviteOpen(false)} onOk={() => { if (inviteMode === 'link') void linkForm.submit(); else void inviteForm.submit() }} confirmLoading={inviteMode === 'link' ? createInviteLink.isPending : invite.isPending} okText="发送邀请" cancelText="取消" width={620} footer={(inviteMode === 'link' ? inviteLinkResult : inviteResult) ? null : undefined}>
      <Tabs activeKey={inviteMode} onChange={(key) => setInviteMode(key as InviteMode)} items={[
        {
          key: 'link',
          label: '工作空间邀请链接',
          children: inviteLinkResult ? <InviteResultPanel inviteLink={buildInviteLink(inviteLinkResult.invite_url, inviteLinkResult.invite_token)} expiresAt={inviteLinkResult.expires_at} inviteToken={inviteLinkResult.invite_token} roleNames={roleLabels(inviteLinkResult.role_ids, roles)} /> : <>
            <Form form={linkForm} layout="vertical" onFinish={(v: { role_ids: string[] }) => createInviteLink.mutate(v)}>
              <Form.Item name="role_ids" label="加入后获得的角色" rules={[{ required: true, type: 'array', min: 1, message: '至少选择一个角色' }]}>
                <Select mode="multiple" options={roleOptions} placeholder="至少选择一个角色" />
              </Form.Item>
            </Form>
            <Text type="secondary">生成链接后可分享给需要加入的同事；对方扫码或打开链接即可加入当前工作空间并自动获得所选角色。链接有效期 72 小时，有效期内可重复使用。</Text>
          </>,
        },
        {
          key: 'email',
          label: '指定邮箱邀请',
          children: inviteResult ? <InviteResultPanel inviteLink={buildInviteLink(inviteResult.invite_url, inviteResult.invite_token)} email={inviteResult.email} expiresAt={inviteResult.expires_at} inviteToken={inviteResult.invite_token} roleNames={[]} singleUse /> : <Form form={inviteForm} layout="vertical" onFinish={(v) => invite.mutate(v)}><Form.Item name="email" label="邮箱" rules={[{ required: true, type: 'email' }]}><Input placeholder="teammate@example.com" /></Form.Item><Form.Item name="display_name" label="姓名" rules={[{ required: true, whitespace: true, max: 128 }]}><Input /></Form.Item><Form.Item name="role_ids" label="初始角色" rules={[{ required: true, type: 'array', min: 1 }]}><Select mode="multiple" options={roleOptions} placeholder="至少选择一个角色" /></Form.Item></Form>,
        },
      ]} />
    </Modal>
    <Modal title="分配成员角色" open={!!assignTarget} onCancel={() => setAssignTarget(null)} onOk={() => assignForm.submit()} confirmLoading={assign.isPending} okText="保存角色" cancelText="取消"><Form form={assignForm} layout="vertical" onFinish={(v) => assignTarget && assign.mutate({ id: assignTarget.id, role_ids: v.role_ids })}><Text type="secondary">{assignTarget?.display_name} · {assignTarget?.email}</Text><Form.Item name="role_ids" label="角色（可多选）" rules={[{ required: true, type: 'array', min: 1 }]} style={{ marginTop: 16 }}><Select mode="multiple" options={roleOptions} /></Form.Item></Form></Modal>
    <Modal title="创建自定义角色" open={roleOpen} onCancel={() => setRoleOpen(false)} onOk={() => roleForm.submit()} confirmLoading={createRole.isPending} okText="创建角色" cancelText="取消"><Form form={roleForm} layout="vertical" onFinish={(v) => createRole.mutate(v)}><Form.Item name="code" label="角色代码" rules={[{ required: true, pattern: /^[a-z][a-z0-9_]{1,63}$/, message: '以小写字母开头，仅允许小写字母、数字和下划线' }]}><Input placeholder="support_lead" /></Form.Item><Form.Item name="name" label="角色名称" rules={[{ required: true, max: 128 }]}><Input /></Form.Item><Form.Item name="description" label="角色说明"><Input.TextArea rows={3} maxLength={2000} /></Form.Item></Form></Modal>
    <Modal title={`配置角色权限：${permissionTarget ? roleName(permissionTarget) : ''}`} open={!!permissionTarget} onCancel={() => setPermissionTarget(null)} onOk={() => permissionForm.submit()} confirmLoading={savePermissions.isPending} okButtonProps={{ disabled: permissionTarget?.is_system }} okText="保存权限" cancelText="取消" width={720}><Form form={permissionForm} onFinish={(v) => permissionTarget && savePermissions.mutate({ id: permissionTarget.id, codes: v.permission_codes || [] })}><Form.Item name="permission_codes"><Checkbox.Group style={{ width: '100%' }} disabled={permissionTarget?.is_system}><div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit,minmax(240px,1fr))', gap: 12 }}>{permissions.map((p) => <Checkbox key={p.code} value={p.code}><span><Text strong>{permissionName(p)}</Text><div><Text type="secondary" className="table-secondary">{p.code}</Text></div><Text type="secondary" style={{ fontSize: 12 }}>{permissionDescription(p)}</Text></span></Checkbox>)}</div></Checkbox.Group></Form.Item><Text type="secondary">系统内置角色的权限不可修改。你只能授予自己拥有的权限。</Text></Form></Modal>
  </div>
}

function statusLabel(status: string) { return ({ active: '正常', invited: '待接受', disabled: '已停用', locked: '已锁定' } as Record<string, string>)[status] || status }

import { useEffect, useMemo, useState } from 'react'
import { Avatar, Badge, Button, Dropdown, Layout, Menu, Space, Tag, Typography, App } from 'antd'
import type { MenuProps } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  AppstoreOutlined, BookOutlined, CheckOutlined, CreditCardOutlined, CustomerServiceOutlined, MailOutlined, GlobalOutlined,
  DashboardOutlined, LogoutOutlined, MessageOutlined, ReconciliationOutlined, SafetyCertificateOutlined,
  RobotOutlined, SettingOutlined, TeamOutlined, UserOutlined, BarChartOutlined, BranchesOutlined,
} from '@ant-design/icons'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import { useAuthStore } from '../store/auth'
import type { Workspace } from '../types/api'

const { Sider, Header, Content } = Layout
const { Text } = Typography

const MENU_GROUP_BY_PATH: Record<string, string> = {
  '/inbox': 'group-service',
  '/support': 'group-service',
  '/quality': 'group-service',
  '/tickets': 'group-service',
  '/customers': 'group-customer',
  '/crm': 'group-customer',
  '/marketing': 'group-customer',
  '/team': 'group-team',
  '/knowledge': 'group-team',
  '/channels': 'group-team',
  '/workflows': 'group-team',
  '/analytics': 'group-insight',
  '/ai': 'group-insight',
  '/billing': 'group-insight',
  '/settings': 'group-insight',
  '/platform': 'group-insight',
}

export default function AppShell() {
const { message } = App.useApp()
  const [collapsed, setCollapsed] = useState(false)
  const location = useLocation()
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const tenant = useAuthStore((s) => s.tenant)
  const accessToken = useAuthStore((s) => s.accessToken)
  const setSession = useAuthStore((s) => s.setSession)
  const clearSession = useAuthStore((s) => s.clearSession)
  const qc = useQueryClient()

  const workspacesQ = useQuery({ queryKey: ['auth', 'workspaces'], queryFn: () => api.getWorkspaces(), enabled: Boolean(accessToken) })
  const currentWorkspace = workspacesQ.data?.find((workspace: Workspace) => workspace.tenant_id === tenant?.id)
  const switchWorkspace = useMutation({
    mutationFn: (tenantID: string) => api.switchTenant(tenantID),
    onSuccess: async (result) => {
      setSession(result)
      message.success('工作空间已切换')
      // 切换租户后所有旧租户缓存都不可用，清空并让新页面重新拉取。
      qc.clear()
      await qc.invalidateQueries()
      navigate('/', { replace: true })
    },
    onError: (e) => message.error(e instanceof Error ? e.message : '工作空间切换失败'),
  })

  const items: MenuProps['items'] = useMemo(() => [
    { key: '/', icon: <DashboardOutlined />, label: '工作概览' },
    {
      key: 'group-service',
      icon: <CustomerServiceOutlined />,
      label: '客服工作台',
      children: [
        { key: '/inbox', icon: <MessageOutlined />, label: <span>会话收件箱 <Badge count={0} size="small" /></span> },
        { key: '/support', icon: <BarChartOutlined />, label: '客服运营' },
        { key: '/quality', icon: <SafetyCertificateOutlined />, label: 'AI 质检中心' },
        { key: '/tickets', icon: <ReconciliationOutlined />, label: '工单中心' },
      ],
    },
    {
      key: 'group-customer',
      icon: <TeamOutlined />,
      label: '客户与增长',
      children: [
        { key: '/customers', icon: <TeamOutlined />, label: '客户管理' },
        { key: '/crm', icon: <TeamOutlined />, label: '客户运营 CRM' },
        { key: '/marketing', icon: <MailOutlined />, label: '营销活动' },
      ],
    },
    {
      key: 'group-team',
      icon: <SafetyCertificateOutlined />,
      label: '团队与协作',
      children: [
        { key: '/team', icon: <TeamOutlined />, label: '团队与权限' },
        { key: '/knowledge', icon: <BookOutlined />, label: '知识库 / RAG' },
        { key: '/channels', icon: <AppstoreOutlined />, label: '渠道管理' },
        { key: '/workflows', icon: <BranchesOutlined />, label: '自动化工作流' },
      ],
    },
    {
      key: 'group-insight',
      icon: <BarChartOutlined />,
      label: '分析与配置',
      children: [
        { key: '/analytics', icon: <BarChartOutlined />, label: '数据分析中心' },
        { key: '/ai', icon: <RobotOutlined />, label: 'AI 模型配置' },
        { key: '/billing', icon: <CreditCardOutlined />, label: '套餐与用量' },
        { key: '/settings', icon: <SettingOutlined />, label: '个人设置' },
        { key: '/platform', icon: <GlobalOutlined />, label: 'SaaS 平台管理' },
      ],
    },
  ], [])

  const selectedKey = location.pathname === '/' ? '/' : `/${location.pathname.split('/')[1]}`
  const selected = [selectedKey]
  const [openKeys, setOpenKeys] = useState<string[]>(() => {
    const group = MENU_GROUP_BY_PATH[selectedKey]
    return group ? [group] : []
  })
  useEffect(() => {
    const group = MENU_GROUP_BY_PATH[selectedKey]
    // Keep the previously opened menu groups when navigating; the state update is
    // intentionally scoped to the route change and preserves existing menu behavior.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (group) setOpenKeys((prev) => (prev.includes(group) ? prev : [...prev, group]))
  }, [selectedKey])
  const workspaceItems: MenuProps['items'] = [
    { key: 'workspace-label', disabled: true, label: <Text type="secondary">切换工作空间</Text> },
    { type: 'divider' },
    ...(workspacesQ.data || []).map((workspace: Workspace) => {
      const isCurrent = workspace.tenant_id === tenant?.id
      return {
        key: workspace.tenant_id,
        icon: isCurrent ? <CheckOutlined style={{ color: '#635bdb' }} /> : <span style={{ display: 'inline-block', width: 14 }} />,
        label: <Space size={6} wrap={false}>
          <span>{workspace.name}</span>
          {workspace.is_personal && <Tag style={{ marginInlineEnd: 0 }}>个人空间</Tag>}
          <Text type="secondary">{workspace.slug}</Text>
        </Space>,
        disabled: isCurrent || switchWorkspace.isPending,
      }
    }),
    ...(workspacesQ.isLoading ? [{ key: 'workspace-loading', disabled: true, label: <Text type="secondary">正在加载工作空间…</Text> }] : []),
    ...(workspacesQ.isError ? [{ key: 'workspace-error', disabled: true, label: <Text type="danger">工作空间加载失败</Text> }] : []),
  ]

  const profileItems: MenuProps['items'] = [
    { key: 'profile', icon: <UserOutlined />, label: user?.display_name || user?.email || '当前用户', disabled: true },
    { type: 'divider' },
    { key: 'settings', icon: <SettingOutlined />, label: '个人设置' },
    { key: 'logout', icon: <LogoutOutlined />, label: '退出登录' },
  ]

  async function logout() {
    const refreshToken = useAuthStore.getState().refreshToken
    try {
      if (refreshToken) await api.logout(refreshToken)
    } catch {
      // 服务端登出失败也应清理本地会话
    } finally {
      clearSession()
      navigate('/login')
    }
  }

  return (
    <Layout className="app-layout">
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed} width={236} theme="light" className="app-sider">
        <div className="brand-lockup">
          <div className="brand-mark"><CustomerServiceOutlined /></div>
          {!collapsed && <div><div className="brand-name">OmniDesk</div><div className="brand-sub">AI CUSTOMER PLATFORM</div></div>}
        </div>
        {!collapsed && <Dropdown trigger={['click']} placement="bottomRight" menu={{
          items: workspaceItems,
          onClick: ({ key }) => {
            if (key !== tenant?.id && workspacesQ.data?.some((workspace) => workspace.tenant_id === key)) {
              switchWorkspace.mutate(key)
            }
          },
        }}>
          <div className="tenant-switch" title="切换工作空间"><div className="tenant-dot" /><div className="tenant-copy"><Text strong>{tenant?.name || '工作空间'}</Text><Text type="secondary">{switchWorkspace.isPending ? '正在切换…' : currentWorkspace?.is_personal ? '个人空间' : 'SaaS 工作空间'}</Text></div><SettingOutlined /></div>
        </Dropdown>}
        <Menu mode="inline" selectedKeys={selected} openKeys={openKeys} onOpenChange={setOpenKeys} items={items} onClick={({ key }) => navigate(key)} className="main-menu" />
        {!collapsed && <div className="sider-footer"><div className="status-dot" />工作空间已连接</div>}
      </Sider>
      <Layout>
        <Header className="app-header">
          <div className="header-left"><span className="breadcrumb-muted">工作空间</span><span className="breadcrumb-sep">/</span><Text strong>{menuTitle(location.pathname)}</Text></div>
          <Space size={16}>
            <Badge status="success" text={<span className="header-status">系统正常</span>} />
            <Dropdown menu={{ items: profileItems, onClick: ({ key }) => { if (key === 'logout') void logout() } }} placement="bottomRight">
              <Button type="text" className="profile-button"><Avatar size={30} src={user?.avatar || undefined} icon={<UserOutlined />}>{(user?.display_name || user?.email || '管').slice(0, 1).toUpperCase()}</Avatar> <span className="profile-name">{user?.display_name || '管理员'}</span></Button>
            </Dropdown>
          </Space>
        </Header>
        <Content className="app-content"><Outlet /></Content>
      </Layout>
    </Layout>
  )
}

function menuTitle(path: string) {
  const map: Record<string, string> = {
    '/': '工作概览', '/inbox': '会话收件箱', '/support': '客服运营工作台', '/quality': 'AI 质检与客服质量评估', '/workflows': '自动化工作流', '/analytics': '数据分析中心', '/customers': '客户管理', '/crm': '客户运营与高级 CRM', '/marketing': '营销活动', '/team': '团队与权限', '/tickets': '工单中心',
    '/knowledge': '知识库 / RAG', '/channels': '渠道管理', '/ai': 'AI 模型配置', '/billing': '套餐与用量', '/settings': '个人设置', '/platform': 'SaaS 平台管理',
  }
  return map[`/${path.split('/')[1]}`] || '工作概览'
}

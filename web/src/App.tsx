import { Suspense, lazy, useEffect } from 'react'
import { ConfigProvider, App as AntApp, Spin } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { BrowserRouter, Navigate, Route, Routes, useNavigate } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import AppShell from './components/AppShell'
import RequireAuth from './components/RequireAuth'
import LoginPage from './pages/LoginPage'
import AcceptInvitationPage from './pages/AcceptInvitationPage'
import DashboardPage from './pages/DashboardPage'
import InboxPage from './pages/InboxPage'
import CustomersPage from './pages/CustomersPage'
import CustomerDetailPage from './pages/CustomerDetailPage'
import TeamPage from './pages/TeamPage'
import KnowledgePage from './pages/KnowledgePage'
import TicketsPage from './pages/TicketsPage'
import ChannelsPage from './pages/ChannelsPage'
import AIPage from './pages/AIPage'
import BillingPage from './pages/BillingPage'
import SettingsPage from './pages/SettingsPage'
import SupportOpsPage from './pages/SupportOpsPage'
import WorkflowsPage from './pages/WorkflowsPage'
import AnalyticsPage from './pages/AnalyticsPage'
import CustomerOpsPage from './pages/CustomerOpsPage'
const MarketingPage = lazy(() => import('./pages/MarketingPage'))
const QualityPage = lazy(() => import('./pages/QualityPage'))
const PlatformPage = lazy(() => import('./pages/PlatformPage'))
import './App.css'
import './ui-polish.css'

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false, staleTime: 15_000 } } })

function UnauthorizedListener() {
  const navigate = useNavigate()
  useEffect(() => {
    const handler = () => navigate('/login', { replace: true })
    window.addEventListener('omnidesk:unauthorized', handler)
    return () => window.removeEventListener('omnidesk:unauthorized', handler)
  }, [navigate])
  return null
}

export default function App() {
  return <ConfigProvider locale={zhCN} theme={{
    token: {
      colorPrimary: '#635bdb', colorPrimaryHover: '#756de6', colorPrimaryActive: '#5047be',
      colorSuccess: '#1aa777', colorWarning: '#e98a1a', colorError: '#e5484d', colorInfo: '#3b82f6',
      borderRadius: 10, borderRadiusLG: 14, borderRadiusSM: 7,
      fontFamily: 'Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
      colorText: '#1c2434', colorBgLayout: '#f5f7fb', controlHeight: 40,
      boxShadowSecondary: '0 8px 28px rgba(37,48,85,.10)',
    },
    components: {
      Menu: { itemHeight: 44, itemBorderRadius: 10, itemSelectedBg: '#efefff', itemSelectedColor: '#5149c7', itemHoverBg: '#f6f5ff' },
      Card: { borderRadiusLG: 14, headerFontSize: 14 },
      Button: { fontWeight: 650, primaryShadow: '0 4px 12px rgba(99,91,219,.24)', defaultShadow: '0 1px 2px rgba(20,35,60,.04)' },
      Table: { headerBg: '#f7f8fc', headerColor: '#5b6678', rowHoverBg: '#f7f6ff', borderColor: '#eef1f6', cellPaddingBlock: 13 },
      Modal: { borderRadiusLG: 16 },
      Input: { activeShadow: '0 0 0 3px rgba(99,91,219,.10)' },
      Select: { optionSelectedBg: '#efefff' },
      Tabs: { itemColor: '#677386', itemSelectedColor: '#5149c7', inkBarColor: '#635bdb' },
      Tag: { borderRadiusSM: 6 },
      Tooltip: { colorBgSpotlight: '#263048' },
    },
  }}>
    <AntApp><QueryClientProvider client={queryClient}><BrowserRouter><UnauthorizedListener /><Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/accept-invitation" element={<AcceptInvitationPage />} />
      <Route path="/platform-admin" element={<Suspense fallback={<Spin size="large" tip="正在加载平台控制台…" />}><PlatformPage /></Suspense>} />
      <Route element={<RequireAuth />}><Route element={<AppShell />}>
        <Route index element={<DashboardPage />} />
        <Route path="inbox" element={<InboxPage />} />
        <Route path="support" element={<SupportOpsPage />} />
        <Route path="workflows" element={<WorkflowsPage />} />
        <Route path="analytics" element={<AnalyticsPage />} />
        <Route path="customers" element={<CustomersPage />} />
        <Route path="crm" element={<CustomerOpsPage />} />
        <Route path="marketing" element={<Suspense fallback={<Spin size="large" tip="正在加载营销工作台…" />}><MarketingPage /></Suspense>} />
        <Route path="quality" element={<Suspense fallback={<Spin size="large" tip="正在加载质检中心…" />}><QualityPage /></Suspense>} />
        <Route path="platform" element={<Suspense fallback={<Spin size="large" tip="正在加载平台控制台…" />}><PlatformPage /></Suspense>} />
        <Route path="customers/:customerID" element={<CustomerDetailPage />} />
        <Route path="team" element={<TeamPage />} />
        <Route path="knowledge" element={<KnowledgePage />} />
        <Route path="tickets" element={<TicketsPage />} />
        <Route path="channels" element={<ChannelsPage />} />
        <Route path="ai" element={<AIPage />} />
        <Route path="billing" element={<BillingPage />} />
        <Route path="settings" element={<SettingsPage />} />
      </Route></Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes></BrowserRouter></QueryClientProvider></AntApp>
  </ConfigProvider>
}

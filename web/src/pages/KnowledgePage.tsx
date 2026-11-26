import { useState } from 'react'
import { Alert, Button, Card, Col, Divider, Empty, Form, Input, Modal, Popconfirm, Progress, Row, Select, Space, Statistic, Table, Tag, Tooltip, Typography, Upload, App } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { BookOutlined, DeleteOutlined, DownloadOutlined, EditOutlined, FileAddOutlined, PlusOutlined, ReloadOutlined, SearchOutlined, SyncOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, downloadFile, uploadFile, unwrapItems } from '../api/client'
import type { KnowledgeBase } from '../types/api'
import { formatBytes } from '../utils/format'

const { Title, Text, Paragraph } = Typography

type DocumentRow = {
  id: string; knowledge_base_id: string; filename: string; mime_type: string; file_size: number
  checksum_sha256?: string | null; status: string; error_message?: string | null; version: number; created_at: string; updated_at: string
}
type VersionRow = { id: string; version: number; filename: string; mime_type: string; file_size: number; checksum_sha256?: string | null; created_at: string }
type SearchRow = { chunk_id: string; content: string; score: number; semantic_score: number; lexical_score: number; source: string; filename?: string; document_id: string; chunk_index: number }
type Stats = { documents: Record<string, number>; jobs: Record<string, number>; chunks: number }
type JobRow = { id: string; document_id: string; filename: string; status: string; attempts: number; last_error?: string | null; created_at: string; completed_at?: string | null }

const statusColor: Record<string, string> = { indexed: 'success', processing: 'processing', uploaded: 'default', queued: 'processing', completed: 'success', failed: 'error', disabled: 'default', active: 'success' }
const statusLabel: Record<string, string> = { indexed: '已索引', processing: '索引中', uploaded: '待索引', queued: '排队中', completed: '已完成', failed: '失败', disabled: '已停用', active: '运行中' }

export default function KnowledgePage() {
const { message } = App.useApp()
  const [selected, setSelected] = useState<KnowledgeBase | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<KnowledgeBase | null>(null)
  const [versionTarget, setVersionTarget] = useState<DocumentRow | null>(null)
  const [searchOpen, setSearchOpen] = useState(false)
  const [searchResults, setSearchResults] = useState<SearchRow[]>([])
  const [searchMode, setSearchMode] = useState('')
  const [filterStatus, setFilterStatus] = useState<string | undefined>()
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [createForm] = Form.useForm()
  const [editForm] = Form.useForm()
  const [searchForm] = Form.useForm()
  const qc = useQueryClient()

  const basesQuery = useQuery({ queryKey: ['knowledge-bases'], queryFn: () => api.get<unknown>('/knowledge-bases') })
  const bases = unwrapItems<KnowledgeBase>(basesQuery.data)
  const activeKB = selected ? bases.find((item) => item.id === selected.id) || selected : null
  const docQuery = useQuery({
    queryKey: ['knowledge-documents', activeKB?.id, page, filterStatus, keyword],
    queryFn: () => api.get<{ items: DocumentRow[]; pagination: { total: number; page: number; page_size: number } }>(`/knowledge-bases/${activeKB!.id}/documents?page=${page}&page_size=10${filterStatus ? `&status=${filterStatus}` : ''}${keyword ? `&q=${encodeURIComponent(keyword)}` : ''}`),
    enabled: !!activeKB,
  })
  const statsQuery = useQuery({ queryKey: ['knowledge-stats', activeKB?.id], queryFn: () => api.get<Stats>(`/knowledge-bases/${activeKB!.id}/index-stats`), enabled: !!activeKB, refetchInterval: 5000 })
  const jobsQuery = useQuery({ queryKey: ['knowledge-jobs', activeKB?.id], queryFn: () => api.get<{ items: JobRow[] }>(`/knowledge-bases/${activeKB!.id}/index-jobs?page=1&page_size=8`), enabled: !!activeKB, refetchInterval: 5000 })
  const versionsQuery = useQuery({ queryKey: ['knowledge-versions', versionTarget?.id], queryFn: () => api.get<{ current_version: number; items: VersionRow[] }>(`/knowledge-bases/${activeKB!.id}/documents/${versionTarget!.id}/versions`), enabled: !!activeKB && !!versionTarget })

  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ['knowledge-bases'] })
    void qc.invalidateQueries({ queryKey: ['knowledge-documents'] })
    void qc.invalidateQueries({ queryKey: ['knowledge-stats'] })
    void qc.invalidateQueries({ queryKey: ['knowledge-jobs'] })
    void qc.invalidateQueries({ queryKey: ['knowledge-versions'] })
  }
  const create = useMutation({ mutationFn: (value: object) => api.post('/knowledge-bases', value), onSuccess: () => { message.success('知识库创建成功'); setCreateOpen(false); createForm.resetFields(); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '创建失败') })
  const update = useMutation({ mutationFn: ({ id, value }: { id: string; value: object }) => api.patch(`/knowledge-bases/${id}`, value), onSuccess: () => { message.success('知识库已更新'); setEditTarget(null); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '更新失败') })
  const setStatus = useMutation({ mutationFn: ({ id, status }: { id: string; status: string }) => api.patch(`/knowledge-bases/${id}/status`, { status }), onSuccess: () => { message.success('知识库状态已更新'); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '状态更新失败') })
  const deleteKB = useMutation({ mutationFn: (id: string) => api.delete(`/knowledge-bases/${id}`), onSuccess: (_, id) => { message.success('知识库已停用并归档'); if (selected?.id === id) setSelected(null); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '删除失败') })
  const upload = useMutation({ mutationFn: (file: File) => uploadFile<{ document_id: string; index_job_id: string }>(`/knowledge-bases/${activeKB!.id}/documents`, file), onSuccess: (value) => { message.success(`文件已上传，索引任务 ${value.index_job_id.slice(0, 8)} 已排队`); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '上传失败') })
  const uploadVersion = useMutation({ mutationFn: ({docID,file}:{docID:string;file:File}) => uploadFile<{version:number;index_job_id:string}>(`/knowledge-bases/${activeKB!.id}/documents/${docID}/versions`,file), onSuccess: (v) => { message.success(`新版本 v${v.version} 已上传并排队索引`); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '版本上传失败') })
  const reindex = useMutation({ mutationFn: (docID: string) => api.post(`/knowledge-bases/${activeKB!.id}/documents/${docID}/reindex`), onSuccess: () => { message.success('已加入重新索引队列'); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '提交失败') })
  const retryFailed = useMutation({ mutationFn: () => api.post<{ queued: number }>(`/knowledge-bases/${activeKB!.id}/retry-failed`), onSuccess: (v) => { message.success(`已重新排队 ${v.queued} 个失败文档`); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '重试失败') })
  const deleteDoc = useMutation({ mutationFn: (docID: string) => api.delete(`/knowledge-bases/${activeKB!.id}/documents/${docID}`), onSuccess: () => { message.success('文档已删除'); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '删除失败') })
  const restoreVersion = useMutation({ mutationFn: (versionID: string) => api.post(`/knowledge-bases/${activeKB!.id}/documents/${versionTarget!.id}/versions/${versionID}/restore`), onSuccess: () => { message.success('历史版本已恢复，正在重新索引'); setVersionTarget(null); refresh() }, onError: (e) => message.error(e instanceof Error ? e.message : '版本恢复失败') })
  const search = useMutation({ mutationFn: (value: object) => api.post<{ items: SearchRow[]; mode: string }>(`/knowledge-bases/${activeKB!.id}/search`, value), onSuccess: (value) => { setSearchResults(value.items || []); setSearchMode(value.mode || 'hybrid') }, onError: (e) => message.error(e instanceof Error ? e.message : '检索失败') })

  const documents = docQuery.data?.items || []
  const total = docQuery.data?.pagination?.total || 0
  const stats = statsQuery.data
  const jobs = jobsQuery.data?.items || []

  const documentColumns: ColumnsType<DocumentRow> = [
    { title: '文档', dataIndex: 'filename', key: 'filename', render: (value: string, row) => <Space direction="vertical" size={0}><Text strong>{value}</Text><Text type="secondary" style={{ fontSize: 12 }}>{formatBytes(row.file_size, 2)} · v{row.version}</Text></Space> },
    { title: '状态', dataIndex: 'status', key: 'status', width: 110, render: (value: string, row) => <Tooltip title={row.error_message || undefined}><Tag color={statusColor[value] || 'default'}>{statusLabel[value] || value}</Tag></Tooltip> },
    { title: '更新时间', dataIndex: 'updated_at', key: 'updated_at', width: 170, render: (value: string) => new Date(value).toLocaleString() },
    { title: '操作', key: 'actions', width: 250, render: (_, row) => <Space wrap size={4}>
      <Tooltip title="下载原件"><Button size="small" type="text" icon={<DownloadOutlined />} onClick={() => void downloadFile(`/knowledge-bases/${activeKB!.id}/documents/${row.id}/download`, row.filename).catch((e) => message.error(e instanceof Error ? e.message : '下载失败'))} /></Tooltip>
      <Tooltip title="版本历史"><Button size="small" type="text" icon={<SyncOutlined />} onClick={() => setVersionTarget(row)} /></Tooltip>
      <Upload accept=".pdf,.docx,.xlsx,.txt,.md,.csv" showUploadList={false} beforeUpload={(file) => { uploadVersion.mutate({docID:row.id,file}); return Upload.LIST_IGNORE }}><Tooltip title="上传新版本"><Button size="small" type="text" icon={<FileAddOutlined />} /></Tooltip></Upload>
      <Tooltip title="重新索引"><Button size="small" type="text" icon={<ReloadOutlined />} loading={reindex.isPending} onClick={() => reindex.mutate(row.id)} /></Tooltip>
      <Popconfirm title="确定删除这份文档？" description="文档向量和待处理任务也会被删除。" onConfirm={() => deleteDoc.mutate(row.id)}><Button size="small" danger type="text" icon={<DeleteOutlined />} /></Popconfirm>
    </Space> },
  ]

  const versionColumns: ColumnsType<VersionRow> = [
    { title: '版本', dataIndex: 'version', render: (value: number) => <Space><Text strong>v{value}</Text>{value === versionsQuery.data?.current_version && <Tag color="green">当前版本</Tag>}</Space> },
    { title: '文件名', dataIndex: 'filename' },
    { title: '大小', dataIndex: 'file_size', render: (value: number) => formatBytes(value, 2) },
    { title: '创建时间', dataIndex: 'created_at', render: (value: string) => new Date(value).toLocaleString() },
    { title: '操作', key: 'actions', render: (_, row) => <Space><Button size="small" icon={<DownloadOutlined />} onClick={() => void downloadFile(`/knowledge-bases/${activeKB!.id}/documents/${versionTarget!.id}/versions/${row.id}/download`, row.filename).catch((e) => message.error(e instanceof Error ? e.message : '下载失败'))}>下载</Button>{row.version !== versionsQuery.data?.current_version && <Popconfirm title={`恢复到 v${row.version}？`} description="系统会创建一个新版本并重新索引，不会删除后续版本。" onConfirm={() => restoreVersion.mutate(row.id)}><Button size="small" type="primary" ghost loading={restoreVersion.isPending}>恢复</Button></Popconfirm>}</Space> },
  ]

  return <div className="page-wrap">
    <div className="page-heading"><div><Text className="eyebrow">KNOWLEDGE INTELLIGENCE</Text><Title level={2}>企业知识库</Title><Text type="secondary">统一管理企业资料、文档版本、异步索引与 RAG 检索质量。</Text></div><Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>新建知识库</Button></div>
    {bases.length === 0 && !basesQuery.isLoading ? <Card className="surface-card"><Empty description="还没有知识库，创建知识库后上传企业资料" /></Card> : <Row gutter={[16,16]}>
      {bases.map((kb) => <Col xs={24} md={12} xl={8} key={kb.id}><Card className="knowledge-card" hoverable onClick={() => setSelected(kb)} style={{ borderColor: activeKB?.id === kb.id ? '#635bdb' : undefined }} actions={[
        <Button type="link" icon={<EditOutlined />} onClick={(event) => { event.stopPropagation(); setEditTarget(kb); editForm.setFieldsValue({ name: kb.name, description: kb.description }) }}>编辑</Button>,
        <Button type="link" onClick={(event) => { event.stopPropagation(); setStatus.mutate({ id: kb.id, status: kb.status === 'active' ? 'disabled' : 'active' }) }}>{kb.status === 'active' ? '停用' : '启用'}</Button>,
        <Popconfirm title="归档这个知识库？" description="知识库将被停用，文档及历史记录保留，不再参与检索。" okText="确认归档" cancelText="取消" onConfirm={() => deleteKB.mutate(kb.id)}>
          <Button type="link" danger onClick={(event) => event.stopPropagation()} loading={deleteKB.isPending}>归档</Button>
        </Popconfirm>,
      ]}>
        <Space align="center"><div className="knowledge-icon"><BookOutlined /></div><Tag color={statusColor[kb.status] || 'default'}>{statusLabel[kb.status] || kb.status}</Tag></Space>
        <Title level={4}>{kb.name}</Title><Paragraph type="secondary" ellipsis={{ rows: 2 }}>{kb.description || '暂无描述'}</Paragraph>
        <Space wrap><Tag>{kb.embedding_model || '尚未建立向量索引'}</Tag></Space><div className="knowledge-id">ID：{kb.id.slice(0,13)}…</div>
      </Card></Col>)}
    </Row>}

    {activeKB && <>
      <Divider />
      <div className="page-heading"><div><Title level={3}>{activeKB.name} · 文档管理</Title><Text type="secondary">上传、筛选、重新索引和管理历史版本。选择其他知识库可切换工作区。</Text></div><Space wrap>
        <Upload multiple accept=".pdf,.docx,.xlsx,.txt,.md,.csv" showUploadList={false} beforeUpload={(file) => { upload.mutate(file); return Upload.LIST_IGNORE }}><Button type="primary" icon={<FileAddOutlined />} loading={upload.isPending}>批量上传文件</Button></Upload>
        <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
      </Space></div>
      {stats && <Row gutter={[12,12]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={6}><Card><Statistic title="文档总数" value={Object.values(stats.documents).reduce((a,b)=>a+b,0)} /></Card></Col>
        <Col xs={12} md={6}><Card><Statistic title="已完成索引" value={stats.documents.indexed || 0} /></Card></Col>
        <Col xs={12} md={6}><Card><Statistic title="待处理 / 处理中" value={(stats.documents.uploaded || 0)+(stats.documents.processing || 0)} /></Card></Col>
        <Col xs={12} md={6}><Card><Statistic title="向量片段" value={stats.chunks} /></Card></Col>
      </Row>}
      {(stats?.documents.failed || 0) > 0 && <Alert type="warning" showIcon message={`${stats?.documents.failed} 份文档索引失败`} action={<Button size="small" onClick={() => retryFailed.mutate()} loading={retryFailed.isPending}>重试全部失败任务</Button>} style={{ marginBottom: 16 }} />}
      <Card className="surface-card" title="文档列表" extra={<Space><Input.Search allowClear placeholder="按文件名搜索" style={{ width: 200 }} onSearch={(value) => { setKeyword(value); setPage(1) }} /><Select allowClear placeholder="全部状态" style={{ width: 130 }} value={filterStatus} onChange={(value) => { setFilterStatus(value); setPage(1) }} options={[{value:'uploaded',label:'待索引'},{value:'processing',label:'索引中'},{value:'indexed',label:'已索引'},{value:'failed',label:'失败'}]} /></Space>}>
        <Table rowKey="id" size="middle" columns={documentColumns} dataSource={documents} loading={docQuery.isLoading} pagination={{ current: page, pageSize: 10, total, onChange: setPage, showSizeChanger: false }} locale={{ emptyText: '暂无文档，请上传 PDF、Word、Excel、TXT、Markdown 或 CSV 文件' }} />
      </Card>
      <Card className="surface-card" title="最近索引任务" style={{ marginTop: 16 }} extra={<Button type="link" onClick={() => void jobsQuery.refetch()}>刷新任务</Button>}>
        <Table rowKey="id" size="small" pagination={false} dataSource={jobs} loading={jobsQuery.isLoading} columns={[
          { title: '文档', dataIndex: 'filename' }, { title: '状态', dataIndex: 'status', render: (v: string) => <Tag color={statusColor[v] || 'default'}>{statusLabel[v] || v}</Tag> },
          { title: '尝试次数', dataIndex: 'attempts', width: 100 }, { title: '创建时间', dataIndex: 'created_at', render: (v: string) => new Date(v).toLocaleString() },
          { title: '错误信息', dataIndex: 'last_error', ellipsis: true, render: (v: string | null) => v ? <Tooltip title={v}><Text type="danger">{v}</Text></Tooltip> : <Text type="secondary">—</Text> },
        ]} locale={{ emptyText: '暂无索引任务' }} />
      </Card>
      <Card className="surface-card" title="RAG 检索测试" style={{ marginTop: 16 }} extra={<Button icon={<SearchOutlined />} onClick={() => setSearchOpen(true)}>打开检索测试</Button>}>
        <Text type="secondary">当前检索支持向量语义与 PostgreSQL 关键词混合召回，使用 RRF 融合；配置 rerank 模型后自动进行精排。</Text>
      </Card>
    </>}

    <Modal title="新建知识库" open={createOpen} onCancel={() => setCreateOpen(false)} onOk={() => createForm.submit()} confirmLoading={create.isPending} okText="创建" cancelText="取消"><Form form={createForm} layout="vertical" onFinish={(v) => create.mutate(v)}><Form.Item name="name" label="知识库名称" rules={[{required:true,max:128}]}><Input maxLength={128} placeholder="例如：售后服务手册" /></Form.Item><Form.Item name="description" label="描述"><Input.TextArea rows={3} maxLength={2000} /></Form.Item></Form></Modal>
    <Modal title="编辑知识库" open={!!editTarget} onCancel={() => setEditTarget(null)} onOk={() => editForm.submit()} confirmLoading={update.isPending} okText="保存" cancelText="取消"><Form form={editForm} layout="vertical" onFinish={(v) => editTarget && update.mutate({id:editTarget.id,value:v})}><Form.Item name="name" label="知识库名称" rules={[{required:true,max:128}]}><Input maxLength={128} /></Form.Item><Form.Item name="description" label="描述"><Input.TextArea rows={3} maxLength={2000} /></Form.Item></Form></Modal>
    <Modal title={`文档版本历史 · ${versionTarget?.filename || ''}`} open={!!versionTarget} onCancel={() => setVersionTarget(null)} footer={null} width={850}><Table rowKey="id" size="small" columns={versionColumns} dataSource={versionsQuery.data?.items || []} loading={versionsQuery.isLoading} pagination={false} /></Modal>
    <Modal title={`知识检索测试 · ${activeKB?.name || ''}`} open={searchOpen} onCancel={() => setSearchOpen(false)} footer={null} width={820}>
      <Form form={searchForm} layout="inline" onFinish={(v) => search.mutate({query:v.query,top_k:8})}><Form.Item name="query" rules={[{required:true}]} style={{ flex:1 }}><Input placeholder="例如：客户申请退款需要满足什么条件？" /></Form.Item><Form.Item><Button type="primary" htmlType="submit" loading={search.isPending} icon={<SearchOutlined />}>检索</Button></Form.Item></Form>
      {searchMode && <div style={{ marginTop: 16 }}><Tag color="blue">检索模式：{searchMode.includes('rerank') ? (searchMode.startsWith('hybrid') ? '向量 + 关键词混合召回 + Rerank 精排' : '关键词召回 + Rerank 精排') : searchMode === 'hybrid' ? '向量 + 关键词混合检索' : '关键词检索'}</Tag></div>}
      <Table rowKey="chunk_id" style={{ marginTop: 12 }} size="small" dataSource={searchResults} pagination={false} columns={[
        { title: '来源', dataIndex: 'filename', width: 180, render: (v: string) => <Text strong>{v || '知识片段'}</Text> },
        { title: '融合分数', dataIndex: 'score', width: 110, render: (v: number) => <Progress percent={Math.round(v*100)} size="small" format={(p) => `${p}%`} /> },
        { title: '召回方式', dataIndex: 'source', width: 100, render: (v: string) => <Tag>{v}</Tag> },
        { title: '内容片段', dataIndex: 'content', render: (v: string) => <Paragraph ellipsis={{rows:3, expandable:true}} style={{ marginBottom:0 }}>{v}</Paragraph> },
      ]} locale={{ emptyText: '输入问题后查看检索结果' }} />
    </Modal>
  </div>
}

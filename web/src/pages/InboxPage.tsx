import { useEffect, useMemo, useRef, useState } from 'react'
import { Avatar, Badge, Button, Empty, Form, Input, List, App, Modal, Popconfirm, Select, Skeleton, Space, Tag, Typography, Divider } from 'antd'
import { CheckOutlined, SendOutlined, SearchOutlined, UserOutlined, RobotOutlined, ReloadOutlined, PaperClipOutlined, DownloadOutlined, PlusOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, refreshAccessToken, unwrapItems, uploadFile, downloadFile, fetchBlob } from '../api/client'
import { useAuthStore } from '../store/auth'
import type { Conversation, Message as MessageModel } from '../types/api'
import { formatBytes } from '../utils/format'

const { Text } = Typography

export default function InboxPage() {
const { message } = App.useApp()
  const [selectedID, setSelectedID] = useState<string>()
  const [filter, setFilter] = useState('')
  const [assignmentFilter, setAssignmentFilter] = useState('')
  const [search, setSearch] = useState('')
  const [draft, setDraft] = useState('')
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [internalMode, setInternalMode] = useState(false)
  const [noteDraft, setNoteDraft] = useState('')
  const [previewImage, setPreviewImage] = useState<{ url: string; filename: string } | null>(null)
  const [dismissedCommand, setDismissedCommand] = useState<string | null>(null)
  const [suggestionIndex, setSuggestionIndex] = useState(0)
  const imageURLsRef = useRef<Record<string, string>>({})
  const [imageURLs, setImageURLs] = useState<Record<string, string>>({})
  const [replyOpen, setReplyOpen] = useState(false)
  const [replyForm] = Form.useForm()
  const queryClient = useQueryClient()
  const token = useAuthStore((s) => s.accessToken)
  const currentUser = useAuthStore((s) => s.user)
  const listQuery = useQuery({ queryKey: ['conversations', filter, assignmentFilter, search], queryFn: () => api.get<unknown>(`/conversations?page=1&page_size=100${filter ? `&status=${filter}` : ''}${assignmentFilter ? `&assignment=${assignmentFilter}` : ''}${search ? `&q=${encodeURIComponent(search)}` : ''}`), refetchInterval: 15000 })
  const conversations = unwrapItems<Conversation>(listQuery.data)
  const selected = conversations.find((c) => c.id === selectedID) || conversations[0]
  const messagesQuery = useQuery({ queryKey: ['messages', selected?.id], enabled: !!selected?.id, queryFn: () => api.get<{ items: MessageModel[]; next_after_sequence: number }>(`/conversations/${selected!.id}/messages?limit=100`) , refetchInterval: 10000 })
  const messages = useMemo(() => messagesQuery.data?.items ?? [], [messagesQuery.data?.items])
  type Attachment = { id: string; message_id: string; filename: string; mime_type: string; file_size: number }
  const attachmentsQuery = useQuery({ queryKey: ['attachments', selected?.id], enabled: !!selected?.id, queryFn: () => api.get<Attachment[]>(`/conversations/${selected!.id}/attachments`), refetchInterval: 10000 })
  const attachments = useMemo(() => attachmentsQuery.data ?? [], [attachmentsQuery.data])
  useEffect(() => {
    let cancelled = false
    for (const item of attachments) {
      if (!item.mime_type?.startsWith('image/') || imageURLsRef.current[item.id]) continue
      void fetchBlob(`/attachments/${item.id}/download`).then((blob) => {
        if (cancelled) return
        const url = URL.createObjectURL(blob)
        imageURLsRef.current[item.id] = url
        setImageURLs((prev) => ({ ...prev, [item.id]: url }))
      }).catch(() => { /* 图片加载失败时仍保留下载入口 */ })
    }
    return () => { cancelled = true }
  }, [attachments])
  useEffect(() => () => { Object.values(imageURLsRef.current).forEach((url) => URL.revokeObjectURL(url)) }, [])
  type InternalNote = { id:string; body:string; author_id:string; author_name:string; created_at:string }
  type QuickReply = { id:string; shortcut:string; title:string; content:string }
  const notesQuery = useQuery({ queryKey:['conversation-notes',selected?.id], enabled:!!selected?.id, queryFn:()=>api.get<InternalNote[]>(`/conversations/${selected!.id}/internal-notes`), refetchInterval:15000 })
  const quickRepliesQuery = useQuery({ queryKey:['support-replies'], queryFn:()=>api.get<unknown>('/support/quick-replies') })
  const quickReplies = unwrapItems<QuickReply>(quickRepliesQuery.data)
  const activeCommand = draft.match(/(?:^|\s)(\/[^\s]*)$/)?.[1] ?? ''
  const commandKeyword = activeCommand.slice(1).toLowerCase()
  const suggestionReplies = activeCommand
    ? quickReplies.filter((r) => !commandKeyword || (r.shortcut || '').toLowerCase().includes(commandKeyword) || r.title.toLowerCase().includes(commandKeyword)).slice(0, 6)
    : []
  const suggestionsOpen = !!activeCommand && activeCommand !== dismissedCommand && suggestionReplies.length > 0
  const createReply = useMutation({ mutationFn: (v: object) => api.post('/support/quick-replies', v), onSuccess: async () => { message.success('快捷回复已创建'); setReplyOpen(false); replyForm.resetFields(); await queryClient.invalidateQueries({ queryKey: ['support-replies'] }) }, onError: (e) => message.error(e instanceof Error ? e.message : '创建快捷回复失败') })
  const agentsQuery = useQuery({ queryKey:['support-agents'], queryFn:()=>api.get<unknown>('/support/agents') })
  const agents = unwrapItems<{id:string;display_name:string;email:string;presence:string;active_conversations:number}>(agentsQuery.data)


  useEffect(() => {
    if (!selected?.id || !token) return
    const controller = new AbortController()
    let retryTimer: number | undefined
    let lastEventID = ''
    const connect = async () => {
      try {
        const base = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '')
        const headers = new Headers({ Authorization: `Bearer ${useAuthStore.getState().accessToken || token}`, Accept: 'text/event-stream' })
        if (lastEventID) headers.set('Last-Event-ID', lastEventID)
        const response = await fetch(`${base}/conversations/${selected.id}/events/stream`, { headers, signal: controller.signal })
        if (response.status === 401) {
          if (await refreshAccessToken()) retryTimer = window.setTimeout(connect, 100)
          // A failed refresh already cleared the session and dispatched omnidesk:unauthorized.
          return
        }
        if (!response.ok || !response.body) { retryTimer = window.setTimeout(connect, 2500); return }
        const reader = response.body.getReader()
        const decoder = new TextDecoder()
        let buffer = ''
        while (!controller.signal.aborted) {
          const { value, done } = await reader.read()
          if (done) break
          buffer += decoder.decode(value, { stream: true })
          const frames = buffer.split('\n\n'); buffer = frames.pop() || ''
          for (const frame of frames) {
            const idLine = frame.split('\n').find((line) => line.startsWith('id:'))
            if (idLine) lastEventID = idLine.slice(3).trim()
          }
          if (frames.some((frame) => frame.includes('event: message.') || frame.includes('event: conversation.'))) {
            await queryClient.invalidateQueries({ queryKey: ['messages', selected.id] })
            await queryClient.invalidateQueries({ queryKey: ['conversations'] })
          }
        }
      } catch { /* reconnect is intentionally quiet on navigation/unmount */ }
      if (!controller.signal.aborted) retryTimer = window.setTimeout(connect, 2500)
    }
    void connect()
    return () => { controller.abort(); if (retryTimer) window.clearTimeout(retryTimer) }
  }, [selected?.id, token, queryClient])

  async function send() {
    const content = draft.trim()
    if ((!content && !selectedFile) || !selected) return
    try {
      const created = await api.post<MessageModel>(`/conversations/${selected.id}/messages`, { content: content || `附件：${selectedFile!.name}`, client_message_id: crypto.randomUUID() })
      if (selectedFile) {
        await uploadFile(`/conversations/${selected.id}/messages/${created.id}/attachments`, selectedFile)
        setSelectedFile(null)
        const input = document.getElementById('inbox-attachment-input') as HTMLInputElement | null
        if (input) input.value = ''
      }
      setDraft('')
      await queryClient.invalidateQueries({ queryKey: ['messages', selected.id] })
      await queryClient.invalidateQueries({ queryKey: ['attachments', selected.id] })
      await queryClient.invalidateQueries({ queryKey: ['conversations'] })
    } catch (e) { message.error(e instanceof Error ? e.message : '消息或附件发送失败') }
  }

  async function sendNote() {
    if (!selected || !noteDraft.trim()) return
    try {
      await api.post(`/conversations/${selected.id}/internal-notes`, { body: noteDraft.trim() })
      setNoteDraft('')
      setInternalMode(false)
      await queryClient.invalidateQueries({ queryKey:['conversation-notes',selected.id] })
      message.success('内部备注已保存，不会发送给客户')
    } catch(e) { message.error(e instanceof Error ? e.message : '备注保存失败') }
  }
  async function claimConversation() {
    if (!selected) return
    try {
      await api.post(`/conversations/${selected.id}/assignments/claim`, {})
      message.success('已接手该会话')
      await queryClient.invalidateQueries({queryKey:['conversations']})
      await queryClient.invalidateQueries({queryKey:['support-agents']})
    } catch(e) { message.error(e instanceof Error ? e.message : '接手失败') }
  }
  async function autoAssign() {
    if (!selected) return
    try {
      await api.post(`/conversations/${selected.id}/assignments/auto`, {})
      message.success('会话已自动分配')
      await queryClient.invalidateQueries({queryKey:['conversations']})
      await queryClient.invalidateQueries({queryKey:['support-agents']})
    } catch(e) { message.error(e instanceof Error ? e.message : '自动分配失败') }
  }
  async function assignTo(agentID:string) {
    if (!selected) return
    try {
      await api.post(`/conversations/${selected.id}/assignments`, { agent_id: agentID })
      message.success('会话已分配')
      await queryClient.invalidateQueries({queryKey:['conversations']})
      await queryClient.invalidateQueries({queryKey:['support-agents']})
    } catch(e) { message.error(e instanceof Error ? e.message : '分配失败') }
  }

  async function setMode(mode: 'ai' | 'human') {
    if (!selected) return
    try { await api.patch(`/conversations/${selected.id}/handling-mode`, { mode }); message.success(mode === 'ai' ? '已切换为 AI 接待' : '已切换为人工接待'); await queryClient.invalidateQueries({ queryKey: ['conversations'] }) }
    catch (e) { message.error(e instanceof Error ? e.message : '切换失败') }
  }

  async function closeConversation() {
    if (!selected) return
    try {
      await api.post(`/conversations/${selected.id}/close`, {})
      message.success('会话已结束，接待容量已释放')
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['conversations'] }),
        queryClient.invalidateQueries({ queryKey: ['support-agents'] }),
        queryClient.invalidateQueries({ queryKey: ['support-overview'] }),
        queryClient.invalidateQueries({ queryKey: ['support-presence'] }),
      ])
    } catch (e) { message.error(e instanceof Error ? e.message : '结束会话失败') }
  }

  function applyQuickReply(reply: QuickReply) {
    const replaced = activeCommand ? draft.replace(/(^|\s)(\/[^\s]*)$/, (_match, prefix: string) => `${prefix}${reply.content}`) : null
    setDraft(replaced ?? (draft ? `${draft}\n${reply.content}` : reply.content))
    setDismissedCommand(null)
    setSuggestionIndex(0)
  }

  const sortedMessages = useMemo(() => [...messages].sort((a, b) => a.sequence_no - b.sequence_no), [messages])

  return <div className="inbox-page">
    <div className="inbox-titlebar"><div><Text className="eyebrow">CUSTOMER SUPPORT</Text><Typography.Title level={2}>会话收件箱</Typography.Title></div><Space><Badge status="processing" text="SSE 实时事件" /><Button icon={<ReloadOutlined />} onClick={() => { void listQuery.refetch(); if (selected) void messagesQuery.refetch() }}>刷新</Button></Space></div>
    <div className="inbox-shell">
      <aside className="conversation-list-panel">
        <div className="inbox-list-toolbar"><Input allowClear prefix={<SearchOutlined />} placeholder="搜索客户或会话" value={search} onChange={(e) => setSearch(e.target.value)} /><Select value={filter || 'all'} onChange={(v) => setFilter(v === 'all' ? '' : v)} options={[{ value: 'all', label: '全部会话' }, { value: 'open', label: '开放' }, { value: 'pending', label: '待处理' }, { value: 'resolved', label: '已解决' }, { value: 'closed', label: '已关闭' }]} /><Select value={assignmentFilter||'all'} onChange={v=>setAssignmentFilter(v==='all'?'':v)} options={[{value:'all',label:'全部分配'},{value:'mine',label:'我的会话'},{value:'unassigned',label:'未分配'}]}/></div>
        {listQuery.isLoading ? <Skeleton active /> : <List className="conversation-list" dataSource={conversations} locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无会话" /> }} renderItem={(item) => <List.Item className={`conversation-row ${selected?.id === item.id ? 'selected' : ''}`} onClick={() => setSelectedID(item.id)}><List.Item.Meta avatar={<Avatar className="customer-avatar">{(item.customer_name || '访').slice(0, 1)}</Avatar>} title={<div className="conversation-row-title"><span>{item.customer_name || '访客客户'}</span><Text type="secondary">{formatTime(item.last_message_at || item.created_at)}</Text></div>} description={<><div className="conversation-preview">{item.subject || '暂无会话主题'}</div><Space size={5}><Tag bordered={false} color={item.handling_mode === 'ai' ? 'purple' : 'blue'}>{item.handling_mode === 'ai' ? 'AI' : '人工'}</Tag><Text type="secondary">{item.channel_name || '渠道'}</Text></Space></>} /></List.Item>} />}
      </aside>
      <main className="chat-panel">
        {selected ? <>
          <div className="chat-header">
            <div className="chat-header-top">
              <Space><Avatar size={38} className="customer-avatar">{(selected.customer_name || '访').slice(0, 1)}</Avatar><div className="chat-header-copy"><Text strong>{selected.customer_name || '访客客户'}</Text><div className="chat-header-subject"><Text type="secondary" className="small-muted">{selected.subject || '未命名会话'} · {selected.channel_name || '未知渠道'}</Text></div></div></Space>
              <Tag color={selected.status === 'open' ? 'success' : 'default'}>{selected.status}</Tag>
            </div>
            <div className="chat-header-actions">
              {selected.assigned_user_id !== currentUser?.id && <Button size="small" type="primary" ghost onClick={() => void claimConversation()}>接手会话</Button>}
              <Button size="small" onClick={() => void autoAssign()}>自动分配</Button>
              <Select className="chat-agent-select" size="small" placeholder="分配坐席" value={selected.assigned_user_id || undefined} onChange={(v) => void assignTo(v)} options={agents.map(a => ({ value: a.id, label: `${a.display_name || a.email} (${a.active_conversations})` }))} />
              <Select size="small" value={selected.handling_mode} onChange={(v) => void setMode(v as 'ai' | 'human')} options={[{ value: 'ai', label: 'AI 接待' }, { value: 'human', label: '人工接待' }]} />
              {selected.status !== 'resolved' && selected.status !== 'closed' && <Popconfirm title="结束该会话并释放坐席接待容量？" okText="确认结束" cancelText="取消" onConfirm={() => void closeConversation()}><Button size="small" type="primary" icon={<CheckOutlined />}>结束会话</Button></Popconfirm>}
            </div>
          </div>
          <div className="chat-messages">{messagesQuery.isLoading ? <Skeleton active /> : sortedMessages.length === 0 ? <Empty description="还没有消息，发送第一条消息开始沟通" /> : sortedMessages.map((item) => <div key={item.id} className={`message-line ${item.sender_type === 'agent' || item.sender_type === 'ai' ? 'outgoing' : 'incoming'}`}><div className="message-avatar">{item.sender_type === 'ai' ? <RobotOutlined /> : item.sender_type === 'agent' ? <UserOutlined /> : (selected.customer_name || '访').slice(0, 1)}</div><div className="message-body"><div className="message-meta"><Text strong>{senderLabel(item.sender_type)}</Text><Text type="secondary">{formatTime(item.created_at, true)}</Text></div><div className="message-bubble">{item.content || `[${item.message_type}]`}</div>{attachments.filter((a) => a.message_id === item.id).map((a) => { const imageURL = imageURLs[a.id]; const isImage = !!a.mime_type?.startsWith('image/'); return <div key={a.id} className="attachment-chip">
  {isImage && imageURL ? <button type="button" className="attachment-thumb" title="预览图片" onClick={() => setPreviewImage({ url: imageURL, filename: a.filename })}><img src={imageURL} alt={a.filename} /></button> : isImage ? <Text type="secondary">图片加载中…</Text> : null}
  <PaperClipOutlined className="attachment-icon" />
  <span className="attachment-meta"><span className="attachment-name">{a.filename}</span><span className="attachment-size">{formatBytes(a.file_size)}</span></span>
  <Button size="small" type="link" icon={<DownloadOutlined />} onClick={() => void downloadFile(`/attachments/${a.id}/download`, a.filename)}>下载</Button>
 </div> })}</div></div>)}</div>
          <div className="composer"><div className="composer-toolbar"><Space><Button size="small" type={internalMode?'primary':'default'} onClick={()=>setInternalMode(v=>!v)}>内部备注</Button><Select size="small" allowClear placeholder="选择快捷回复" style={{width:260}} options={quickReplies.map(r=>({value:r.id,label:`${r.shortcut || '/'} · ${r.title}`,shortcut:r.shortcut,title:r.title,content:r.content}))} optionRender={(option)=>{const d=option.data as {shortcut:string;title:string;content:string};return <div style={{display:'flex',flexDirection:'column',gap:3,maxWidth:320,padding:'2px 0'}}><Space size={6}><Tag color="purple" style={{margin:0}}>{d.shortcut||'/'}</Tag><Text strong style={{fontSize:12}}>{d.title}</Text></Space><Text type="secondary" style={{fontSize:11,whiteSpace:'normal',lineHeight:1.4}}>{d.content}</Text></div>}} onChange={(id)=>{const reply=quickReplies.find(r=>r.id===id);if(reply)applyQuickReply(reply)}}/><Button size="small" icon={<PlusOutlined />} onClick={()=>setReplyOpen(true)}>新增</Button></Space><Text type="secondary">{internalMode?'仅团队可见':'客户可见 · 输入 / 唤起快捷回复'}</Text></div>{internalMode ? <Input.TextArea value={noteDraft} onChange={(e)=>setNoteDraft(e.target.value)} placeholder="输入内部备注，仅团队成员可见" autoSize={{minRows:2,maxRows:5}}/> : <div className="composer-input-wrap" style={{position:'relative'}}>
   {suggestionsOpen ? <div style={{position:'absolute',left:0,right:0,bottom:'calc(100% + 6px)',zIndex:20,background:'#fff',border:'1px solid #e8edf4',borderRadius:10,boxShadow:'0 10px 28px rgba(29,42,70,.14)',maxHeight:230,overflow:'auto',padding:6}}>
    <div style={{fontSize:11,color:'#8a94a6',padding:'4px 8px 6px'}}>快捷回复 · ↑↓ 选择 · Enter 替换 · Esc 关闭</div>
    {suggestionReplies.map((r,i)=><button key={r.id} type="button" onMouseDown={(e)=>e.preventDefault()} onClick={()=>applyQuickReply(r)} style={{display:'flex',width:'100%',gap:8,alignItems:'flex-start',textAlign:'left',border:0,borderRadius:8,padding:'8px 10px',background:i===suggestionIndex?'#f0efff':'transparent',cursor:'pointer'}}>
     <Tag color="purple" style={{margin:0,flex:'none'}}>{r.shortcut||'/'}</Tag>
     <span style={{minWidth:0,flex:1}}><Text strong style={{fontSize:12}}>{r.title}</Text><Text type="secondary" style={{display:'block',fontSize:11,whiteSpace:'nowrap',overflow:'hidden',textOverflow:'ellipsis'}}>{r.content}</Text></span>
    </button>)}
   </div> : null}
   <Input.TextArea value={draft} onChange={(e)=>{setDraft(e.target.value);setDismissedCommand(null);setSuggestionIndex(0)}} onKeyDown={(e)=>{if(!suggestionsOpen)return;if(e.key==='ArrowDown'){e.preventDefault();setSuggestionIndex(v=>(v+1)%suggestionReplies.length)}else if(e.key==='ArrowUp'){e.preventDefault();setSuggestionIndex(v=>(v-1+suggestionReplies.length)%suggestionReplies.length)}else if(e.key==='Escape'){e.preventDefault();setDismissedCommand(activeCommand)}}} onPressEnter={(e)=>{if(suggestionsOpen){e.preventDefault();const reply=suggestionReplies[suggestionIndex];if(reply)applyQuickReply(reply);return}if(!e.shiftKey){e.preventDefault();void send()}}} placeholder="输入消息，输入 / 搜索快捷回复，Enter 发送，Shift + Enter 换行" autoSize={{ minRows: 2, maxRows: 5 }} />
  </div>}<div className="composer-actions"><Space><Button icon={<PaperClipOutlined />} disabled={internalMode} onClick={() => document.getElementById('inbox-attachment-input')?.click()}>添加附件</Button><input id="inbox-attachment-input" type="file" hidden accept="image/jpeg,image/png,image/webp,image/gif,application/pdf,text/plain,text/csv,.docx,.xlsx" onChange={(e) => setSelectedFile(e.target.files?.[0] ?? null)} />{selectedFile ? <Text type="secondary">{selectedFile.name}</Text> : <Text type="secondary">支持图片、PDF、DOCX、XLSX，最大 20 MB</Text>}</Space><Button type="primary" icon={<SendOutlined />} onClick={() => void (internalMode?sendNote():send())} disabled={internalMode?!noteDraft.trim():(!draft.trim() && !selectedFile)}>{internalMode?'保存备注':'发送消息'}</Button></div></div>
        </> : <div className="chat-empty"><Empty description="选择一个会话开始处理" /></div>}
      </main>
      <aside className="conversation-info"><div className="info-heading">客户信息</div>{selected ? <><div className="customer-profile"><Avatar size={58} className="customer-avatar">{(selected.customer_name || '访').slice(0, 1)}</Avatar><Text strong>{selected.customer_name || '访客客户'}</Text><Text type="secondary">{selected.customer_id}</Text></div><div className="info-section"><Text type="secondary">会话状态</Text><div><Tag color="success">{selected.status}</Tag></div></div><div className="info-section"><Text type="secondary">处理模式</Text><div>{selected.handling_mode === 'ai' ? 'AI 自动接待' : '人工客服'}</div></div><div className="info-section"><Text type="secondary">优先级</Text><div>{selected.priority}</div></div><div className="info-section"><Text type="secondary">会话 ID</Text><Text copyable className="id-text">{selected.id}</Text></div><Divider/><div className="info-section"><Text strong>内部备注（团队可见）</Text>{(notesQuery.data||[]).length===0?<Text type="secondary">暂无备注</Text>:(notesQuery.data||[]).map(n=><div key={n.id} style={{padding:'8px 0',borderBottom:'1px solid #f0f0f0'}}><Text strong>{n.author_name||'团队成员'}</Text><div style={{whiteSpace:'pre-wrap',fontSize:12,marginTop:4}}>{n.body}</div><Text type="secondary" style={{fontSize:10}}>{formatTime(n.created_at,true)}</Text></div>)}</div></> : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />}</aside>
    </div>
  <Modal title="新增快捷回复" open={replyOpen} onCancel={()=>setReplyOpen(false)} onOk={()=>replyForm.submit()} confirmLoading={createReply.isPending} okText="保存" cancelText="取消"><Form form={replyForm} layout="vertical" initialValues={{ visibility: 'team' }} onFinish={(v)=>createReply.mutate(v)}>
   <Form.Item name="title" label="标题" rules={[{ required: true }]}><Input placeholder="例如：欢迎语" /></Form.Item>
   <Form.Item name="shortcut" label="快捷指令"><Input placeholder="/welcome" /></Form.Item>
   <Form.Item name="content" label="回复内容" rules={[{ required: true }]}><Input.TextArea rows={4} placeholder="输入可快速插入的回复内容" /></Form.Item>
   <Form.Item name="visibility" label="可见范围"><Select options={[{ value: 'team', label: '团队共享' }, { value: 'private', label: '仅自己' }]} /></Form.Item>
  </Form></Modal>
  <Modal className="image-preview-modal" title={previewImage?.filename || '图片预览'} open={!!previewImage} footer={null} onCancel={() => setPreviewImage(null)} width="80%" centered>
   {previewImage ? <img src={previewImage.url} alt={previewImage.filename} /> : null}
  </Modal>
  </div>
}
function formatTime(value?: string | null, full = false) { if (!value) return ''; const date = new Date(value); return new Intl.DateTimeFormat('zh-CN', full ? { hour: '2-digit', minute: '2-digit' } : { month: '2-digit', day: '2-digit' }).format(date) }
function senderLabel(value: string) { return ({ customer: '客户', agent: '客服', ai: 'AI 助手', system: '系统' } as Record<string, string>)[value] || value }

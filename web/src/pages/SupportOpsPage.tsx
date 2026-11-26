import { useState } from 'react'
import { Avatar, Badge, Button, Card, Col, Form, Input, InputNumber, Modal, Popconfirm, Row, Select, Space, Statistic, Table, Tabs, Tag, Typography, App, Switch } from 'antd'
import { DeleteOutlined, ReloadOutlined, PlusOutlined, TeamOutlined, ClockCircleOutlined, UserOutlined, ThunderboltOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'

const { Title, Text } = Typography
type Agent = { id:string; email:string; display_name:string; avatar?:string; status:string; presence:string; max_concurrent:number; active_conversations:number; resolved_today:number; avg_first_response_seconds:number }
type Team = { id:string; name:string; description?:string; is_default:boolean; member_count:number }
type Reply = { id:string; shortcut:string; title:string; content:string; visibility:string }
type SLA = { id:string; name:string; first_response_seconds:number; resolution_seconds:number; enabled:boolean; is_default:boolean }
type Overview = { open:number; pending:number; resolved_today:number; unassigned:number; available_agents:number; active_agents:number; sla_at_risk:number; sla_breached:number; avg_first_response_seconds:number }
type WorkspaceMember = { id:string; email:string; display_name:string; status:string }

export default function SupportOpsPage() {
const { message } = App.useApp()
 const qc=useQueryClient()
 const [teamOpen,setTeamOpen]=useState(false),[replyOpen,setReplyOpen]=useState(false),[slaOpen,setSlaOpen]=useState(false),[editingSLA,setEditingSLA]=useState<SLA|null>(null),[memberTeam,setMemberTeam]=useState<Team|null>(null),[memberUser,setMemberUser]=useState<string>()
 const [teamForm]=Form.useForm(),[replyForm]=Form.useForm(),[slaForm]=Form.useForm()
 const overviewQ=useQuery({queryKey:['support-overview'],queryFn:()=>api.get<Overview>('/support/overview'),refetchInterval:30000})
 const agentsQ=useQuery({queryKey:['support-agents'],queryFn:()=>api.get<unknown>('/support/agents'),refetchInterval:30000})
 const workspaceMembersQ=useQuery({queryKey:['workspace-members'],queryFn:()=>api.get<unknown>('/members')})
 const teamsQ=useQuery({queryKey:['support-teams'],queryFn:()=>api.get<unknown>('/support/teams')})
 const repliesQ=useQuery({queryKey:['support-replies'],queryFn:()=>api.get<unknown>('/support/quick-replies')})
 const slaQ=useQuery({queryKey:['support-sla'],queryFn:()=>api.get<unknown>('/support/sla-policies')})
 const presenceQ=useQuery({queryKey:['support-presence'],queryFn:()=>api.get<{status:string;max_concurrent:number}>('/support/presence')})
 const teamMembersQ=useQuery({queryKey:['support-team-members',memberTeam?.id],enabled:!!memberTeam,queryFn:()=>api.get<unknown>(`/support/teams/${memberTeam!.id}/members`)})
 const teamMembers=unwrapItems<{user_id:string;display_name:string;email:string;avatar?:string;presence:string}>(teamMembersQ.data)
 const agents=unwrapItems<Agent>(agentsQ.data),teams=unwrapItems<Team>(teamsQ.data),replies=unwrapItems<Reply>(repliesQ.data),policies=unwrapItems<SLA>(slaQ.data),o=overviewQ.data
 const workspaceMembers=unwrapItems<WorkspaceMember>(workspaceMembersQ.data)
 const teamMemberOptions=workspaceMembers.filter(m=>m.status==='active'&&!teamMembers.some(tm=>tm.user_id===m.id)).map(m=>({value:m.id,label:`${m.display_name||m.email} · ${m.email}`}))
 const refresh=async()=>Promise.all([qc.invalidateQueries({queryKey:['support-overview']}),qc.invalidateQueries({queryKey:['support-agents']}),qc.invalidateQueries({queryKey:['workspace-members']}),qc.invalidateQueries({queryKey:['support-teams']}),qc.invalidateQueries({queryKey:['support-replies']}),qc.invalidateQueries({queryKey:['support-sla']})])
 const presence=useMutation({mutationFn:(v:{status:string;max_concurrent:number})=>api.put('/support/presence',v),onSuccess:async()=>{message.success('坐席状态已更新');await Promise.all([qc.invalidateQueries({queryKey:['support-presence']}),refresh()])},onError:e=>message.error(e instanceof Error?e.message:'状态更新失败')})
 const createTeam=useMutation({mutationFn:(v:object)=>api.post('/support/teams',v),onSuccess:async()=>{message.success('团队已创建');setTeamOpen(false);teamForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建团队失败')})
 const createReply=useMutation({mutationFn:(v:object)=>api.post('/support/quick-replies',v),onSuccess:async()=>{message.success('快捷回复已创建');setReplyOpen(false);replyForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建快捷回复失败')})
 const deleteReply=useMutation({mutationFn:(id:string)=>api.delete(`/support/quick-replies/${id}`),onSuccess:refresh,onError:e=>message.error(e instanceof Error?e.message:'删除失败')})
 const createSLA=useMutation({mutationFn:(v:object)=>api.post('/support/sla-policies',v),onSuccess:async()=>{message.success('SLA 策略已创建');setSlaOpen(false);slaForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建 SLA 失败')})
 const addTeamMember=useMutation({mutationFn:({teamID,userID}:{teamID:string;userID:string})=>api.post(`/support/teams/${teamID}/members`,{user_id:userID}),onSuccess:async()=>{message.success('成员已加入团队');setMemberUser(undefined);await qc.invalidateQueries({queryKey:['support-team-members']});await refresh()},onError:e=>message.error(e instanceof Error?e.message:'添加成员失败')})
 const removeTeamMember=useMutation({mutationFn:({teamID,userID}:{teamID:string;userID:string})=>api.delete(`/support/teams/${teamID}/members/${userID}`),onSuccess:async()=>{message.success('成员已移出团队');await qc.invalidateQueries({queryKey:['support-team-members']});await refresh()},onError:e=>message.error(e instanceof Error?e.message:'移除成员失败')})
 const updateSLA=useMutation({mutationFn:({id,v}:{id:string;v:object})=>api.patch(`/support/sla-policies/${id}`,v),onSuccess:async()=>{message.success('SLA 策略已更新');setSlaOpen(false);setEditingSLA(null);slaForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'更新 SLA 失败')})
 const deleteSLA=useMutation({mutationFn:(id:string)=>api.delete(`/support/sla-policies/${id}`),onSuccess:refresh,onError:e=>message.error(e instanceof Error?e.message:'删除失败')})
 return <div className="page-wrap">
  <div className="page-heading"><div><Text className="eyebrow">SUPPORT OPERATIONS</Text><Title level={2}>客服运营工作台</Title><Text type="secondary">统一查看服务队列、坐席负载、团队和服务时效。</Text></div><Space><Space size={4}><Badge status={presenceQ.data?.status==='available'?'success':presenceQ.data?.status==='busy'?'warning':presenceQ.data?.status==='away'?'default':'default'} /><Text style={{fontSize:12,color:presenceQ.data?.status==='available'?'#1aa777':'#6b7280'}}>{presenceQ.data?.status==='available'?'在线':presenceQ.data?.status==='busy'?'忙碌':presenceQ.data?.status==='away'?'离开':'离线'}</Text></Space><Select style={{width:130}} value={presenceQ.data?.status||'away'} onChange={v=>presence.mutate({status:v,max_concurrent:presenceQ.data?.max_concurrent||5})} options={[{value:'available',label:'在线接待'},{value:'busy',label:'忙碌'},{value:'away',label:'暂时离开'},{value:'offline',label:'离线'}]}/><Button icon={<ReloadOutlined/>} onClick={()=>void refresh()}>刷新</Button></Space></div>
  <Row gutter={[14,14]}>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="开放会话" value={o?.open??0} prefix={<MessageIcon/>}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="待处理" value={o?.pending??0}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="未分配" value={o?.unassigned??0}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="今日已解决" value={o?.resolved_today??0}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="在线坐席" value={o?.available_agents??0} suffix={`/ ${o?.active_agents??0}`}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="SLA 临近/超时" value={o?.sla_at_risk??0} valueStyle={{color:'#d48806'}}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="SLA 已超时" value={o?.sla_breached??0} valueStyle={{color:'#cf1322'}}/></Card></Col>
   <Col xs={12} md={6}><Card className="metric-card"><Statistic title="平均首次响应" value={Math.round(o?.avg_first_response_seconds??0)} suffix="秒"/></Card></Col>
  </Row>
  <Card className="surface-card" style={{marginTop:16}}><Tabs items={[
   {key:'agents',label:<Space><UserOutlined/>坐席状态与负载</Space>,children:<Table rowKey="id" loading={agentsQ.isLoading} dataSource={agents} pagination={{pageSize:8}} columns={[
    {title:'坐席',render:(_:unknown,a:Agent)=><div style={{display:'flex',alignItems:'center',gap:10}}><Avatar size={32} src={a.avatar||undefined} icon={<UserOutlined/>} style={{background:'#635bdb'}}>{(a.display_name||a.email||'U').slice(0,1).toUpperCase()}</Avatar><div><Text strong>{a.display_name||a.email}</Text><div><Text type="secondary">{a.email}</Text></div></div></div>},
    {title:'状态',dataIndex:'presence',render:(v:string)=><Tag color={v==='available'?'success':v==='busy'?'warning':v==='away'?'default':'default'}>{presenceLabel(v)}</Tag>},
    {title:'当前会话',dataIndex:'active_conversations'},
    {title:'今日解决',dataIndex:'resolved_today'},
    {title:'平均首次响应',dataIndex:'avg_first_response_seconds',render:(v:number)=>`${Math.round(v||0)} 秒`},
    {title:'最大并发',dataIndex:'max_concurrent'},
    {title:'容量',render:(_:unknown,a:Agent)=>`${Math.max(0,a.max_concurrent-a.active_conversations)} 个空位`},
   ]}/>},
   {key:'teams',label:<Space><TeamOutlined/>团队</Space>,children:<><div style={{display:'flex',justifyContent:'flex-end',marginBottom:12}}><Button type="primary" icon={<PlusOutlined/>} onClick={()=>setTeamOpen(true)}>创建团队</Button></div><Table rowKey="id" loading={teamsQ.isLoading} dataSource={teams} pagination={false} columns={[
    {title:'团队名称',dataIndex:'name',render:(v:string,r:Team)=><Space>{v}{r.is_default&&<Tag color="blue">默认团队</Tag>}</Space>},
    {title:'说明',dataIndex:'description',render:(v:string)=>v||'—'},
    {title:'成员数',dataIndex:'member_count'},
    {title:'操作',render:(_:unknown,r:Team)=><Button size="small" onClick={()=>setMemberTeam(r)}>管理成员</Button>}
   ]}/></>},
   {key:'replies',label:'快捷回复',children:<><div style={{display:'flex',justifyContent:'flex-end',marginBottom:12}}><Button type="primary" icon={<PlusOutlined/>} onClick={()=>setReplyOpen(true)}>新增快捷回复</Button></div><Table rowKey="id" loading={repliesQ.isLoading} dataSource={replies} pagination={false} columns={[
    {title:'快捷指令',dataIndex:'shortcut'}, {title:'标题',dataIndex:'title'}, {title:'内容',dataIndex:'content',render:(v:string)=><Text ellipsis style={{maxWidth:420}}>{v}</Text>},
    {title:'范围',dataIndex:'visibility',render:(v:string)=>v==='team'?'团队共享':'个人'},
    {title:'操作',render:(_:unknown,r:Reply)=><Popconfirm title="归档此快捷回复？" okText="确认归档" cancelText="取消" onConfirm={()=>deleteReply.mutate(r.id)}><Button danger type="link" icon={<DeleteOutlined/>}>归档</Button></Popconfirm>}
   ]}/></>},
   {key:'sla',label:<Space><ClockCircleOutlined/>SLA 策略</Space>,children:<><div style={{display:'flex',justifyContent:'flex-end',marginBottom:12}}><Button type="primary" icon={<PlusOutlined/>} onClick={()=>{setEditingSLA(null);slaForm.resetFields();slaForm.setFieldsValue({first_response_seconds:900,resolution_seconds:86400,enabled:true,is_default:false});setSlaOpen(true)}}>新增 SLA 策略</Button></div><Table rowKey="id" loading={slaQ.isLoading} dataSource={policies} pagination={false} columns={[
    {title:'策略名称',dataIndex:'name',render:(v:string,r:SLA)=><Space>{v}{r.is_default&&<Tag color="blue">默认</Tag>}</Space>},
    {title:'首次响应目标',dataIndex:'first_response_seconds',render:(v:number)=>duration(v)},
    {title:'解决目标',dataIndex:'resolution_seconds',render:(v:number)=>duration(v)},
    {title:'状态',dataIndex:'enabled',render:(v:boolean)=><Tag color={v?'success':'default'}>{v?'启用':'停用'}</Tag>},
    {title:'操作',render:(_:unknown,r:SLA)=><Space><Button size="small" onClick={()=>{setEditingSLA(r);slaForm.setFieldsValue({name:r.name,first_response_seconds:r.first_response_seconds,resolution_seconds:r.resolution_seconds,enabled:r.enabled,is_default:r.is_default});setSlaOpen(true)}}>编辑</Button>{!r.is_default&&<Popconfirm title="删除此 SLA 策略？" okText="确认删除" cancelText="取消" onConfirm={()=>deleteSLA.mutate(r.id)}><Button type="link" danger icon={<DeleteOutlined/>}>删除</Button></Popconfirm>}</Space>}
   ]}/></>},
  ]}/></Card>
  <Modal title={`团队成员 · ${memberTeam?.name||''}`} open={!!memberTeam} onCancel={()=>setMemberTeam(null)} footer={null} width={680}>
   <Space style={{width:'100%',marginBottom:14}} align="start"><Select showSearch optionFilterProp="label" placeholder="选择要加入的成员" style={{width:340}} value={memberUser} onChange={setMemberUser} loading={workspaceMembersQ.isLoading} options={teamMemberOptions}/><Button type="primary" disabled={!memberUser||!memberTeam} onClick={()=>memberTeam&&memberUser&&addTeamMember.mutate({teamID:memberTeam.id,userID:memberUser})}>添加成员</Button></Space>
   <Table rowKey="user_id" size="small" loading={teamMembersQ.isLoading} dataSource={teamMembers} pagination={false} columns={[{title:'成员',render:(_:unknown,m:{user_id:string;display_name:string;email:string;avatar?:string;presence:string})=><div style={{display:'flex',alignItems:'center',gap:8}}><Avatar size={28} src={m.avatar||undefined} icon={<UserOutlined/>} style={{background:'#635bdb'}}>{(m.display_name||m.email||'U').slice(0,1).toUpperCase()}</Avatar><div><Text strong>{m.display_name}</Text><div><Text type="secondary">{m.email}</Text></div></div></div>},{title:'状态',dataIndex:'presence',render:(v:string)=><Tag>{presenceLabel(v)}</Tag>},{title:'操作',render:(_:unknown,m:{user_id:string;display_name:string;email:string;presence:string})=><Button danger type="link" onClick={()=>memberTeam&&removeTeamMember.mutate({teamID:memberTeam.id,userID:m.user_id})}>移出</Button>}]}/>
  </Modal>
  <Modal title="创建支持团队" open={teamOpen} onCancel={()=>setTeamOpen(false)} onOk={()=>teamForm.submit()} confirmLoading={createTeam.isPending}><Form form={teamForm} layout="vertical" onFinish={v=>createTeam.mutate(v)}><Form.Item name="name" label="团队名称" rules={[{required:true,max:120}]}><Input/></Form.Item><Form.Item name="description" label="团队说明"><Input.TextArea rows={3}/></Form.Item></Form></Modal>
  <Modal title="新增快捷回复" open={replyOpen} onCancel={()=>setReplyOpen(false)} onOk={()=>replyForm.submit()} confirmLoading={createReply.isPending}><Form form={replyForm} layout="vertical" initialValues={{visibility:'team'}} onFinish={v=>createReply.mutate(v)}><Form.Item name="title" label="标题" rules={[{required:true}]}><Input/></Form.Item><Form.Item name="shortcut" label="快捷指令"><Input placeholder="/welcome"/></Form.Item><Form.Item name="content" label="回复内容" rules={[{required:true}]}><Input.TextArea rows={4}/></Form.Item><Form.Item name="visibility" label="可见范围"><Select options={[{value:'team',label:'团队共享'},{value:'private',label:'仅自己'}]}/></Form.Item></Form></Modal>
  <Modal title={editingSLA?'编辑 SLA 策略':'新增 SLA 策略'} open={slaOpen} onCancel={()=>{setSlaOpen(false);setEditingSLA(null)}} onOk={()=>slaForm.submit()} confirmLoading={createSLA.isPending||updateSLA.isPending}><Form form={slaForm} layout="vertical" initialValues={{first_response_seconds:900,resolution_seconds:86400,enabled:true,is_default:false}} onFinish={v=>editingSLA?updateSLA.mutate({id:editingSLA.id,v}):createSLA.mutate(v)}><Form.Item name="name" label="策略名称" rules={[{required:true}]}><Input/></Form.Item><Form.Item name="first_response_seconds" label="首次响应目标（秒）" rules={[{required:true}]}><InputNumber min={60} max={2592000} style={{width:'100%'}}/></Form.Item><Form.Item name="resolution_seconds" label="解决目标（秒）" rules={[{required:true}]}><InputNumber min={300} max={7776000} style={{width:'100%'}}/></Form.Item><Form.Item name="enabled" label="启用" valuePropName="checked"><Switch/></Form.Item><Form.Item name="is_default" label="设为默认" valuePropName="checked"><Switch/></Form.Item></Form></Modal>
 </div>
}
function presenceLabel(v:string){return ({available:'在线接待',busy:'忙碌',away:'暂时离开',offline:'离线'} as Record<string,string>)[v]||v}
function duration(v:number){if(v<3600)return `${Math.round(v/60)} 分钟`;if(v<86400)return `${(v/3600).toFixed(1)} 小时`;return `${(v/86400).toFixed(1)} 天`}
function MessageIcon(){return <ThunderboltOutlined/>}

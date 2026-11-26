import { useState } from 'react'
import { Alert, Button, Card, Col, Form, Input, Modal, Popconfirm, Row, Select, Space, Table, Tag, Typography, App } from 'antd'
import { PlusOutlined, ReloadOutlined, ThunderboltOutlined, HistoryOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'

const { Title, Text, Paragraph } = Typography
type Workflow = { id:string; name:string; description?:string; status:string; trigger_type:string; conditions:Array<{field:string;operator:string;value:unknown}>; actions:Array<{type:string;config:Record<string,unknown>}>; version:number; updated_at:string }
type Run = { id:string; workflow_id:string; workflow_version:number; event_type:string; status:string; attempts:number; last_error?:string; created_at:string; completed_at?:string }
type RunDetail = { run:Run; steps:Array<{id:string;step_order:number;action_type:string;status:string;input:unknown;output:unknown;error_message?:string}> }
const triggers = ['conversation.created','message.received','message.queued','conversation.status_changed','conversation.priority_changed','conversation.assigned','conversation.unassigned','conversation.transferred']
const actionHelp = [
 {value:'set_priority',label:'设置会话优先级',sample:{priority:3}},
 {value:'set_status',label:'设置会话状态',sample:{status:'pending'}},
 {value:'set_handling_mode',label:'切换 AI / 人工模式',sample:{mode:'human'}},
 {value:'assign_to_team',label:'分配到团队',sample:{team_id:'团队 UUID'}},
 {value:'auto_assign',label:'自动分配给在线坐席',sample:{}},
 {value:'add_customer_tag',label:'添加客户标签',sample:{tag_id:'标签 UUID'}},
 {value:'set_customer_lifecycle',label:'更新客户生命周期',sample:{stage:'active'}},
]
const conditionFields = [
 {value:'conversation.status',label:'会话状态',kind:'text'},
 {value:'conversation.priority',label:'会话优先级',kind:'number'},
 {value:'conversation.handling_mode',label:'接待模式',kind:'text'},
 {value:'conversation.assigned_user_id',label:'是否已分配坐席',kind:'text'},
 {value:'customer.email',label:'客户邮箱',kind:'text'},
 {value:'channel.type',label:'渠道类型',kind:'text'},
 {value:'message.content',label:'消息内容',kind:'text'},
 {value:'message.sender_type',label:'消息发送者',kind:'text'},
 {value:'event.type',label:'触发事件',kind:'text'},
]
const operatorOptions = [
 {value:'eq',label:'等于'},{value:'neq',label:'不等于'},
 {value:'gt',label:'大于'},{value:'gte',label:'大于或等于'},
 {value:'lt',label:'小于'},{value:'lte',label:'小于或等于'},
 {value:'contains',label:'包含'},{value:'in',label:'属于列表'},
]
export default function WorkflowsPage(){
const { message } = App.useApp()
 const qc=useQueryClient()
 const [modal,setModal]=useState(false),[editing,setEditing]=useState<Workflow|null>(null),[runsFor,setRunsFor]=useState<Workflow|null>(null),[detail,setDetail]=useState<RunDetail|null>(null)
 const [form]=Form.useForm()
 const query=useQuery({queryKey:['workflows'],queryFn:()=>api.get<unknown>('/workflows')})
 const teamsQ=useQuery({queryKey:['support-teams'],queryFn:()=>api.get<unknown>('/support/teams')})
 const tagsQ=useQuery({queryKey:['customer-tags'],queryFn:()=>api.get<unknown>('/customer-tags')})
 const teams=unwrapItems<{id:string;name:string}>(teamsQ.data)
 const customerTags=unwrapItems<{id:string;name:string}>(tagsQ.data)

 const workflows=unwrapItems<Workflow>(query.data)
 const runsQ=useQuery({queryKey:['workflow-runs',runsFor?.id],enabled:!!runsFor,queryFn:()=>api.get<unknown>(`/workflows/${runsFor!.id}/runs`)})
 const runs=unwrapItems<Run>(runsQ.data)
 const save=useMutation({mutationFn:({id,data}:{id?:string;data:unknown})=>id?api.put(`/workflows/${id}`,data):api.post('/workflows',data),onSuccess:async()=>{message.success('工作流已保存');setModal(false);setEditing(null);form.resetFields();await qc.invalidateQueries({queryKey:['workflows']})},onError:e=>message.error(e instanceof Error?e.message:'保存失败')})
 const retry=useMutation({mutationFn:(id:string)=>api.post(`/workflow-runs/${id}/retry`,{}),onSuccess:async()=>{message.success('失败任务已重新排队');await qc.invalidateQueries({queryKey:['workflow-runs']})},onError:e=>message.error(e instanceof Error?e.message:'重试失败')})
 const archive=useMutation({mutationFn:(id:string)=>api.delete(`/workflows/${id}`),onSuccess:async()=>{message.success('工作流已归档');await qc.invalidateQueries({queryKey:['workflows']})},onError:e=>message.error(e instanceof Error?e.message:'归档失败')})
 const openNew=()=>{setEditing(null);form.setFieldsValue({name:'',description:'',trigger_type:'message.received',status:'draft',conditions:[],actions:[{type:'auto_assign'}]});setModal(true)}
 const openEdit=(w:Workflow)=>{setEditing(w);form.setFieldsValue({name:w.name,description:w.description||'',trigger_type:w.trigger_type,status:w.status,conditions:(w.conditions||[]).map(x=>({field:x.field,operator:x.operator,value:Array.isArray(x.value)?x.value.join(', '):(typeof x.value==='string'||typeof x.value==='number'?x.value:JSON.stringify(x.value))})),actions:(w.actions||[]).map(x=>({type:x.type,...x.config}))});setModal(true)}
 const submit=()=>form.validateFields().then(v=>{
   const conditions=(v.conditions||[]).map((x:{field:string;operator:string;value:unknown})=>({field:x.field,operator:x.operator,value:x.operator==='in'?String(x.value).split(',').map((part:string)=>part.trim()).filter(Boolean):(typeof x.value==='string'&&['conversation.priority'].includes(x.field)?Number(x.value):x.value)}))
   const actions=(v.actions||[]).map((x:Record<string,unknown>)=>{const {type,...rest}=x;const config:Record<string,unknown>={};Object.entries(rest).forEach(([k,val])=>{if(val!==undefined&&val!==''&&val!==null)config[k]=val});return {type,config}})
   save.mutate({id:editing?.id,data:{name:v.name,description:v.description,status:v.status,trigger_type:v.trigger_type,conditions,actions}})
 })
 const openRuns=(w:Workflow)=>{setRunsFor(w);setDetail(null)}
 const showDetail=async(run:Run)=>{try{const res=await api.get<RunDetail>(`/workflow-runs/${run.id}`);setDetail(res)}catch(e){message.error(e instanceof Error?e.message:'加载执行详情失败')}}
 return <div className="page-wrap">
  <div className="page-heading"><div><Text className="eyebrow">AUTOMATION</Text><Title level={2}>自动化工作流</Title><Paragraph type="secondary">用事件触发、条件判断和动作执行，把重复客服操作交给系统。</Paragraph></div><Space><Button icon={<ReloadOutlined/>} onClick={()=>void qc.invalidateQueries({queryKey:['workflows']})}>刷新</Button><Button type="primary" icon={<PlusOutlined/>} onClick={openNew}>创建工作流</Button></Space></div>
  <Alert showIcon type="info" message="执行安全边界" description="当前版本支持会话状态、优先级、接待模式、团队分配、自动分配和客户标签动作；不会自动向客户发送消息。工作流仅处理已接入事件流的触发类型。" style={{marginBottom:16}}/>
  <Row gutter={[14,14]}><Col xs={24} md={8}><Card><Text type="secondary">工作流总数</Text><Title level={2}>{workflows.length}</Title></Card></Col><Col xs={24} md={8}><Card><Text type="secondary">运行中规则</Text><Title level={2}>{workflows.filter(w=>w.status==='active').length}</Title></Card></Col><Col xs={24} md={8}><Card><Text type="secondary">触发事件</Text><Title level={2}>{triggers.length}</Title></Card></Col></Row>
  <Card style={{marginTop:16}} title={<Space><ThunderboltOutlined/>工作流规则</Space>}>
   <Table rowKey="id" loading={query.isLoading} dataSource={workflows} pagination={{pageSize:10}} columns={[
    {title:'名称',dataIndex:'name',render:(v:string,w:Workflow)=><div><Text strong>{v}</Text><div><Text type="secondary">{w.description||'—'}</Text></div></div>},
    {title:'触发事件',dataIndex:'trigger_type',render:(v:string)=><Tag color="blue">{v}</Tag>},
    {title:'条件 / 动作',render:(_:unknown,w:Workflow)=><Text>{w.conditions?.length||0} 个条件 · {w.actions?.length||0} 个动作</Text>},
    {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='active'?'success':v==='paused'?'warning':v==='archived'?'default':'processing'}>{({active:'启用',paused:'暂停',draft:'草稿',archived:'已归档'} as Record<string,string>)[v]||v}</Tag>},
    {title:'版本',dataIndex:'version'},
    {title:'更新于',dataIndex:'updated_at',render:(v:string)=>new Date(v).toLocaleString()},
    {title:'操作',render:(_:unknown,w:Workflow)=><Space wrap><Button size="small" onClick={()=>openEdit(w)} disabled={w.status==='archived'}>编辑</Button><Button size="small" icon={<HistoryOutlined/>} onClick={()=>openRuns(w)}>运行记录</Button>{w.status!=='archived'&&<Popconfirm title="归档此工作流？" onConfirm={()=>archive.mutate(w.id)}><Button size="small" danger>归档</Button></Popconfirm>}</Space>}
   ]}/>
  </Card>
  <Modal title={editing?'编辑工作流':'创建工作流'} open={modal} onCancel={()=>setModal(false)} onOk={submit} width={900} confirmLoading={save.isPending}>
   <Form form={form} layout="vertical">
    <Form.Item name="name" label="工作流名称" rules={[{required:true,max:160}]}><Input placeholder="例如：高优先级会话自动分配"/></Form.Item>
    <Form.Item name="description" label="说明"><Input.TextArea rows={2} maxLength={1000}/></Form.Item>
    <Row gutter={12}><Col span={12}><Form.Item name="trigger_type" label="触发事件" rules={[{required:true}]}><Select options={triggers.map(v=>({value:v,label:({ 'conversation.created':'创建会话','message.received':'收到客户消息','message.queued':'消息进入队列','conversation.status_changed':'会话状态变化','conversation.priority_changed':'会话优先级变化','conversation.assigned':'分配坐席','conversation.unassigned':'取消分配','conversation.transferred':'会话转接'} as Record<string,string>)[v]||v}))}/></Form.Item></Col><Col span={12}><Form.Item name="status" label="状态"><Select options={[{value:'draft',label:'草稿'},{value:'active',label:'启用'},{value:'paused',label:'暂停'}]}/></Form.Item></Col></Row>
    <Card size="small" title="触发条件" extra={<Text type="secondary">所有条件同时满足时执行</Text>}>
     <Form.List name="conditions">{(fields,{add,remove})=><Space direction="vertical" style={{width:'100%'}}>{fields.map(({key,name,...rest})=><Row key={key} gutter={8} align="middle">
      <Col span={8}><Form.Item {...rest} name={[name,'field']} rules={[{required:true,message:'请选择字段'}]}><Select placeholder="选择判断字段" options={conditionFields.map(x=>({value:x.value,label:x.label}))}/></Form.Item></Col>
      <Col span={6}><Form.Item {...rest} name={[name,'operator']} rules={[{required:true}]}><Select placeholder="判断方式" options={operatorOptions}/></Form.Item></Col>
      <Col span={8}><Form.Item {...rest} name={[name,'value']} rules={[{required:true,message:'请填写判断值'}]}><Input placeholder="输入比较值"/></Form.Item></Col>
      <Col span={2}><Button danger type="text" onClick={()=>remove(name)}>删除</Button></Col>
     </Row>)}<Button type="dashed" block onClick={()=>add({field:'conversation.priority',operator:'gte',value:'3'})}>＋ 添加条件</Button></Space>}</Form.List>
    </Card>
    <Card size="small" title="执行动作" style={{marginTop:14}} extra={<Text type="secondary">按列表顺序执行</Text>}>
     <Form.List name="actions">{(fields,{add,remove})=><Space direction="vertical" style={{width:'100%'}}>{fields.map(({key,name,...rest})=><Card key={key} size="small" type="inner" title={`动作 ${name+1}`} extra={<Button danger type="text" disabled={fields.length===1} onClick={()=>remove(name)}>删除</Button>}>
      <Row gutter={10}>
       <Col span={12}><Form.Item {...rest} name={[name,'type']} label="执行什么操作" rules={[{required:true}]}><Select placeholder="选择动作" options={actionHelp.map(x=>({value:x.value,label:x.label}))}/></Form.Item></Col>
       <Col span={12}><Form.Item noStyle shouldUpdate={(prev,next)=>prev.actions?.[name]?.type!==next.actions?.[name]?.type}>{({getFieldValue})=>{const type=getFieldValue(['actions',name,'type']);if(type==='set_priority')return <Form.Item name={[name,'priority']} label="设置优先级" rules={[{required:true}]}><Select options={[0,1,2,3,4,5].map(v=>({value:v,label:`${v} 级`}))}/></Form.Item>;if(type==='set_status')return <Form.Item name={[name,'status']} label="设置状态" rules={[{required:true}]}><Select options={[{value:'open',label:'开放'},{value:'pending',label:'待处理'},{value:'resolved',label:'已解决'},{value:'closed',label:'已关闭'}]}/></Form.Item>;if(type==='set_handling_mode')return <Form.Item name={[name,'mode']} label="接待模式" rules={[{required:true}]}><Select options={[{value:'ai',label:'AI 接待'},{value:'human',label:'人工接待'}]}/></Form.Item>;if(type==='assign_to_team'||type==='auto_assign')return <Form.Item name={[name,'team_id']} label={type==='assign_to_team'?'指定团队':'指定团队（可留空）'} rules={type==='assign_to_team'?[{required:true,message:'请选择团队'}]:[]}><Select allowClear placeholder="选择客服团队" options={teams.map(t=>({value:t.id,label:t.name}))}/></Form.Item>;if(type==='set_customer_lifecycle')return <Form.Item name={[name,'stage']} label='客户生命周期阶段' rules={[{required:true}]}><Select options={[{value:'new',label:'新客户'},{value:'active',label:'活跃客户'},{value:'at_risk',label:'流失风险'},{value:'dormant',label:'沉睡客户'},{value:'churned',label:'已流失'}]}/></Form.Item>;if(type==='add_customer_tag')return <Form.Item name={[name,'tag_id']} label="添加客户标签" rules={[{required:true}]}><Select placeholder="选择客户标签" options={customerTags.map(t=>({value:t.id,label:t.name}))}/></Form.Item>;return <Text type="secondary">此动作无需额外配置</Text>}}</Form.Item></Col>
      </Row>
     </Card>)}<Button type="dashed" block onClick={()=>add({type:'auto_assign'})}>＋ 添加执行动作</Button></Space>}</Form.List>
    </Card>
    <Alert type="info" showIcon style={{marginTop:12}} message="无需填写代码或 JSON。系统会自动保存配置；团队和标签可直接从现有数据中选择。"/>
   </Form>
  </Modal>
  <Modal title={`运行记录 · ${runsFor?.name||''}`} open={!!runsFor} onCancel={()=>{setRunsFor(null);setDetail(null)}} footer={null} width={850}>
   <Table rowKey="id" size="small" loading={runsQ.isLoading} dataSource={runs} pagination={{pageSize:8}} columns={[
    {title:'事件',dataIndex:'event_type'}, {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='succeeded'?'success':v==='failed'?'error':v==='skipped'?'default':'processing'}>{v}</Tag>},
    {title:'尝试次数',dataIndex:'attempts'}, {title:'创建时间',dataIndex:'created_at',render:(v:string)=>new Date(v).toLocaleString()},
    {title:'错误',dataIndex:'last_error',render:(v:string)=><Text type="danger">{v||'—'}</Text>},
    {title:'详情',render:(_:unknown,r:Run)=><Space><Button type="link" onClick={()=>void showDetail(r)}>查看</Button>{r.status==='failed'&&<Button type="link" onClick={()=>retry.mutate(r.id)}>重试</Button>}</Space>}
   ]}/>
   {detail&&<Card size="small" title="执行详情" style={{marginTop:12}}><pre style={{whiteSpace:'pre-wrap',maxHeight:260,overflow:'auto'}}>{JSON.stringify(detail,null,2)}</pre></Card>}
  </Modal>
 </div>
}

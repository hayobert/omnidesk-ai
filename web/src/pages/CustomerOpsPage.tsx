import { useMemo, useState } from 'react'
import { Alert, Button, Card, Col, DatePicker, Form, Input, InputNumber, Modal, Popconfirm, Row, Select, Space, Statistic, Table, Tabs, Tag, Typography, App } from 'antd'
import { DeleteOutlined, PlusOutlined, ReloadOutlined, FilterOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import dayjs from 'dayjs'
import { api, unwrapItems } from '../api/client'

const { Title, Text, Paragraph } = Typography
type Segment={id:string;name:string;description:string;criteria:{lifecycle_stage?:string;email_present?:boolean;tag_id?:string;created_within_days?:number;inactive_days?:number};customer_count:number;updated_at:string}
type Followup={id:string;customer_id:string;title:string;description:string;status:string;priority:string;due_at?:string;assigned_user_id?:string;created_at:string}
type Customer={id:string;display_name?:string;email?:string;phone?:string;lifecycle_stage:string;created_at:string}
const stages=[{value:'new',label:'新客户'},{value:'active',label:'活跃客户'},{value:'at_risk',label:'流失风险'},{value:'dormant',label:'沉睡客户'},{value:'churned',label:'已流失'}]
const statusLabel:Record<string,string>={open:'待跟进',in_progress:'跟进中',completed:'已完成',cancelled:'已取消'}
export default function CustomerOpsPage(){
const { message } = App.useApp()
 const qc=useQueryClient()
 const [segmentOpen,setSegmentOpen]=useState(false),[followupOpen,setFollowupOpen]=useState(false),[customersOpen,setCustomersOpen]=useState<Segment|null>(null),[membersOpen,setMembersOpen]=useState<Segment|null>(null)
 const [segmentForm]=Form.useForm(),[followupForm]=Form.useForm(),[memberForm]=Form.useForm()
 const overview=useQuery({queryKey:['crm-overview'],queryFn:()=>api.get<{lifecycle:{stage:string;count:number}[];followups:{open:number;overdue:number;completed:number};engagement:{total_customers:number;recently_contacted_30d:number;repeat_customers:number;total_conversations:number}}>('/crm/overview')})
 const segmentsQ=useQuery({queryKey:['crm-segments'],queryFn:()=>api.get<unknown>('/crm/segments')})
 const followupsQ=useQuery({queryKey:['crm-followups'],queryFn:()=>api.get<unknown>('/crm/followups')})
 const customersQ=useQuery({queryKey:['crm-segment-customers',customersOpen?.id],enabled:!!customersOpen,queryFn:()=>api.get<unknown>(`/crm/segments/${customersOpen!.id}/customers`)})
 const segments=unwrapItems<Segment>(segmentsQ.data),followups=unwrapItems<Followup>(followupsQ.data)
 const segmentCustomers=unwrapItems<Customer>(customersQ.data)
 const tagsQ=useQuery({queryKey:['customer-tags'],queryFn:()=>api.get<unknown>('/customer-tags')})
 const customerOptionsQ=useQuery({queryKey:['crm-customer-options'],queryFn:()=>api.get<unknown>('/customers?page=1&page_size=100')})
 const agentsQ=useQuery({queryKey:['support-agents'],queryFn:()=>api.get<unknown>('/support/agents')})
 const tags=unwrapItems<{id:string;name:string}>(tagsQ.data)
 const customerOptions=unwrapItems<Customer>(customerOptionsQ.data)
 const agents=unwrapItems<{id:string;display_name:string;email:string}>(agentsQ.data)
 const refresh=async()=>{await Promise.all([qc.invalidateQueries({queryKey:['crm-overview']}),qc.invalidateQueries({queryKey:['crm-segments']}),qc.invalidateQueries({queryKey:['crm-followups']})])}
 const refreshSegment=async(id:string)=>{await Promise.all([qc.invalidateQueries({queryKey:['crm-segments']}),qc.invalidateQueries({queryKey:['crm-segment-customers',id]})])}
 const createSegment=useMutation({mutationFn:(v:Record<string,unknown>)=>api.post('/crm/segments',{name:v.name,description:v.description||'',criteria:{lifecycle_stage:v.lifecycle_stage||'',email_present:v.email_present,tag_id:v.tag_id||'',created_within_days:v.created_within_days||0,inactive_days:v.inactive_days||0}}),onSuccess:async()=>{message.success('客户分群已创建');setSegmentOpen(false);segmentForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建分群失败')})
 const deleteSegment=useMutation({mutationFn:(id:string)=>api.delete(`/crm/segments/${id}`),onSuccess:async()=>{message.success('分群已归档');await refresh()},onError:e=>message.error(e instanceof Error?e.message:'归档失败')})
 const addSegmentCustomers=useMutation({mutationFn:({id,ids}:{id:string;ids:string[]})=>api.post(`/crm/segments/${id}/members`,{customer_ids:ids}),onSuccess:async(_,v)=>{message.success('客户已加入分群');setMembersOpen(null);memberForm.resetFields();await refreshSegment(v.id)},onError:e=>message.error(e instanceof Error?e.message:'加入分群失败')})
 const removeSegmentCustomer=useMutation({mutationFn:({id,customerID}:{id:string;customerID:string})=>api.post(`/crm/segments/${id}/members/remove`,{customer_ids:[customerID]}),onSuccess:async(_,v)=>{message.success('客户已从分群移除');await refreshSegment(v.id)},onError:e=>message.error(e instanceof Error?e.message:'移除客户失败')})
 const createFollowup=useMutation({mutationFn:(v:Record<string,unknown>)=>api.post('/crm/followups',{...v,due_at:v.due_at?dayjs(v.due_at as string).toISOString():undefined}),onSuccess:async()=>{message.success('跟进任务已创建');setFollowupOpen(false);followupForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建跟进失败')})
 const updateFollowup=useMutation({mutationFn:({id,status}:{id:string;status:string})=>api.put(`/crm/followups/${id}/status`,{status}),onSuccess:refresh,onError:e=>message.error(e instanceof Error?e.message:'更新跟进失败')})
 const lifecycle=useMemo(()=>overview.data?.lifecycle||[],[overview.data?.lifecycle])
 const stageCounts=useMemo(()=>Object.fromEntries(lifecycle.map(x=>[x.stage,x.count])),[lifecycle])
 return <div className="page-wrap">
  <div className="page-heading"><div><Text className="eyebrow">CUSTOMER OPERATIONS</Text><Title level={2}>客户运营与高级 CRM</Title><Paragraph type="secondary">统一管理客户生命周期、精准分群与销售 / 客服跟进任务。</Paragraph></div><Space><Button icon={<ReloadOutlined/>} onClick={()=>void refresh()}>刷新</Button><Button icon={<PlusOutlined/>} onClick={()=>{followupForm.resetFields();setFollowupOpen(true)}}>新建跟进</Button><Button type="primary" icon={<PlusOutlined/>} onClick={()=>{segmentForm.resetFields();setSegmentOpen(true)}}>创建客户分群</Button></Space></div>
  <Row gutter={[12,12]}>{stages.map(st=><Col xs={12} md={4} key={st.value}><Card><Statistic title={st.label} value={stageCounts[st.value]||0}/></Card></Col>)}<Col xs={12} md={4}><Card><Statistic title="逾期跟进" value={overview.data?.followups.overdue||0} valueStyle={{color:'#cf1322'}}/></Card></Col><Col xs={12} md={6}><Card><Statistic title="近 30 天有互动客户" value={overview.data?.engagement.recently_contacted_30d||0}/></Card></Col><Col xs={12} md={6}><Card><Statistic title="重复联系客户" value={overview.data?.engagement.repeat_customers||0}/></Card></Col></Row>
  <Alert style={{marginTop:14,marginBottom:14}} showIcon type="info" message="客户分群按保存的筛选条件自动匹配客户；也可以手工加入或移除客户。手工移除的客户即使仍符合条件也不会再出现在分群中。" />
  <Tabs items={[
   {key:'segments',label:'客户分群',children:<Card title={<Space><FilterOutlined/>保存的客户分群</Space>}><Table rowKey="id" loading={segmentsQ.isLoading} dataSource={segments} pagination={{pageSize:8}} columns={[
    {title:'分群名称',dataIndex:'name',render:(v:string,r:Segment)=><Button type="link" onClick={()=>setCustomersOpen(r)}>{v}</Button>},
    {title:'说明',dataIndex:'description',render:(v:string)=><Text type="secondary">{v||'—'}</Text>},
    {title:'客户数量',dataIndex:'customer_count',render:(v:number)=><Tag color="blue">{v}</Tag>},
    {title:'更新于',dataIndex:'updated_at',render:(v:string)=>new Date(v).toLocaleString()},
    {title:'操作',render:(_:unknown,r:Segment)=><Space><Button size="small" icon={<PlusOutlined/>} onClick={()=>{memberForm.resetFields();setMembersOpen(r)}}>添加客户</Button><Button size="small" onClick={()=>setCustomersOpen(r)}>查看客户</Button><Popconfirm title="归档此分群？" description="归档后可在列表中保留记录，不再参与客户匹配。" okText="确认归档" cancelText="取消" onConfirm={()=>deleteSegment.mutate(r.id)}><Button danger size="small" icon={<DeleteOutlined/>}>归档</Button></Popconfirm></Space>}
   ]}/></Card>},
   {key:'followups',label:'客户跟进',children:<Card title="跟进任务"><Table rowKey="id" loading={followupsQ.isLoading} dataSource={followups} pagination={{pageSize:10}} columns={[
    {title:'跟进事项',dataIndex:'title',render:(v:string,r:Followup)=><div><Text strong>{v}</Text><div><Text type="secondary">{r.description}</Text></div></div>},
    {title:'客户',dataIndex:'customer_id',render:(v:string)=><Text copyable={{text:v}}>{v.slice(0,8)}…</Text>},
    {title:'优先级',dataIndex:'priority',render:(v:string)=><Tag color={v==='urgent'?'red':v==='high'?'orange':'default'}>{({low:'低',normal:'普通',high:'高',urgent:'紧急'} as Record<string,string>)[v]||v}</Tag>},
    {title:'截止时间',dataIndex:'due_at',render:(v:string)=>(v?new Date(v).toLocaleString():'未设置')},
    {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='completed'?'success':v==='in_progress'?'processing':v==='cancelled'?'default':'warning'}>{statusLabel[v]||v}</Tag>},
    {title:'操作',render:(_:unknown,r:Followup)=><Space>{r.status==='open'&&<Button size="small" onClick={()=>updateFollowup.mutate({id:r.id,status:'in_progress'})}>开始跟进</Button>}{r.status!=='completed'&&r.status!=='cancelled'&&<Button size="small" type="primary" onClick={()=>updateFollowup.mutate({id:r.id,status:'completed'})}>完成</Button>}</Space>}
   ]}/></Card>},
   {key:'lifecycle',label:'生命周期',children:<Card title="客户生命周期分布"><Table rowKey="stage" pagination={false} dataSource={stages.map(x=>({stage:x.value,label:x.label,count:stageCounts[x.value]||0}))} columns={[{title:'阶段',dataIndex:'label',render:(v:string)=><Tag>{v}</Tag>},{title:'客户数',dataIndex:'count'},{title:'占比',render:(_:unknown,r:{count:number})=>{const total=lifecycle.reduce((a,b)=>a+b.count,0);return total?`${(r.count/total*100).toFixed(1)}%`:'0%'}}]}/></Card>}
  ]}/>
  <Modal title="创建客户分群" open={segmentOpen} onCancel={()=>setSegmentOpen(false)} onOk={()=>segmentForm.submit()} confirmLoading={createSegment.isPending}>
   <Form form={segmentForm} layout="vertical" onFinish={v=>createSegment.mutate(v)}>
    <Form.Item name="name" label="分群名称" rules={[{required:true,max:120}]}><Input placeholder="例如：近期活跃且有邮箱的客户"/></Form.Item>
    <Form.Item name="description" label="说明"><Input.TextArea rows={2}/></Form.Item>
    <Form.Item name="lifecycle_stage" label="客户阶段"><Select allowClear placeholder="不限阶段" options={stages}/></Form.Item>
    <Form.Item name="email_present" label="邮箱情况"><Select allowClear placeholder="不限" options={[{value:true,label:'有邮箱'},{value:false,label:'没有邮箱'}]}/></Form.Item>
    <Form.Item name="tag_id" label="客户标签"><Select allowClear showSearch optionFilterProp="label" placeholder="不限标签" options={tags.map(t=>({value:t.id,label:t.name}))}/></Form.Item>
    <Row gutter={12}><Col span={12}><Form.Item name="created_within_days" label="最近多少天新增"><InputNumber min={0} max={3650} style={{width:'100%'}} placeholder="不限"/></Form.Item></Col><Col span={12}><Form.Item name="inactive_days" label="多少天未联系"><InputNumber min={0} max={3650} style={{width:'100%'}} placeholder="不限"/></Form.Item></Col></Row>
   </Form>
  </Modal>
  <Modal title={<Space>分群客户 · {customersOpen?.name||''}<Button size="small" icon={<PlusOutlined/>} onClick={()=>{if(!customersOpen)return;memberForm.resetFields();setCustomersOpen(null);setMembersOpen(customersOpen)}}>添加客户</Button></Space>} open={!!customersOpen} onCancel={()=>setCustomersOpen(null)} footer={null} width={850}>
   <Table rowKey="id" loading={customersQ.isLoading} dataSource={segmentCustomers} pagination={{pageSize:8}} columns={[{title:'客户',render:(_:unknown,r:Customer)=><div><Text strong>{r.display_name||'未命名客户'}</Text><div><Text type="secondary">{r.email||r.phone||r.id}</Text></div></div>},{title:'生命周期',dataIndex:'lifecycle_stage',render:(v:string)=><Tag>{stages.find(x=>x.value===v)?.label||v}</Tag>},{title:'创建时间',dataIndex:'created_at',render:(v:string)=>new Date(v).toLocaleDateString()},{title:'客户 ID',dataIndex:'id',render:(v:string)=><Text copyable>{v.slice(0,8)}…</Text>},{title:'操作',render:(_:unknown,r:Customer)=><Popconfirm title="从该分群移除此客户？" onConfirm={()=>customersOpen&&removeSegmentCustomer.mutate({id:customersOpen.id,customerID:r.id})}><Button danger size="small" icon={<DeleteOutlined/>}>移除</Button></Popconfirm>}]}/>
  </Modal>
  <Modal title={`添加客户到分群 · ${membersOpen?.name||''}`} open={!!membersOpen} onCancel={()=>setMembersOpen(null)} onOk={()=>memberForm.submit()} confirmLoading={addSegmentCustomers.isPending} okText="加入分群" cancelText="取消" width={620}>
   <Form form={memberForm} layout="vertical" onFinish={v=>membersOpen&&addSegmentCustomers.mutate({id:membersOpen.id,ids:v.customer_ids||[]})}>
    <Form.Item name="customer_ids" label="选择客户" rules={[{required:true,message:'请至少选择一位客户'}]}><Select mode="multiple" showSearch optionFilterProp="label" placeholder="搜索客户姓名、邮箱或电话" options={customerOptions.map(c=>({value:c.id,label:`${c.display_name||'未命名客户'} · ${c.email||c.phone||c.id}`}))}/></Form.Item>
    <Paragraph type="secondary">手工加入的客户会立即出现在该分群中，即使不满足保存的筛选条件。</Paragraph>
   </Form>
  </Modal>
  <Modal title="新建客户跟进" open={followupOpen} onCancel={()=>setFollowupOpen(false)} onOk={()=>followupForm.submit()} confirmLoading={createFollowup.isPending}>
   <Form form={followupForm} layout="vertical" onFinish={v=>createFollowup.mutate(v)}>
    <Form.Item name="customer_id" label="选择客户" rules={[{required:true}]}><Select showSearch optionFilterProp="label" placeholder="搜索客户姓名或邮箱" options={customerOptions.map(c=>({value:c.id,label:`${c.display_name||"未命名客户"} · ${c.email||c.phone||c.id}`}))}/></Form.Item>
    <Form.Item name="title" label="跟进事项" rules={[{required:true,max:180}]}><Input placeholder="例如：回访产品使用情况"/></Form.Item>
    <Form.Item name="description" label="跟进说明"><Input.TextArea rows={3}/></Form.Item>
    <Form.Item name="assigned_user_id" label="负责人"><Select allowClear showSearch optionFilterProp="label" placeholder="选择跟进负责人" options={agents.map(a=>({value:a.id,label:a.display_name||a.email}))}/></Form.Item>
    <Row gutter={12}><Col span={12}><Form.Item name="priority" label="优先级" initialValue="normal"><Select options={[{value:'low',label:'低'},{value:'normal',label:'普通'},{value:'high',label:'高'},{value:'urgent',label:'紧急'}]}/></Form.Item></Col><Col span={12}><Form.Item name="due_at" label="提醒时间"><DatePicker showTime style={{width:'100%'}}/></Form.Item></Col></Row>
   </Form>
  </Modal>
 </div>
}

import { useCallback, useMemo, useState } from 'react'
import { Alert, Button, Card, Col, Descriptions, Drawer, Form, Input, Modal, Row, Select, Space, Statistic, Table, Tag, Typography, App } from 'antd'
import { ReloadOutlined, SafetyCertificateOutlined, SearchOutlined } from '@ant-design/icons'
import { ApiError, request } from '../api/client'

const { Title, Text } = Typography

type Overview = {
  tenants_total:number; tenants_active:number; tenants_suspended:number; tenants_pending:number
  users_total:number; conversations_total:number; conversations_30d:number; customers_total:number
  messages_30d:number; plans_active:number
}
type Tenant = {
  id:string; name:string; slug:string; status:string; plan_code:string; created_at:string
  users_count:number; customers_count:number; conversations_count:number
}
type Plan = {id:string;code:string;name:string;currency:string;price_minor:number;billing_interval:string;is_active:boolean}
type Usage = {tenant_id:string;period_start:string;users:number;customers:number;conversations:number;messages_this_month:number;usage_records:Array<{metric:string;quantity:number;unit:string;recorded_at:string}>}
async function call<T>(key:string,path:string,init:RequestInit={}):Promise<T>{
  const headers=new Headers(init.headers)
  headers.set('X-Platform-Admin-Key',key)
  return request<T>(path,{...init,headers},false)
}
function money(minor:number,currency:string){return new Intl.NumberFormat('zh-CN',{style:'currency',currency}).format(minor/100)}

export default function PlatformPage(){
const { message } = App.useApp()
  const [key,setKey]=useState('')
  const [authorized,setAuthorized]=useState(false)
  const [busy,setBusy]=useState(false)
  const [overview,setOverview]=useState<Overview|null>(null)
  const [tenants,setTenants]=useState<Tenant[]>([])
  const [plans,setPlans]=useState<Plan[]>([])
  const [total,setTotal]=useState(0)
  const [page,setPage]=useState(1)
  const [query,setQuery]=useState('')
  const [status,setStatus]=useState('')
  const [editing,setEditing]=useState<Tenant|null>(null)
  const [usage,setUsage]=useState<Usage|null>(null)
  const [audit,setAudit]=useState<Array<Record<string,unknown>>>([])
  const [form]=Form.useForm()

  const load=useCallback(async(overrides:{page?:number;query?:string;status?:string}={})=>{
    if(!key.trim())return
    const currentPage=overrides.page ?? page
    const currentQuery=overrides.query ?? query
    const currentStatus=overrides.status ?? status
    setBusy(true)
    try{
      const [o,t,p,a]=await Promise.all([
        call<Overview>(key,'/platform/overview'),
        call<{items:Tenant[];pagination:{total:number}}>(key,`/platform/tenants?page=${currentPage}&page_size=20&q=${encodeURIComponent(currentQuery)}&status=${encodeURIComponent(currentStatus)}`),
        call<Plan[]>(key,'/platform/plans'),
        call<Array<Record<string,unknown>>>(key,'/platform/audit?limit=30'),
      ])
      setOverview(o);setTenants(t.items||[]);setTotal(t.pagination?.total||0);setPlans(p||[]);setAudit(a||[]);setAuthorized(true)
    }catch(e){setAuthorized(false);message.error(e instanceof ApiError?e.message:'平台管理验证失败')}
    finally{setBusy(false)}
  },[key,page,query,status,message])

  const save=async(values:{status:string;plan_code:string})=>{
    if(!editing)return
    try{
      await call(key,`/platform/tenants/${editing.id}`,{method:'PATCH',body:JSON.stringify(values)})
      message.success('租户信息已更新');setEditing(null);await load()
    }catch(e){message.error(e instanceof ApiError?e.message:'更新失败')}
  }
  const showUsage=useCallback(async(row:Tenant)=>{
    try{setUsage(await call<Usage>(key,`/platform/tenants/${row.id}/usage`))}
    catch(e){message.error(e instanceof ApiError?e.message:'用量读取失败')}
  },[key,message])
  const columns=useMemo(()=>[
    {title:'工作空间',dataIndex:'name',render:(v:string,row:Tenant)=><Space direction="vertical" size={0}><Text strong>{v}</Text><Text type="secondary" style={{fontSize:12}}>{row.slug}</Text></Space>},
    {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='active'?'success':v==='suspended'?'error':'warning'}>{({active:'正常',suspended:'已暂停',pending:'待启用'} as Record<string,string>)[v]||v}</Tag>},
    {title:'套餐',dataIndex:'plan_code'},
    {title:'成员',dataIndex:'users_count'},
    {title:'客户',dataIndex:'customers_count'},
    {title:'会话',dataIndex:'conversations_count'},
    {title:'创建时间',dataIndex:'created_at',render:(v:string)=>new Date(v).toLocaleDateString()},
    {title:'操作',render:(_:unknown,row:Tenant)=><Space><Button size="small" onClick={()=>showUsage(row)}>用量</Button><Button size="small" type="primary" ghost onClick={()=>{setEditing(row);form.setFieldsValue({status:row.status,plan_code:row.plan_code})}}>管理</Button></Space>},
  ],[form,showUsage])

  if(!authorized)return <div style={{padding:24,maxWidth:680,margin:'40px auto'}}><Card>
    <Space direction="vertical" size={16} style={{width:'100%'}}>
      <SafetyCertificateOutlined style={{fontSize:34,color:'#635bdb'}}/>
      <Title level={3} style={{margin:0}}>SaaS 平台管理控制台</Title>
      <Text type="secondary">此控制台使用独立的平台管理员密钥，不使用租户管理员权限。密钥仅保存在当前页面内存中，刷新后需要重新输入。</Text>
      <Alert type="warning" showIcon message="请仅在受信任的管理设备和 HTTPS 环境中使用。不要将平台密钥分享给租户用户。" />
      <Input.Password value={key} onChange={e=>setKey(e.target.value)} placeholder="输入 PLATFORM_ADMIN_API_KEY" onPressEnter={()=>void load()}/>
      <Button type="primary" block loading={busy} onClick={()=>void load()}>验证并进入平台控制台</Button>
    </Space>
  </Card></div>

  return <div style={{padding:24}}>
    <Space align="center" style={{width:'100%',justifyContent:'space-between',marginBottom:20}}>
      <div><Title level={3} style={{margin:0}}>SaaS 平台运营</Title><Text type="secondary">全局租户、套餐、资源用量与平台审计</Text></div>
      <Space><Button onClick={()=>{setAuthorized(false);setKey('');setOverview(null)}}>退出平台管理</Button><Button icon={<ReloadOutlined/>} loading={busy} onClick={()=>void load()}>刷新</Button></Space>
    </Space>
    {overview&&<Row gutter={[12,12]} style={{marginBottom:20}}>
      {[
        ['租户总数',overview.tenants_total],['正常租户',overview.tenants_active],['暂停租户',overview.tenants_suspended],['活跃成员',overview.users_total],
        ['客户总量',overview.customers_total],['会话总量',overview.conversations_total],['近30天会话',overview.conversations_30d],['近30天消息',overview.messages_30d],
      ].map(([label,value])=><Col xs={12} sm={8} lg={6} key={String(label)}><Card><Statistic title={label} value={value as number}/></Card></Col>)}
    </Row>}
    <Card title="租户管理" style={{marginBottom:20}}>
      <Space wrap style={{marginBottom:16}}>
        <Input allowClear value={query} onChange={e=>{setQuery(e.target.value);setPage(1)}} placeholder="搜索工作空间名称或标识" prefix={<SearchOutlined/>} style={{width:280}}/>
        <Select value={status} onChange={v=>{setStatus(v);setPage(1);void load({status:v,page:1})}} style={{width:140}} options={[{value:'',label:'全部状态'},{value:'active',label:'正常'},{value:'suspended',label:'已暂停'},{value:'pending',label:'待启用'}]}/>
        <Button onClick={()=>void load({page:1})}>查询</Button>
      </Space>
      <Table rowKey="id" size="middle" loading={busy} dataSource={tenants} columns={columns} pagination={{current:page,pageSize:20,total,onChange:(nextPage)=>{setPage(nextPage);void load({page:nextPage})},showSizeChanger:false}} scroll={{x:950}}/>
    </Card>
    <Row gutter={[16,16]}>
      <Col xs={24} xl={12}><Card title="可用套餐">
        <Table rowKey="code" size="small" pagination={false} dataSource={plans} columns={[
          {title:'套餐',dataIndex:'name',render:(v:string,row:Plan)=><Space direction="vertical" size={0}><Text strong>{v}</Text><Text type="secondary">{row.code}</Text></Space>},
          {title:'价格',render:(_:unknown,row:Plan)=>money(row.price_minor,row.currency)},
          {title:'周期',dataIndex:'billing_interval',render:(v:string)=>v==='year'?'年':'月'},
          {title:'状态',dataIndex:'is_active',render:(v:boolean)=><Tag color={v?'success':'default'}>{v?'启用':'停用'}</Tag>},
        ]}/>
      </Card></Col>
      <Col xs={24} xl={12}><Card title="平台审计日志">
        <Table rowKey="id" size="small" pagination={{pageSize:5}} dataSource={audit} columns={[
          {title:'操作',dataIndex:'action'}, {title:'资源',dataIndex:'resource_type'},
          {title:'时间',dataIndex:'created_at',render:(v:string)=>v?new Date(v).toLocaleString():'—'},
        ]}/>
      </Card></Col>
    </Row>
    <Modal title={`管理租户：${editing?.name||''}`} open={!!editing} onCancel={()=>setEditing(null)} onOk={()=>form.submit()}>
      <Form form={form} layout="vertical" onFinish={save}>
        <Form.Item name="status" label="租户状态" rules={[{required:true}]}><Select options={[{value:'active',label:'正常'},{value:'suspended',label:'暂停服务'},{value:'pending',label:'待启用'}]}/></Form.Item>
        <Form.Item name="plan_code" label="套餐" rules={[{required:true}]}><Select options={plans.filter(p=>p.is_active).map(p=>({value:p.code,label:`${p.name} (${p.code})`}))}/></Form.Item>
      </Form>
    </Modal>
    <Drawer title="租户资源用量" open={!!usage} onClose={()=>setUsage(null)} width={520}>
      {usage&&<><Descriptions column={1} bordered size="small">
        <Descriptions.Item label="成员">{usage.users}</Descriptions.Item><Descriptions.Item label="客户">{usage.customers}</Descriptions.Item>
        <Descriptions.Item label="会话">{usage.conversations}</Descriptions.Item><Descriptions.Item label="本月消息">{usage.messages_this_month}</Descriptions.Item>
      </Descriptions><Title level={5} style={{marginTop:20}}>本月计量记录</Title>
      <Table rowKey={(r)=>`${r.metric}-${r.recorded_at}`} size="small" pagination={{pageSize:8}} dataSource={usage.usage_records||[]} columns={[
        {title:'指标',dataIndex:'metric'},{title:'数量',dataIndex:'quantity'},{title:'单位',dataIndex:'unit'},
      ]}/></>}
    </Drawer>
  </div>
}

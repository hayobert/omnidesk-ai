import { useState } from 'react'
import { Alert, Button, Card, Col, DatePicker, Descriptions, Divider, Drawer, Form, Input, Modal, Popconfirm, Row, Select, Space, Statistic, Table, Tag, Tabs, Typography, App } from 'antd'
import { DeleteOutlined, PlusOutlined, ReloadOutlined, SendOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'
import RichTextEditor from '../components/RichTextEditor'

const {Title,Text,Paragraph}=Typography
type Segment={id:string;name:string}
type Template={id:string;name:string;category:string;subject:string;body_text:string;body_html:string;channel?:string;provider_id?:string|null}
type Campaign={id:string;name:string;subject:string;status:string;total:number;sent:number;failed:number;opened:number;clicked:number;created_at:string;segment_id?:string|null;channel?:string;provider_id?:string|null;scheduled_at?:string|null;started_at?:string|null;completed_at?:string|null;body_text?:string;body_html?:string}
type Provider={id:string;channel:string;provider:string;display_name:string;enabled:boolean;is_default?:boolean;created_at:string;updated_at:string}
type ProviderDetail={id:string;channel:string;provider:string;display_name:string;enabled:boolean;is_default?:boolean;host:string;port:string;user:string;password_set:boolean;from:string;access_key?:string;secret_set?:boolean;sms_from?:string;template_code?:string;region?:string;app_id?:string;endpoint?:string;created_at:string;updated_at:string}
type DefaultProvider={host:string;port:string;user:string;password_set:boolean;from:string;active:boolean;provider_id?:string|null;provider_name?:string}
type CampaignStats={queued:number;sent:number;failed:number;opened:number;clicked:number;suppressed:number}
type Recipient={id:string;email?:string;phone?:string;status:string;attempt_count:number;error_message:string;queued_at?:string|null;sent_at?:string|null;opened_at?:string|null;clicked_at?:string|null}
const labels:Record<string,string>={draft:'草稿',ready:'待发送',sending:'发送中',completed:'已完成',paused:'已暂停',failed:'失败',scheduled:'定时发送',cancelled:'已取消'}
export default function MarketingPage(){
const { message } = App.useApp()
 const qc=useQueryClient(),[open,setOpen]=useState(false),[templateOpen,setTemplateOpen]=useState(false),[scheduleId,setScheduleId]=useState<string|null>(null),[scheduleForm]=Form.useForm(),[editingTemplate,setEditingTemplate]=useState<Template|null>(null),[detail,setDetail]=useState<Campaign|null>(null),[providerDetailId,setProviderDetailId]=useState<string|null>(null),[editingProviderId,setEditingProviderId]=useState<string|null>(null),[providerEditOpen,setProviderEditOpen]=useState(false),[form]=Form.useForm(),[templateForm]=Form.useForm(),[providerForm]=Form.useForm()
 const campaignsQ=useQuery({queryKey:['marketing-campaigns'],queryFn:()=>api.get<unknown>('/marketing/campaigns')})
 const segmentsQ=useQuery({queryKey:['crm-segments'],queryFn:()=>api.get<unknown>('/crm/segments')})
 const templatesQ=useQuery({queryKey:['marketing-templates'],queryFn:()=>api.get<unknown>('/marketing/templates')})
 const providersQ=useQuery({queryKey:['marketing-providers'],queryFn:()=>api.get<unknown>('/marketing/providers')})
 const providerDetailQ=useQuery({queryKey:['marketing-provider-detail',providerDetailId],queryFn:()=>api.get<unknown>(`/marketing/providers/${providerDetailId!}`) as Promise<ProviderDetail>,enabled:!!providerDetailId})
 const defaultProviderQ=useQuery({queryKey:['marketing-provider-default'],queryFn:()=>api.get<unknown>('/marketing/providers/default') as Promise<DefaultProvider>})
 const detailStatsQ=useQuery({queryKey:['marketing-campaign-stats',detail?.id],queryFn:()=>api.get<unknown>(`/marketing/campaigns/${detail!.id}/stats`) as Promise<CampaignStats>,enabled:!!detail})
 const detailRecipientsQ=useQuery({queryKey:['marketing-campaign-recipients',detail?.id],queryFn:()=>api.get<unknown>(`/marketing/campaigns/${detail!.id}/recipients`) as Promise<Recipient[]>,enabled:!!detail})
 const campaigns=unwrapItems<Campaign>(campaignsQ.data),segments=unwrapItems<Segment>(segmentsQ.data),templates=unwrapItems<Template>(templatesQ.data),providers=unwrapItems<Provider>(providersQ.data)
 const campaignChannel=Form.useWatch('channel',form),templateChannel=Form.useWatch('channel',templateForm),providerChannel=Form.useWatch('channel',providerForm),providerProvider=Form.useWatch('provider',providerForm)
 const channelLabel=(c?:string)=>c==='sms'?'短信':c==='email'?'邮件':c||'邮件'
 const providerOptions=(c?:string)=>{const opts=providers.filter(p=>p.channel===(c||'email')).map(p=>({value:p.id,label:`${p.display_name}${p.is_default?'（默认）':''}`}));return c==='sms'?opts:[{value:'',label:'默认配置（环境变量 SMTP_*）'},...opts]}
 const providerLabel=(id?:string|null,c?:string)=>{if(!id)return c==='sms'?'短信默认渠道':defaultProviderQ.data?.provider_name?`默认 · ${defaultProviderQ.data.provider_name}`:'默认配置（环境变量）';return providers.find(p=>p.id===id)?.display_name||'渠道已删除'}
 const refresh=()=>qc.invalidateQueries({queryKey:['marketing-campaigns']})
 const refreshTemplates=()=>qc.invalidateQueries({queryKey:['marketing-templates']})
 const create=useMutation({mutationFn:(v:Record<string,unknown>)=>api.post('/marketing/campaigns',v),onSuccess:async()=>{message.success('营销活动已创建');setOpen(false);form.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建失败')})
 const prepare=useMutation({mutationFn:(id:string)=>api.post(`/marketing/campaigns/${id}/prepare`),onSuccess:async(r:unknown)=>{message.success(`受众已准备：${(r as {queued?:number})?.queued??0} 位客户`);await refresh()},onError:e=>message.error(e instanceof Error?e.message:'受众准备失败')})
 const send=useMutation({mutationFn:(id:string)=>api.post(`/marketing/campaigns/${id}/send`),onSuccess:async(r:unknown)=>{const x=r as {sent?:number;failed?:number;remaining?:number};const text=`本批发送 ${x.sent||0}，失败 ${x.failed||0}，剩余 ${x.remaining||0}`;if(x.failed){message.warning(text)}else{message.success(text)}await refresh();await qc.invalidateQueries({queryKey:['marketing-campaign-stats']});await qc.invalidateQueries({queryKey:['marketing-campaign-recipients']})},onError:e=>message.error(e instanceof Error?e.message:'发送失败')})
 const totalSent=campaigns.reduce((n,c)=>n+c.sent,0),totalOpened=campaigns.filter(c=>c.channel!=='sms').reduce((n,c)=>n+c.opened,0)
 const saveTemplate=useMutation({mutationFn:(v:Record<string,unknown>)=>editingTemplate?api.put(`/marketing/templates/${editingTemplate.id}`,v):api.post('/marketing/templates',v),onSuccess:async()=>{message.success('模板已保存');setTemplateOpen(false);setEditingTemplate(null);templateForm.resetFields();await refreshTemplates()},onError:e=>message.error(e instanceof Error?e.message:'模板保存失败')})
 const deleteTemplate=useMutation({mutationFn:(id:string)=>api.delete(`/marketing/templates/${id}`),onSuccess:refreshTemplates,onError:e=>message.error(e instanceof Error?e.message:'删除失败')})
 const schedule=useMutation({mutationFn:(v:{id:string;scheduled_at:string})=>api.post(`/marketing/campaigns/${v.id}/schedule`,{scheduled_at:v.scheduled_at}),onSuccess:async()=>{message.success('营销活动已加入定时发送');setScheduleId(null);await refresh()},onError:e=>message.error(e instanceof Error?e.message:'定时设置失败')})
 const pause=useMutation({mutationFn:(id:string)=>api.post(`/marketing/campaigns/${id}/pause`),onSuccess:refresh,onError:e=>message.error(e instanceof Error?e.message:'暂停失败')})
 const saveProvider=useMutation({mutationFn:(v:Record<string,unknown>)=>editingProviderId?api.patch(`/marketing/providers/${editingProviderId}`,v):api.post('/marketing/providers',v),onSuccess:async()=>{message.success(editingProviderId?'渠道已更新':'渠道已保存，可在列表设为默认');setProviderEditOpen(false);setEditingProviderId(null);providerForm.resetFields();await qc.invalidateQueries({queryKey:['marketing-providers']});await qc.invalidateQueries({queryKey:['marketing-provider-detail']});await qc.invalidateQueries({queryKey:['marketing-provider-default']})},onError:e=>message.error(e instanceof Error?e.message:'服务商保存失败')})
 const setDefaultProvider=useMutation({mutationFn:(v:{id:string;isDefault:boolean})=>api.patch(`/marketing/providers/${v.id}/default`,{default:v.isDefault}),onSuccess:async()=>{message.success('默认渠道已更新');await qc.invalidateQueries({queryKey:['marketing-providers']});await qc.invalidateQueries({queryKey:['marketing-provider-default']});await qc.invalidateQueries({queryKey:['marketing-provider-detail']})},onError:e=>message.error(e instanceof Error?e.message:'默认渠道更新失败')})
 const clearDefaultProvider=useMutation({mutationFn:()=>api.delete('/marketing/providers/default'),onSuccess:async()=>{message.success('已恢复环境变量为默认');await qc.invalidateQueries({queryKey:['marketing-providers']});await qc.invalidateQueries({queryKey:['marketing-provider-default']});await qc.invalidateQueries({queryKey:['marketing-provider-detail']})},onError:e=>message.error(e instanceof Error?e.message:'恢复默认失败')})
 const deleteProvider=useMutation({mutationFn:(id:string)=>api.delete(`/marketing/providers/${id}`),onSuccess:async()=>{message.success('渠道配置已删除');setProviderDetailId(null);await qc.invalidateQueries({queryKey:['marketing-providers']});await qc.invalidateQueries({queryKey:['marketing-provider-default']})},onError:e=>message.error(e instanceof Error?e.message:'删除失败')})

 const resume=useMutation({mutationFn:(id:string)=>api.post(`/marketing/campaigns/${id}/resume`),onSuccess:refresh,onError:e=>message.error(e instanceof Error?e.message:'恢复失败')})

 const applyTemplate=(t:Template)=>{form.setFieldsValue({template_id:t.id,channel:t.channel||'email',subject:t.subject,body_html:t.body_html,body_text:t.body_text,provider_id:t.provider_id||''})}
 const openProviderCreate=()=>{setEditingProviderId(null);providerForm.resetFields();setProviderEditOpen(true)}
 const submitProvider=(v:Record<string,unknown>)=>{
  const {display_name,channel,provider,...rest}=v
  const keys=channel==='sms'?['access_key_id','access_key_secret','sign_name','template_code','app_id','region','endpoint','sender']:['host','port','user','password','from']
  const config:Record<string,unknown>={}
  for(const k of keys)config[k]=rest[k]??''
  saveProvider.mutate({display_name,channel,provider,config})
 }
 const openProviderEdit=async(id:string)=>{try{const d=await api.get<unknown>(`/marketing/providers/${id}`) as ProviderDetail;setEditingProviderId(id);const v:Record<string,unknown>={display_name:d.display_name,channel:d.channel,provider:d.provider};if(d.channel==='email'){Object.assign(v,{host:d.host,port:d.port,user:d.user,from:d.from,password:''})}else{Object.assign(v,{access_key_id:d.access_key,access_key_secret:'',sign_name:d.sms_from,template_code:d.template_code,app_id:d.app_id||'',region:d.region,endpoint:d.endpoint,sender:d.sms_from})}providerForm.setFieldsValue(v);setProviderDetailId(null);setProviderEditOpen(true)}catch(e){message.error(e instanceof Error?e.message:'加载渠道详情失败')}}

 return <div className="page-wrap">
  <div className="page-heading"><div><Text className="eyebrow">MARKETING & ENGAGEMENT</Text><Title level={2}>营销活动</Title><Paragraph type="secondary">基于 CRM 客户分群创建邮件 / 短信营销活动，管理发送队列并查看触达效果。</Paragraph></div><Space><Button icon={<ReloadOutlined/>} onClick={()=>void refresh()}>刷新</Button><Button type="primary" icon={<PlusOutlined/>} onClick={()=>{form.resetFields();setOpen(true)}}>创建活动</Button></Space></div>
  <Alert showIcon type="info" message="邮件按邮箱地址发送、短信按手机号发送；活动未指定渠道时使用默认渠道（环境变量或已设为默认的 SMTP 渠道）。邮件退订仍然生效。" style={{marginBottom:16}}/>
  <Row gutter={[12,12]}><Col xs={12} md={8}><Card><Statistic title="活动数量" value={campaigns.length}/></Card></Col><Col xs={12} md={8}><Card><Statistic title="累计发送成功" value={totalSent}/></Card></Col>{(!campaigns.length||campaigns.some(c=>c.channel!=='sms'))&&<Col xs={12} md={8}><Card><Statistic title="累计打开" value={totalOpened} suffix={totalSent?`/ ${totalSent}`:''}/></Card></Col>}</Row>
  <Tabs style={{marginTop:16}} items={[
   {key:'campaigns',label:'营销活动',children:<Card title="活动列表"><Table rowKey="id" loading={campaignsQ.isLoading} dataSource={campaigns} pagination={{pageSize:10}} columns={[
   {title:'活动名称',dataIndex:'name',render:(v:string,r:Campaign)=><div><Text strong>{v}</Text><div><Text type="secondary">{r.subject}</Text></div></div>},
   {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='completed'?'success':v==='sending'?'processing':v==='failed'?'error':'default'}>{labels[v]||v}</Tag>},
   {title:'渠道类型',dataIndex:'channel',render:(v:string)=>channelLabel(v)},
   {title:'发送渠道',render:(_:unknown,r:Campaign)=>providerLabel(r.provider_id,r.channel)},
   {title:'目标人数',dataIndex:'total'}, {title:'成功',dataIndex:'sent'}, {title:'失败',dataIndex:'failed'}, {title:'打开',dataIndex:'opened',render:(v:number,r:Campaign)=>r.channel==='sms'?'—':v}, {title:'点击',dataIndex:'clicked',render:(v:number,r:Campaign)=>r.channel==='sms'?'—':v},
   {title:'操作',render:(_:unknown,r:Campaign)=><Space wrap><Button size="small" onClick={()=>setDetail(r)}>详情</Button>{r.status==='draft'&&<Button size="small" onClick={()=>prepare.mutate(r.id)} loading={prepare.isPending}>生成受众</Button>}{['ready','paused'].includes(r.status)&&<Button size="small" onClick={()=>{setScheduleId(r.id);scheduleForm.resetFields()}}>定时发送</Button>}{['ready','sending','scheduled'].includes(r.status)&&<Button size="small" onClick={()=>pause.mutate(r.id)} loading={pause.isPending}>暂停</Button>}{r.status==='paused'&&<Button size="small" onClick={()=>resume.mutate(r.id)} loading={resume.isPending}>恢复</Button>}{['ready','sending','paused'].includes(r.status)&&<Button size="small" type="primary" icon={<SendOutlined/>} onClick={()=>send.mutate(r.id)} loading={send.isPending}>立即发送下一批</Button>}</Space>}
  ]}/></Card>},
   {key:'templates',label:'营销模板',children:<Card title="模板管理" extra={<Button type="primary" icon={<PlusOutlined/>} onClick={()=>{setEditingTemplate(null);templateForm.resetFields();setTemplateOpen(true)}}>新建模板</Button>}>
    <Table rowKey="id" loading={templatesQ.isLoading} dataSource={templates} pagination={{pageSize:8}} columns={[
     {title:'模板名称',dataIndex:'name'}, {title:'分类',dataIndex:'category'}, {title:'标题',dataIndex:'subject'},
     {title:'渠道类型',dataIndex:'channel',render:(v:string)=>channelLabel(v)},
     {title:'发送渠道',render:(_:unknown,t:Template)=>providerLabel(t.provider_id,t.channel)},
     {title:'操作',render:(_:unknown,t:Template)=><Space><Button size="small" onClick={()=>{setEditingTemplate(t);templateForm.setFieldsValue({...t,channel:t.channel||'email'});setTemplateOpen(true)}}>编辑</Button><Popconfirm title="删除此模板？" description="删除后不可恢复。" okText="确认删除" cancelText="取消" onConfirm={()=>deleteTemplate.mutate(t.id)}><Button danger size="small" icon={<DeleteOutlined/>} loading={deleteTemplate.isPending}>删除</Button></Popconfirm><Button size="small" onClick={()=>{applyTemplate(t);form.setFieldsValue({name:t.name});setOpen(true)}}>用于新活动</Button></Space>}
    ]}/>
   </Card>},
   {key:'providers',label:'渠道配置',children:<Card title="发信渠道配置" extra={<Space><Text type="secondary">设为默认的渠道在未指定时生效；其他渠道由活动 / 模板选择</Text><Button size="small" icon={<PlusOutlined/>} onClick={openProviderCreate}>新建配置</Button></Space>}>
    <Card size="small" title="默认发送配置" extra={defaultProviderQ.data?.active?<Tag color="green">环境变量为默认</Tag>:<Space><Tag color="blue">默认 · {defaultProviderQ.data?.provider_name||'渠道'}</Tag><Button size="small" loading={clearDefaultProvider.isPending} onClick={()=>clearDefaultProvider.mutate()}>恢复环境变量</Button></Space>} style={{marginBottom:16}}>
     <Descriptions size="small" column={{xs:1,md:3}}>
      <Descriptions.Item label="SMTP 主机">{defaultProviderQ.data?.host||'—'}</Descriptions.Item>
      <Descriptions.Item label="端口">{defaultProviderQ.data?.port||'—'}</Descriptions.Item>
      <Descriptions.Item label="用户名">{defaultProviderQ.data?.user||'—'}</Descriptions.Item>
      <Descriptions.Item label="密码 / 授权码">{defaultProviderQ.data?.password_set?<Tag color="green">已配置，不回显</Tag>:<Text type="secondary">未配置</Text>}</Descriptions.Item>
      <Descriptions.Item label="发件人">{defaultProviderQ.data?.from||'—'}</Descriptions.Item>
     </Descriptions>
    </Card>
    <Alert style={{marginTop:0}} type="info" showIcon message={defaultProviderQ.data?.provider_name?`当前默认渠道「${defaultProviderQ.data.provider_name}」；其他渠道可在活动 / 模板中指定，未指定时走默认。`:'当前默认使用部署环境变量 SMTP_*；可在列表把某个渠道设为默认，活动 / 模板也可直接指定渠道。'} />
    <Table style={{marginTop:16}} rowKey="id" size="small" pagination={false} loading={providersQ.isLoading} dataSource={providers} columns={[
     {title:'配置名称',dataIndex:'display_name'},
     {title:'渠道类型',dataIndex:'channel',render:(v:string)=>v==='email'?'邮件':v||'—'},
     {title:'服务商',dataIndex:'provider',render:(v:string)=>v||'—'},
     {title:'默认',render:(_:unknown,r:Provider)=>r.channel==='email'?(r.is_default?<Tag color="blue">默认渠道</Tag>:<Text type="secondary">可选</Text>):<Tag>短信渠道</Tag>},
     {title:'更新时间',dataIndex:'updated_at',render:(v:string)=>v?new Date(v).toLocaleString():'—'},
     {title:'操作',render:(_:unknown,r:Provider)=><Space wrap>
      <Button size="small" type="link" onClick={()=>setProviderDetailId(r.id)}>详情</Button>
      <Button size="small" type="link" onClick={()=>void openProviderEdit(r.id)}>编辑</Button>
      {r.channel==='email'&&<Button size="small" type="link" loading={setDefaultProvider.isPending} onClick={()=>setDefaultProvider.mutate({id:r.id,isDefault:!r.is_default})}>{r.is_default?'取消默认':'设为默认'}</Button>}
      <Popconfirm title="删除此渠道配置？" description="删除后不可恢复；活动若指定该渠道将回退到默认配置。" okText="确认删除" cancelText="取消" onConfirm={()=>deleteProvider.mutate(r.id)}><Button size="small" type="link" danger loading={deleteProvider.isPending}>删除</Button></Popconfirm>
     </Space>}
    ]}/>
   </Card>}
  ]}/>
  <Modal title="创建营销活动" open={open} onCancel={()=>setOpen(false)} onOk={()=>form.submit()} confirmLoading={create.isPending} width={700}>
   <Form form={form} layout="vertical" onFinish={v=>{const payload={...v};delete payload.template_id;if(payload.channel==='sms')delete payload.body_html;create.mutate(payload)}}>
    <Form.Item name="name" label="活动名称" rules={[{required:true,max:160}]}><Input placeholder="例如：11月客户产品更新通知"/></Form.Item>
    <Form.Item name="template_id" label="使用营销模板"><Select allowClear placeholder="可选，选择后自动带入标题和正文" options={templates.map(t=>({value:t.id,label:t.name}))} onChange={(id:string|undefined)=>{const t=templates.find(x=>x.id===id);if(t)applyTemplate(t)}}/></Form.Item>
    <Form.Item name="channel" label="发送渠道" initialValue="email"><Select options={[{value:'email',label:'邮件'},{value:'sms',label:'短信'}]} onChange={()=>form.setFieldValue('provider_id',undefined)}/></Form.Item>
    <Form.Item name="subject" label={campaignChannel==='sms'?'活动标题（仅内部标识）':'邮件主题'} rules={[{required:true,max:240}]}><Input placeholder={campaignChannel==='sms'?'短信正文请填写在下方「短信内容」中':'客户收到的邮件主题'}/></Form.Item>
    <Form.Item name="provider_id" label="发送渠道（provider_id）" extra={campaignChannel==='sms'?'选择后该活动始终使用此短信渠道；留空则按短信渠道配置发送。':'选择后该活动始终使用此 SMTP 渠道；留空则使用默认配置。'}><Select allowClear style={{width:'100%'}} options={providerOptions(campaignChannel)} placeholder={campaignChannel==='sms'?'请选择短信渠道':'默认配置（环境变量 SMTP_*）'}/></Form.Item>
    <Form.Item name="segment_id" label="目标客户分群"><Select allowClear placeholder="不选则面向所有符合条件的客户" options={segments.map(s=>({value:s.id,label:s.name}))}/></Form.Item>
    {campaignChannel!=='sms'?<>
     <Form.Item name="body_html" label="邮件正文（富文本）" extra="支持标题、加粗、斜体、列表和链接；纯文本正文会自动生成。选择模板后会带入模板正文。"><RichTextEditor onTextChange={text=>form.setFieldValue('body_text',text)}/></Form.Item>
     <Form.Item name="body_text" hidden><Input.TextArea/></Form.Item>
    </>:<Form.Item name="body_text" label="短信内容"><Input.TextArea rows={6} maxLength={100000} placeholder="填写短信内容；短信按手机号发送。"/></Form.Item>}
   </Form>
  </Modal>
  <Modal title={editingProviderId?'编辑渠道配置':'新建渠道配置'} open={providerEditOpen} onCancel={()=>{setProviderEditOpen(false);setEditingProviderId(null);providerForm.resetFields()}} onOk={()=>providerForm.submit()} confirmLoading={saveProvider.isPending} width={720}>
   <Form form={providerForm} layout="vertical" initialValues={{channel:'email',provider:'smtp'}} onFinish={submitProvider}>
    <Form.Item name="display_name" label="配置名称" rules={[{required:true,message:'请填写配置名称'}]}><Input placeholder="例如 QQ 邮箱生产账号"/></Form.Item>
    <Row gutter={12}>
     <Col span={12}><Form.Item name="channel" label="渠道类型" rules={[{required:true,message:'请选择渠道类型'}]}><Select disabled={!!editingProviderId} options={[{value:'email',label:'邮件（SMTP）'},{value:'sms',label:'短信'}]} onChange={(v:string)=>providerForm.setFieldValue('provider',v==='email'?'smtp':'aliyun')}/></Form.Item></Col>
     <Col span={12}><Form.Item name="provider" label="服务商" rules={[{required:true,message:'请选择服务商'}]}><Select options={providerChannel==='sms'?[{value:'aliyun',label:'阿里云短信'},{value:'tencent',label:'腾讯云短信'},{value:'twilio',label:'Twilio'},{value:'custom',label:'自定义 HTTP 网关'}]:[{value:'smtp',label:'SMTP'}]}/></Form.Item></Col>
    </Row>
    {providerChannel==='sms'?<>
     <Row gutter={12}>
      <Col span={12}><Form.Item name="access_key_id" label="Access Key ID" rules={[{required:!editingProviderId,message:'请填写 Access Key ID'}]}><Input placeholder="服务商密钥 ID"/></Form.Item></Col>
      <Col span={12}><Form.Item name="access_key_secret" label="Access Key Secret" rules={[{required:!editingProviderId,message:'请填写 Access Key Secret'}]}><Input.Password placeholder="留空表示保持原密钥"/></Form.Item></Col>
     </Row>
     <Row gutter={12}>
      <Col span={12}><Form.Item name="sign_name" label="短信签名"><Input placeholder="阿里云 / 腾讯云签名"/></Form.Item></Col>
      <Col span={12}><Form.Item name="template_code" label="模板 CODE"><Input placeholder="短信模板编号"/></Form.Item></Col>
     </Row>
     {providerProvider==='tencent'&&<Form.Item name="app_id" label="SmsSdkAppId"><Input placeholder="腾讯云 SmsSdkAppId"/></Form.Item>}
     <Row gutter={12}>
      <Col span={12}><Form.Item name="sender" label="发送号码"><Input placeholder="Twilio 号码；留空则使用短信签名"/></Form.Item></Col>
      <Col span={12}><Form.Item name="region" label="地域"><Input placeholder="可选，例如 cn-hangzhou"/></Form.Item></Col>
     </Row>
     <Form.Item name="endpoint" label="接口地址" extra="自定义 HTTP 网关时必填"><Input placeholder="可选，自定义短信网关地址"/></Form.Item>
     <Alert type="info" showIcon message="短信活动按手机号发送；密钥加密存储、界面不回显，编辑时留空表示沿用原密钥。"/>
    </>:<>
     <Row gutter={12}><Col span={8}><Form.Item name="host" label="SMTP 主机" rules={[{required:true,message:'请填写 SMTP 主机'}]}><Input placeholder="smtp.qq.com"/></Form.Item></Col><Col span={8}><Form.Item name="port" label="端口" rules={[{required:true,message:'请填写端口'}]}><Input placeholder="587"/></Form.Item></Col><Col span={8}><Form.Item name="from" label="发件人" rules={[{required:true,message:'请填写发件人'}]}><Input placeholder="OmniDesk <963608700@qq.com>"/></Form.Item></Col></Row>
     <Row gutter={12}><Col span={12}><Form.Item name="user" label="SMTP 用户名"><Input placeholder="一般为邮箱地址，留空表示匿名发送"/></Form.Item></Col><Col span={12}><Form.Item name="password" label="SMTP 密码 / 授权码"><Input.Password placeholder="留空表示保持原密码 / 授权码"/></Form.Item></Col></Row>
     <Alert type="info" showIcon message="保存后可在列表设为默认，也可被活动 / 模板直接选择；活动未指定时走默认渠道。凭据加密存储、界面不回显。"/>
    </>}
   </Form>
  </Modal>
  <Modal title="设置定时发送" open={!!scheduleId} onCancel={()=>setScheduleId(null)} onOk={()=>scheduleForm.submit()} confirmLoading={schedule.isPending}>
   <Form form={scheduleForm} layout="vertical" onFinish={v=>schedule.mutate({id:scheduleId!,scheduled_at:v.scheduled_at.toISOString()})}>
    <Form.Item name="scheduled_at" label="发送时间" rules={[{required:true,message:'请选择发送时间'}]}><DatePicker showTime style={{width:'100%'}} disabledDate={d=>d && d.valueOf()<Date.now()}/></Form.Item>
   </Form>
  </Modal>
  <Modal title={editingTemplate?'编辑模板':'新建模板'} open={templateOpen} onCancel={()=>setTemplateOpen(false)} onOk={()=>templateForm.submit()} confirmLoading={saveTemplate.isPending} width={700}>
   <Form form={templateForm} layout="vertical" onFinish={v=>saveTemplate.mutate(v)}>
    <Form.Item name="name" label="模板名称" rules={[{required:true,max:160}]}><Input/></Form.Item>
    <Form.Item name="category" label="分类"><Select options={[{value:'general',label:'通用'},{value:'announcement',label:'公告'},{value:'promotion',label:'促销'},{value:'onboarding',label:'新客户引导'},{value:'retention',label:'客户维护'}]}/></Form.Item>
    <Form.Item name="channel" label="发送渠道" initialValue="email"><Select options={[{value:'email',label:'邮件'},{value:'sms',label:'短信'}]} onChange={()=>templateForm.setFieldValue('provider_id',undefined)}/></Form.Item>
    <Form.Item name="provider_id" label="发送渠道（provider_id）" extra="模板保存渠道选择；用模板创建活动时会带入。"><Select allowClear style={{width:'100%'}} options={providerOptions(templateChannel)} placeholder={templateChannel==='sms'?'请选择短信渠道':'默认配置（环境变量 SMTP_*）'}/></Form.Item>
    <Form.Item name="subject" label={templateChannel==='sms'?'标题（内部标识）':'邮件主题'}><Input placeholder={templateChannel==='sms'?'短信正文请填写在下方「短信内容」中':undefined}/></Form.Item>
    {templateChannel!=='sms'?<>
     <Form.Item name="body_html" label="邮件正文（富文本）" extra="支持标题、加粗、斜体、列表和链接；纯文本正文会自动生成。"><RichTextEditor onTextChange={text=>templateForm.setFieldValue('body_text',text)}/></Form.Item>
     <Form.Item name="body_text" hidden><Input.TextArea/></Form.Item>
    </>:<Form.Item name="body_text" label="短信内容"><Input.TextArea rows={5}/></Form.Item>}
   </Form>
  </Modal>
  <Drawer title={`活动详情 · ${detail?.name||''}`} width={900} open={!!detail} onClose={()=>setDetail(null)} destroyOnClose>
   {detail&&<>
    <Descriptions bordered size="small" column={2}>
     <Descriptions.Item label="状态"><Tag color={detail.status==='completed'?'success':detail.status==='sending'?'processing':detail.status==='failed'?'error':'default'}>{labels[detail.status]||detail.status}</Tag></Descriptions.Item>
     <Descriptions.Item label={detail.channel==='sms'?'活动标题（仅内部标识）':'邮件主题'}>{detail.subject}</Descriptions.Item>
     <Descriptions.Item label="渠道类型">{channelLabel(detail.channel)}</Descriptions.Item>
     <Descriptions.Item label="发送渠道">{providerLabel(detail.provider_id,detail.channel)}</Descriptions.Item>
     <Descriptions.Item label="目标分群">{segments.find(x=>x.id===detail.segment_id)?.name||'全部符合条件客户'}</Descriptions.Item>
     <Descriptions.Item label="创建时间">{new Date(detail.created_at).toLocaleString()}</Descriptions.Item>
     <Descriptions.Item label="定时发送">{detail.scheduled_at?new Date(detail.scheduled_at).toLocaleString():'—'}</Descriptions.Item>
     <Descriptions.Item label="开始发送">{detail.started_at?new Date(detail.started_at).toLocaleString():'—'}</Descriptions.Item>
     <Descriptions.Item label="完成时间">{detail.completed_at?new Date(detail.completed_at).toLocaleString():'—'}</Descriptions.Item>
     <Descriptions.Item label="活动 ID"><Text copyable code style={{fontSize:11}}>{detail.id}</Text></Descriptions.Item>
    </Descriptions>
    <Divider titlePlacement="left">发送统计</Divider>
    <Row gutter={[12,12]}>
     {([['排队','queued'],['成功','sent'],['失败','failed'],['打开','opened'],['点击','clicked'],['抑制','suppressed']] as const).filter(([,key])=>detail.channel!=='sms'||!['opened','clicked'].includes(key)).map(([title,key])=><Col span={8} key={key}><Card size="small"><Statistic title={title} value={(detailStatsQ.data as unknown as Record<string,number>|undefined)?.[key]??0}/></Card></Col>)}
    </Row>
    <Divider titlePlacement="left">{detail.channel==='sms'?'短信内容':'邮件内容'}</Divider>
    <Paragraph type="secondary">{detail.channel==='sms'?'短信正文':'纯文本正文'}</Paragraph>
    <pre style={{whiteSpace:'pre-wrap',background:'#fafafa',padding:12,borderRadius:6}}>{detail.body_text||'（无）'}</pre>
    {detail.channel!=='sms'&&<><Paragraph type="secondary">HTML 正文预览</Paragraph>
    <div style={{border:'1px solid #f0f0f0',padding:12,borderRadius:6,maxHeight:240,overflow:'auto'}} dangerouslySetInnerHTML={{__html:detail.body_html||'<p>（无 HTML 正文）</p>'}}/></>}
    <Divider titlePlacement="left">收件人发送记录（最多 200 条）</Divider>
    <Table rowKey="id" size="small" loading={detailRecipientsQ.isLoading} pagination={{pageSize:8}} dataSource={detailRecipientsQ.data||[]} columns={[
     {title:detail.channel==='sms'?'手机号':'邮箱',dataIndex:detail.channel==='sms'?'phone':'email',render:(v?:string)=>v||'—'},
     {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='sent'?'success':v==='failed'?'error':v==='queued'?'processing':'default'}>{v}</Tag>},
     {title:'尝试',dataIndex:'attempt_count'},
     {title:'错误',dataIndex:'error_message',render:(v:string)=>v?<Text type="danger" ellipsis>{v}</Text>:'—'},
     {title:'发送时间',dataIndex:'sent_at',render:(v?:string|null)=>v?new Date(v).toLocaleString():'—'},
     ...(detail.channel==='sms'?[]:[{title:'打开 / 点击',render:(_:unknown,r:Recipient)=>`${r.opened_at?'已打开':'未打开'} / ${r.clicked_at?'已点击':'未点击'}`}])
    ]}/>
   </>}
  </Drawer>
  <Drawer title={`渠道详情 · ${providerDetailQ.data?.display_name||''}`} width={640} open={!!providerDetailId} onClose={()=>setProviderDetailId(null)} destroyOnClose>
   {providerDetailQ.data&&<>
    <Descriptions bordered size="small" column={1}>
     <Descriptions.Item label="配置名称">{providerDetailQ.data.display_name}</Descriptions.Item>
     <Descriptions.Item label="渠道类型">{providerDetailQ.data.channel==='email'?'邮件（SMTP）':providerDetailQ.data.channel==='sms'?'短信':providerDetailQ.data.channel||'—'}</Descriptions.Item>
     <Descriptions.Item label="服务商">{providerDetailQ.data.provider||'—'}</Descriptions.Item>
     <Descriptions.Item label="默认渠道">{providerDetailQ.data.is_default?<Tag color="blue">默认</Tag>:<Text type="secondary">否</Text>}</Descriptions.Item>
     {providerDetailQ.data.channel==='email'?<>
      <Descriptions.Item label="SMTP 主机">{providerDetailQ.data.host||'—'}</Descriptions.Item>
      <Descriptions.Item label="端口">{providerDetailQ.data.port||'—'}</Descriptions.Item>
      <Descriptions.Item label="用户名">{providerDetailQ.data.user||'—'}</Descriptions.Item>
      <Descriptions.Item label="密码 / 授权码">{providerDetailQ.data.password_set?<Tag color="green">已保存，不回显</Tag>:<Text type="secondary">未设置</Text>}</Descriptions.Item>
      <Descriptions.Item label="发件人">{providerDetailQ.data.from||'—'}</Descriptions.Item>
     </>:providerDetailQ.data.channel==='sms'&&<>
      <Descriptions.Item label="Access Key ID">{providerDetailQ.data.access_key||'—'}</Descriptions.Item>
      <Descriptions.Item label="Access Key Secret">{providerDetailQ.data.secret_set?<Tag color="green">已保存，不回显</Tag>:<Text type="secondary">未设置</Text>}</Descriptions.Item>
      <Descriptions.Item label="短信签名 / 发送号码">{providerDetailQ.data.sms_from||'—'}</Descriptions.Item>
      <Descriptions.Item label="模板 CODE">{providerDetailQ.data.template_code||'—'}</Descriptions.Item>
      <Descriptions.Item label="SmsSdkAppId">{providerDetailQ.data.app_id||'—'}</Descriptions.Item>
      <Descriptions.Item label="地域">{providerDetailQ.data.region||'—'}</Descriptions.Item>
      <Descriptions.Item label="接口地址">{providerDetailQ.data.endpoint||'—'}</Descriptions.Item>
     </>}
     <Descriptions.Item label="创建时间">{new Date(providerDetailQ.data.created_at).toLocaleString()}</Descriptions.Item>
     <Descriptions.Item label="更新时间">{new Date(providerDetailQ.data.updated_at).toLocaleString()}</Descriptions.Item>
     <Descriptions.Item label="渠道 ID"><Text copyable code style={{fontSize:11}}>{providerDetailQ.data.id}</Text></Descriptions.Item>
    </Descriptions>
    {providerDetailQ.data.channel==='sms'&&<Alert style={{marginTop:16}} type="info" showIcon message="短信活动按手机号发送；短信无法追踪打开，因此不统计打开 / 点击。"/>}
    <Space style={{marginTop:16}}>
     <Button type="primary" onClick={()=>void openProviderEdit(providerDetailQ.data!.id)}>编辑此渠道</Button>
     <Button onClick={()=>setProviderDetailId(null)}>关闭</Button>
    </Space>
   </>}
  </Drawer>
 </div>
}

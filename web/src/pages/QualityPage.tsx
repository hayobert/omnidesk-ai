import { useMemo, useState } from 'react'
import { Alert, Button, Card, Col, Drawer, Form, Input, InputNumber, Modal, Row, Select, Space, Statistic, Table, Tag, Typography, App } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrapItems } from '../api/client'

const { Title, Text } = Typography
type Review = {id:string;conversation_id:string;subject?:string;review_type:string;status:string;overall_score:number;summary:string;created_at:string}
type Scorecard = {id:string;name:string;description:string;criteria?:{name:string;weight:number}[]}
type Dashboard = {total_reviews:number;average_score:number;low_score_reviews:number;open_flags:number;recent_reviews:Review[]}
type QualityCriterion = {id?:string;criterion_name?:string;name?:string;score?:number;feedback?:string;comment?:string}
type QualityFlag = {id:string;category?:string;flag_type?:string;severity?:string;status:string;evidence?:string;recommendation?:string;resolution_note?:string}
type ReviewDetail = {summary?:string;overall_score?:number;strengths?:string[]|string;improvements?:string[]|string;flags?:QualityFlag[];criteria?:QualityCriterion[]}
const asLines=(v?:string[]|string):string[]=>{
 if(Array.isArray(v))return v.filter(Boolean)
 if(typeof v!=='string'||!v.trim())return []
 try{const parsed:unknown=JSON.parse(v);return Array.isArray(parsed)?parsed.filter((x):x is string=>typeof x==='string'&&!!x):[]}catch{return [v]}
}
const severityTag=(v?:string)=>{
 const map:Record<string,{label:string;color:string}>={low:{label:'低',color:'default'},medium:{label:'中',color:'blue'},high:{label:'高',color:'orange'},critical:{label:'严重',color:'red'}}
 const item=map[v||'']||{label:v||'',color:'default'}
 return <Tag color={item.color}>{item.label}</Tag>
}
export default function QualityPage(){
const { message } = App.useApp()
 const qc=useQueryClient()
 const [scorecardOpen,setScorecardOpen]=useState(false)
 const [detailID,setDetailID]=useState<string|null>(null)
 const [form]=Form.useForm()
 const [evalForm]=Form.useForm()
 const dashboardQ=useQuery({queryKey:['quality-dashboard'],queryFn:()=>api.get<Dashboard>('/quality/dashboard')})
 const reviewsQ=useQuery({queryKey:['quality-reviews'],queryFn:()=>api.get<unknown>('/quality/reviews')})
 const scorecardsQ=useQuery({queryKey:['quality-scorecards'],queryFn:()=>api.get<unknown>('/quality/scorecards')})
 const detailQ=useQuery({queryKey:['quality-detail',detailID],enabled:!!detailID,queryFn:()=>api.get<ReviewDetail>(`/quality/reviews/${detailID}`)})
 const resolveFlag=useMutation({
  mutationFn:(v:{id:string;status:string;note:string})=>api.patch(`/quality/flags/${v.id}`,{status:v.status,resolution_note:v.note}),
  onSuccess:async()=>{message.success('问题标记已更新');await Promise.all([qc.invalidateQueries({queryKey:['quality-detail',detailID]}),qc.invalidateQueries({queryKey:['quality-dashboard']})])},
  onError:e=>message.error(e instanceof Error?e.message:'更新问题标记失败'),
 })
 const dashboard=(dashboardQ.data as Dashboard|undefined)
 const reviews=unwrapItems<Review>(reviewsQ.data)
 const scorecards=unwrapItems<Scorecard>(scorecardsQ.data)
 const refresh=async()=>{await Promise.all([qc.invalidateQueries({queryKey:['quality-dashboard']}),qc.invalidateQueries({queryKey:['quality-reviews']}),qc.invalidateQueries({queryKey:['quality-scorecards']})])}
 const evaluate=useMutation({mutationFn:(v:{conversation_id:string})=>api.post(`/conversations/${v.conversation_id}/quality-evaluations`,{}),onSuccess:async()=>{message.success('AI 质检完成');evalForm.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'AI 质检失败，请检查默认聊天模型配置')})
 const createScorecard=useMutation({mutationFn:(v:Record<string,unknown>)=>api.post('/quality/scorecards',v),onSuccess:async()=>{message.success('评分标准已创建');setScorecardOpen(false);form.resetFields();await refresh()},onError:e=>message.error(e instanceof Error?e.message:'创建评分标准失败')})
 const columns=useMemo(()=>[
  {title:'会话',dataIndex:'subject',render:(v:string|undefined,r:Review)=><Space direction="vertical" size={0}><Text strong>{v||'未命名会话'}</Text><Text type="secondary" style={{fontSize:12}}>{r.conversation_id}</Text></Space>},
  {title:'评估方式',dataIndex:'review_type',render:(v:string)=><Tag color={v==='ai'?'purple':'blue'}>{v==='ai'?'AI 质检':'人工质检'}</Tag>},
  {title:'得分',dataIndex:'overall_score',render:(v:number)=><Text strong type={v<70?'danger':v>=90?'success':'secondary'}>{v??'—'}{v!=null?'分':''}</Text>},
  {title:'结论',dataIndex:'summary',ellipsis:true},
  {title:'状态',dataIndex:'status',render:(v:string)=><Tag color={v==='completed'?'success':'processing'}>{v==='completed'?'已完成':v}</Tag>},
  {title:'时间',dataIndex:'created_at',render:(v:string)=>v?new Date(v).toLocaleString():'—'},
  {title:'操作',key:'actions',render:(_:unknown,r:Review)=><Button type="link" onClick={()=>setDetailID(r.id)}>详情</Button>},
 ],[])
 return <div style={{padding:24}}>
  <Space direction="vertical" size={4} style={{width:'100%',marginBottom:20}}>
   <Title level={3} style={{margin:0}}>AI 质检与客服质量评估</Title>
   <Text type="secondary">基于真实会话记录生成质检建议，主管可复核风险标记并持续优化服务标准。</Text>
  </Space>
  <Alert showIcon type="info" style={{marginBottom:16}} message="AI 评分用于辅助质检，不应单独作为员工处罚或绩效结论；主管应结合完整上下文复核。AI 质检使用当前租户已配置的默认聊天模型。"/>
  <Row gutter={[12,12]}>
   <Col xs={12} lg={6}><Card><Statistic title="质检会话数" value={dashboard?.total_reviews??0}/></Card></Col>
   <Col xs={12} lg={6}><Card><Statistic title="平均得分" value={dashboard?.average_score??0} precision={1} suffix="分"/></Card></Col>
   <Col xs={12} lg={6}><Card><Statistic title="低分会话（低于70）" value={dashboard?.low_score_reviews??0}/></Card></Col>
   <Col xs={12} lg={6}><Card><Statistic title="待处理问题" value={dashboard?.open_flags??0}/></Card></Col>
  </Row>
  <Row gutter={[16,16]} style={{marginTop:8}}>
   <Col xs={24} xl={15}>
    <Card title="质检记录" extra={<Button onClick={()=>refresh()}>刷新</Button>}>
     <Table rowKey="id" loading={reviewsQ.isLoading} dataSource={reviews} columns={columns} pagination={{pageSize:8}} scroll={{x:850}}/>
    </Card>
   </Col>
   <Col xs={24} xl={9}>
    <Card title="发起 AI 质检">
     <Form form={evalForm} layout="vertical" onFinish={v=>evaluate.mutate(v)}>
      <Form.Item name="conversation_id" label="会话 ID" rules={[{required:true,message:'请输入会话 UUID'}]}>
       <Input placeholder="粘贴会话 UUID"/>
      </Form.Item>
      <Button type="primary" block htmlType="submit" loading={evaluate.isPending}>分析会话并生成质检报告</Button>
     </Form>
     <Text type="secondary" style={{fontSize:12}}>至少需要两条文本消息。AI 会分析需求理解、礼貌表达、准确性、流程合规和问题解决情况。</Text>
    </Card>
    <Card title="评分标准" style={{marginTop:16}} extra={<Button type="primary" size="small" onClick={()=>setScorecardOpen(true)}>新建标准</Button>}>
     {scorecards.length===0?<Text type="secondary">尚未创建评分标准</Text>:scorecards.map(x=><div key={x.id} style={{padding:'8px 0',borderBottom:'1px solid #f0f0f0'}}><Text strong>{x.name}</Text><div><Text type="secondary" style={{fontSize:12}}>{x.criteria?.length??0} 项评分维度</Text></div></div>)}
    </Card>
   </Col>
  </Row>
  <Modal title="创建评分标准" open={scorecardOpen} onCancel={()=>setScorecardOpen(false)} onOk={()=>form.submit()} confirmLoading={createScorecard.isPending}>
   <Form form={form} layout="vertical" onFinish={v=>{
    const criteria=(v.criteria||[]).filter((x:{name?:string;weight?:number})=>x.name&&x.weight)
    createScorecard.mutate({...v,criteria})
   }}>
    <Form.Item name="name" label="标准名称" rules={[{required:true}]}><Input placeholder="例如：标准客服服务规范"/></Form.Item>
    <Form.Item name="description" label="说明"><Input.TextArea rows={2}/></Form.Item>
    <Form.List name="criteria" initialValue={[{name:'需求理解',weight:25},{name:'沟通礼貌',weight:25},{name:'解决能力',weight:30},{name:'流程合规',weight:20}]}>
     {(fields,{add,remove})=><>
      {fields.map(field=><Row gutter={8} key={field.key} align="middle">
       <Col flex="auto"><Form.Item {...field} name={[field.name,'name']} rules={[{required:true}]}><Input placeholder="评分维度"/></Form.Item></Col>
       <Col flex="100px"><Form.Item {...field} name={[field.name,'weight']} rules={[{required:true}]}><InputNumber min={1} max={100} addonAfter="%"/></Form.Item></Col>
       <Col><Button danger type="text" onClick={()=>remove(field.name)}>删除</Button></Col>
      </Row>)}
      <Button type="dashed" block onClick={()=>add({name:'',weight:10})}>添加维度</Button>
     </>}
    </Form.List>
    <Text type="secondary" style={{fontSize:12}}>所有维度权重之和必须为 100%。</Text>
   </Form>
  </Modal>
  <Drawer title="质检详情" width={720} open={!!detailID} onClose={()=>setDetailID(null)}>
   {detailQ.isLoading ? <Text type="secondary">加载中…</Text> : !detailQ.data ? <Text type="secondary">暂无详情</Text> : <Space direction="vertical" size={12} style={{width:'100%'}}>
    <div><Text strong>综合得分：</Text><Text>{detailQ.data.overall_score ?? '—'}</Text></div>
    <div><Text strong>质检结论：</Text><div>{detailQ.data.summary || '—'}</div></div>
    {(asLines(detailQ.data.strengths).length>0||asLines(detailQ.data.improvements).length>0)&&<Card size="small" title="亮点与改进">
     {asLines(detailQ.data.strengths).map((x,i)=><div key={`s${i}`}><Text type="secondary">亮点 {i+1}：</Text><Text>{x}</Text></div>)}
     {asLines(detailQ.data.improvements).map((x,i)=><div key={`i${i}`}><Text type="secondary">改进 {i+1}：</Text><Text>{x}</Text></div>)}
    </Card>}
    <Card size="small" title="评分维度"><Table size="small" pagination={false} rowKey={(_,index)=>String(index)} dataSource={detailQ.data.criteria||[]} columns={[
     {title:'维度',render:(_:unknown,c:QualityCriterion)=>c.criterion_name||c.name||'—'},
     {title:'得分',dataIndex:'score',render:(v:number)=>v??'—'},
     {title:'说明',render:(_:unknown,c:QualityCriterion)=>c.feedback||c.comment||'—'},
    ]}/></Card>
    <Card size="small" title="问题标记"><Space direction="vertical" size={8} style={{width:'100%'}}>
     {(detailQ.data.flags||[]).length===0 ? <Text type="secondary">未发现风险标记</Text> : (detailQ.data.flags||[]).map(flag=><FlagEditor key={flag.id} flag={flag} saving={resolveFlag.isPending} onSave={(status,note)=>resolveFlag.mutate({id:flag.id,status,note})}/>)}
    </Space></Card>
   </Space>}
  </Drawer>
 </div>
}

function FlagEditor({flag,onSave,saving}:{flag:QualityFlag;onSave:(status:string,note:string)=>void;saving:boolean}){
 const [status,setStatus]=useState(flag.status||'open')
 const [note,setNote]=useState(flag.resolution_note||'')
 return <Card size="small" styles={{body:{padding:12}}}>
  <Space direction="vertical" size={8} style={{width:'100%'}}>
   <Space wrap><Text strong>{flag.category||flag.flag_type||'风险标记'}</Text>{severityTag(flag.severity)}<Select size="small" value={status} onChange={setStatus} style={{width:140}} options={[{label:'待处理',value:'open'},{label:'已解决',value:'resolved'},{label:'已忽略',value:'dismissed'}]}/></Space>
   <div><Text type="secondary" style={{fontSize:12}}>证据：</Text><Text style={{fontSize:12}}>{flag.evidence||'—'}</Text></div>
   <div><Text type="secondary" style={{fontSize:12}}>建议：</Text><Text style={{fontSize:12}}>{flag.recommendation||'—'}</Text></div>
   <Input.TextArea rows={2} value={note} onChange={e=>setNote(e.target.value)} placeholder="处理说明"/>
   <Button size="small" type="primary" loading={saving} onClick={()=>onSave(status,note)}>保存</Button>
  </Space>
 </Card>
}

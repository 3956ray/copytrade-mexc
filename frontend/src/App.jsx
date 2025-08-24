import React, { useEffect, useState } from 'react'
import { Container, Header, Form, Button, Divider, Table, Message, Dropdown, Segment } from 'semantic-ui-react'
import axios from 'axios'

const sideOptions = [
  { key: 'OL', value: 'OPEN_LONG', text: '开多 (OPEN_LONG)' },
  { key: 'OS', value: 'OPEN_SHORT', text: '开空 (OPEN_SHORT)' },
  { key: 'CL', value: 'CLOSE_LONG', text: '平多 (CLOSE_LONG)' },
  { key: 'CS', value: 'CLOSE_SHORT', text: '平空 (CLOSE_SHORT)' },
]

const orderTypeOptions = [
  { key: 5, value: 5, text: '市价单 (type=5)' },
  { key: 6, value: 6, text: '市价转当前价 (type=6)' },
]

export default function App() {
  // followers
  const [followers, setFollowers] = useState([])
  const [loadingFollowers, setLoadingFollowers] = useState(false)

  const fetchFollowers = async () => {
    setLoadingFollowers(true)
    try {
      const res = await axios.get('/api/followers')
      setFollowers(res.data)
    } catch (e) {
      console.error(e)
    } finally {
      setLoadingFollowers(false)
    }
  }

  useEffect(() => { fetchFollowers() }, [])

  // add follower form
  const [fName, setFName] = useState('')
  const [fApiKey, setFApiKey] = useState('')
  const [fApiSecret, setFApiSecret] = useState('')
  const [fOpenType, setFOpenType] = useState(1)
  const [fLeverage, setFLeverage] = useState(5)
  const [fPercent, setFPercent] = useState(0.2)
  const [fSubmitting, setFSubmitting] = useState(false)
  const [fMsg, setFMsg] = useState(null)

  const submitFollower = async () => {
    setFMsg(null)
    setFSubmitting(true)
    try {
      const body = {
        name: fName,
        apiKey: fApiKey,
        apiSecret: fApiSecret,
        openType: Number(fOpenType),
        leverage: Number(fLeverage),
        percent: Number(fPercent)
      }
      const res = await axios.post('/api/followers', body)
      setFMsg({ ok: true, text: `创建成功，ID: ${res.data.id}` })
      setFName(''); setFApiKey(''); setFApiSecret('')
      fetchFollowers()
    } catch (e) {
      setFMsg({ ok: false, text: e.response?.data?.error || e.message })
    } finally {
      setFSubmitting(false)
    }
  }

  // master order form
  const [symbol, setSymbol] = useState('ETH_USDT')
  const [side, setSide] = useState('OPEN_LONG')
  const [percent, setPercent] = useState(0.2)
  const [orderType, setOrderType] = useState(5)
  const [ordering, setOrdering] = useState(false)
  const [orderResult, setOrderResult] = useState(null)

  const submitMasterOrder = async () => {
    setOrderResult(null)
    setOrdering(true)
    try {
      const body = { symbol, side, percent: Number(percent), orderType: Number(orderType) }
      const res = await axios.post('/api/master/order', body)
      setOrderResult(res.data)
    } catch (e) {
      setOrderResult({ error: e.response?.data?.error || e.message })
    } finally {
      setOrdering(false)
    }
  }

  return (
    <Container style={{ marginTop: 24, marginBottom: 48 }}>
      <Header as='h2'>MEXC 跟单 MVP</Header>
      <p>后端 API: <code>/api</code>（本地通过 Vite 代理）</p>

      <Segment>
        <Header as='h3'>添加跟随者</Header>
        <Form onSubmit={(e)=>{e.preventDefault(); submitFollower()}}>
          <Form.Group widths='equal'>
            <Form.Input label='昵称' placeholder='给跟随者取个名字' value={fName} onChange={(e)=>setFName(e.target.value)} required />
            <Form.Input label='API Key' placeholder='MEXC 合约 API Key' value={fApiKey} onChange={(e)=>setFApiKey(e.target.value)} required />
            <Form.Input label='API Secret' placeholder='MEXC 合约 API Secret' type='password' value={fApiSecret} onChange={(e)=>setFApiSecret(e.target.value)} required />
          </Form.Group>
          <Form.Group widths='equal'>
            <Form.Select label='仓位模式 openType' options={[
              { key: 1, value: 1, text: '逐仓 (1)' },
              { key: 2, value: 2, text: '全仓 (2)' },
            ]} value={fOpenType} onChange={(_,d)=>setFOpenType(d.value)} />
            <Form.Input label='杠杆 leverage' type='number' min={1} max={125} step='1' value={fLeverage} onChange={(e)=>setFLeverage(e.target.value)} />
            <Form.Input label='跟单比例 percent' type='number' step='0.01' min={0} max={1} value={fPercent} onChange={(e)=>setFPercent(e.target.value)} />
          </Form.Group>
          <Button primary loading={fSubmitting} disabled={fSubmitting}>创建</Button>
        </Form>
        {fMsg && (
          <Message positive={fMsg.ok} negative={!fMsg.ok} style={{marginTop:12}}>
            {fMsg.text}
          </Message>
        )}
      </Segment>

      <Segment loading={loadingFollowers}>
        <Header as='h3'>跟随者列表</Header>
        <Table celled compact>
          <Table.Header>
            <Table.Row>
              <Table.HeaderCell>昵称</Table.HeaderCell>
              <Table.HeaderCell>API Key</Table.HeaderCell>
              <Table.HeaderCell>openType</Table.HeaderCell>
              <Table.HeaderCell>leverage</Table.HeaderCell>
              <Table.HeaderCell>percent</Table.HeaderCell>
              <Table.HeaderCell>创建时间</Table.HeaderCell>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {followers.map((f)=> (
              <Table.Row key={f.id}>
                <Table.Cell>{f.name}</Table.Cell>
                <Table.Cell>{f.apiKey}</Table.Cell>
                <Table.Cell>{f.openType}</Table.Cell>
                <Table.Cell>{f.leverage}</Table.Cell>
                <Table.Cell>{f.percent}</Table.Cell>
                <Table.Cell>{new Date(f.createdAt).toLocaleString()}</Table.Cell>
              </Table.Row>
            ))}
          </Table.Body>
        </Table>
        <Button size='small' onClick={fetchFollowers}>刷新</Button>
      </Segment>

      <Segment>
        <Header as='h3'>主交易员下单</Header>
        <Form onSubmit={(e)=>{e.preventDefault(); submitMasterOrder()}}>
          <Form.Group widths='equal'>
            <Form.Input label='合约标的 symbol' placeholder='例如 ETH_USDT' value={symbol} onChange={(e)=>setSymbol(e.target.value)} />
            <Form.Field>
              <label>方向 side</label>
              <Dropdown selection options={sideOptions} value={side} onChange={(_,d)=>setSide(d.value)} />
            </Form.Field>
            <Form.Field>
              <label>订单类型 type</label>
              <Dropdown selection options={orderTypeOptions} value={orderType} onChange={(_,d)=>setOrderType(d.value)} />
            </Form.Field>
            <Form.Input label='跟随比例 percent' type='number' step='0.01' min={0} max={1} value={percent} onChange={(e)=>setPercent(e.target.value)} />
          </Form.Group>
          <Button color='green' loading={ordering} disabled={ordering}>广播下单</Button>
        </Form>
        {orderResult && (
          <Message style={{marginTop:12}} positive={!orderResult.error} negative={!!orderResult.error}>
            {orderResult.error ? (
              <>{orderResult.error}</>
            ) : (
              <div>
                <div>参考价格: {orderResult.price}</div>
                <div>结果:</div>
                <pre style={{whiteSpace:'pre-wrap'}}>{JSON.stringify(orderResult.results, null, 2)}</pre>
              </div>
            )}
          </Message>
        )}
      </Segment>

      <Divider />
      <p style={{color:'#666'}}>提示：默认后端 DRY_RUN=true，不会真实下单。部署生产前请谨慎检查参数。</p>
    </Container>
  )
}
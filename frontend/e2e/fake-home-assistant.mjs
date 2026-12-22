// Stands in for Home Assistant in tests: an Ingress gateway that adds the login
// headers like the real Supervisor, and the small part of the Core API the app
// uses. The test picks the login with the cookie "login" (id:name).
import http from 'node:http'

const { APP = 'http://127.0.0.1:8099', PORT = '8123', API_PORT = '8124', TOKEN = 'test-token' } = process.env
export const base = '/api/hassio_ingress/test-session/'

const sensors = [
  ['sensor.example_steps', 'Example Steps', '240', 'steps'],
  ['sensor.example_distance', 'Example Distance', '4.6', 'km'],
  ['sensor.example_sleep', 'Example Sleep', '432', 'min'],
  ['sensor.example_miles', 'Example Miles', '1', 'mi'],
  ['sensor.example_hours', 'Example Hours', '7.5', 'h'],
  ['sensor.example_unsynced_sleep', 'Example Unsynced Sleep', '444', 'min'],
  ['sensor.example_power', 'Example Power', '300', 'W'],
  ['light.kitchen', 'Kitchen', 'on', undefined],
].map(([entity_id, friendly_name, state, unit_of_measurement]) => ({
  entity_id,
  state,
  attributes: { friendly_name, unit_of_measurement },
}))

// The answer to the sensor template in backend/internal/metrics/source.go: Home
// Assistant started yesterday and the phone has just sent its values, except for the
// "unsynced" sensor, which it has not sent since that start.
function snapshot() {
  const now = new Date().toISOString()
  const started = new Date(Date.now() - 86_400_000).toISOString()
  const sent = (id) => (id.includes('unsynced') ? started : now)
  return {
    started,
    sensors: Object.fromEntries(
      sensors.map((s) => [
        s.entity_id,
        { state: s.state, unit: s.attributes.unit_of_measurement ?? '', changed: sent(s.entity_id), reported: sent(s.entity_id) },
      ]),
    ),
  }
}

http
  .createServer((req, res) => {
    if (req.url === '/ready') return res.end('ok')
    if (!req.url.startsWith(base)) return res.writeHead(404).end('outside the Ingress path: ' + req.url)
    const headers = Object.fromEntries(
      Object.entries(req.headers).filter(([k]) => !k.startsWith('x-remote-user-')),
    )
    const login = /(?:^|; )login=([^;]*)/.exec(req.headers.cookie ?? '')?.[1]
    if (login) {
      const [id, name] = decodeURIComponent(login).split(':')
      headers['x-remote-user-id'] = id
      if (name) headers['x-remote-user-display-name'] = Buffer.from(name).toString('latin1')
    }
    const target = new URL('/' + req.url.slice(base.length), APP)
    const out = http.request(target, { method: req.method, headers }, (answer) => {
      res.writeHead(answer.statusCode, answer.headers)
      answer.pipe(res)
    })
    out.on('error', () => res.writeHead(502).end('502: Bad Gateway'))
    req.pipe(out)
  })
  .listen(Number(PORT))

/** What the app sent: its own sensors and the notifications. */
const taken = { states: {}, notifications: [] }

http
  .createServer((req, res) => {
    if (req.headers.authorization !== `Bearer ${TOKEN}`) return res.writeHead(401).end()
    if (req.method === 'POST' && req.url === '/core/api/template') return res.end(JSON.stringify(snapshot()))
    if (req.url === '/core/api/services') return res.end(JSON.stringify([{ domain: 'notify', services: { notify: {}, mobile_app_example_phone: {} } }]))
    if (req.url === '/addons/self/info') return res.end(JSON.stringify({ data: { slug: 'abc_fitness_tracker', ingress_panel: true } }))
    if (req.url === '/test/taken') return res.end(JSON.stringify(taken))
    if (req.method !== 'GET') {
      const chunks = []
      req.on('data', (c) => chunks.push(c)).on('end', () => {
        const body = Buffer.concat(chunks).toString()
        const id = req.url.split('/').pop()
        if (req.url.startsWith('/core/api/services/notify/')) taken.notifications.push({ phone: id, ...JSON.parse(body) })
        else if (req.method === 'DELETE') delete taken.states[id]
        else taken.states[id] = JSON.parse(body)
        res.end('{}')
      })
      return
    }
    if (req.url !== '/core/api/states') return res.writeHead(404).end()
    res.writeHead(200, { 'content-type': 'application/json' }).end(JSON.stringify(sensors))
  })
  .listen(Number(API_PORT))

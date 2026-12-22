// Stands in for Home Assistant in tests: an Ingress gateway that adds the login
// headers like the real Supervisor, and the small part of the Core API the app
// uses. The test picks the login with the cookie "login" (id:name).
import http from 'node:http'

const { APP = 'http://127.0.0.1:8099', PORT = '8123', API_PORT = '8124', TOKEN = 'test-token' } = process.env
export const base = '/api/hassio_ingress/test-session/'

const sensors = [
  ['sensor.example_steps', 'Example Steps', '6240', 'steps'],
  ['sensor.example_distance', 'Example Distance', '4.6', 'km'],
  ['sensor.example_sleep', 'Example Sleep', '432', 'min'],
  ['light.kitchen', 'Kitchen', 'on', undefined],
].map(([entity_id, friendly_name, state, unit_of_measurement]) => ({
  entity_id,
  state,
  attributes: { friendly_name, unit_of_measurement },
}))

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

http
  .createServer((req, res) => {
    if (req.headers.authorization !== `Bearer ${TOKEN}`) return res.writeHead(401).end()
    if (req.url !== '/core/api/states') return res.writeHead(404).end()
    res.writeHead(200, { 'content-type': 'application/json' }).end(JSON.stringify(sensors))
  })
  .listen(Number(API_PORT))

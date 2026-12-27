// Stands in for Home Assistant in tests: an Ingress gateway that adds the login
// headers like the real Supervisor, and the small part of the Core API the app
// uses. The test picks the login with the cookie "login" (id:name).
import http from 'node:http'

const { APP = 'http://127.0.0.1:8099', PORT = '8123', API_PORT = '8124', TOKEN = 'test-token' } = process.env
export const base = '/api/hassio_ingress/test-session/'

/** Android tells when someone stepped on the scale: yesterday at about this time. */
const measured = new Date(Date.now() - 86_400_000).toISOString()
const sensors = [
  ['sensor.example_steps', 'Example Steps', '240', 'steps'],
  ['sensor.example_distance', 'Example Distance', '4.6', 'km'],
  ['sensor.example_sleep', 'Example Sleep', '432', 'min'],
  ['sensor.example_miles', 'Example Miles', '1', 'mi'],
  ['sensor.example_hours', 'Example Hours', '7.5', 'h'],
  ['sensor.example_unsynced_sleep', 'Example Unsynced Sleep', '444', 'min'],
  ['sensor.example_power', 'Example Power', '300', 'W'],
  ['sensor.example_weight', 'Example Weight', '72450', 'g', measured],
  ['sensor.example_body_fat', 'Example Body Fat', '24.31', '%', measured],
  // An iPhone does not tell when.
  ['sensor.example_undated_weight', 'Example Undated Weight', '68.3', 'kg'],
  ['sensor.example_undated_body_fat', 'Example Undated Body Fat', '21.4', '%'],
  ['light.kitchen', 'Kitchen', 'on', undefined],
].map(([entity_id, friendly_name, state, unit_of_measurement, date]) => ({
  entity_id,
  state,
  attributes: { friendly_name, unit_of_measurement, date },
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
        { state: s.state, unit: s.attributes.unit_of_measurement ?? '', changed: sent(s.entity_id), reported: sent(s.entity_id), date: s.attributes.date ?? '' },
      ]),
    ),
  }
}

const places = [
  { name: 'Gdynia', display_name: 'Gdynia, Pomeranian Voivodeship, Poland', lat: '54.5164', lon: '18.5403' },
  { name: 'Karlskrona', display_name: 'Karlskrona, Blekinge County, Sweden', lat: '56.1612', lon: '15.5869' },
  { name: 'Karlskrona', display_name: 'Karlskrona, Example County, Elsewhere', lat: '40.1', lon: '-90.2' },
]
/** Straight lines on land with a ferry between them, packed like the real server does. */
function wayBetween(ends) {
  const [from, to] = ends.split(';').map((p) => p.split(',').map(Number))
  const pack = (points) => {
    let [text, last] = ['', [0, 0]]
    for (const p of points)
      for (const k of [1, 0]) {
        let d = Math.round(p[k] * 1e6) - last[k]
        last[k] += d
        for (d = d < 0 ? ~(d << 1) : d << 1; d >= 32; d >>>= 5) text += String.fromCharCode((d & 31 | 32) + 63)
        text += String.fromCharCode(d + 63)
      }
    return text
  }
  const part = (t) => [from[0] + (to[0] - from[0]) * t, from[1] + (to[1] - from[1]) * t]
  const step = (mode, a, b) => ({ mode, geometry: pack([part(a), part((a + b) / 2), part(b)]) })
  return {
    code: 'Ok',
    waypoints: [{ location: from }, { location: to }],
    routes: [{ legs: [{ steps: [step('walking', 0, 0.1), step('ferry', 0.1, 0.8), step('walking', 0.8, 1)] }] }],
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
    // Stands in for the public servers that find places and ways (options.json).
    const outside = new URL(req.url, 'http://x')
    if (/^\/(places|foot)\//.test(outside.pathname) && req.headers.authorization) return res.writeHead(500).end('the token went outside')
    if (outside.pathname === '/places/search') return res.end(JSON.stringify(places.filter((p) => p.name.toLowerCase() === outside.searchParams.get('q'))))
    if (outside.pathname.startsWith('/foot/route/v1/foot/')) return res.end(JSON.stringify(wayBetween(outside.pathname.split('/').at(-1))))
    if (req.headers.authorization !== `Bearer ${TOKEN}`) return res.writeHead(401).end()
    if (req.method === 'POST' && req.url === '/core/api/template') return res.end(JSON.stringify(snapshot()))
    if (req.url === '/core/api/config') return res.end(JSON.stringify({ time_zone: process.env.HOME_ZONE ?? 'Europe/Warsaw' }))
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

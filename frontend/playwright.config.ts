import { defineConfig, devices } from '@playwright/test'

// With E2E_URL the tests use an app that is already running, such as the
// container. Otherwise they start one from ../backend; run "npm run build" first.
const external = process.env.E2E_URL
// BROWSER=webkit runs everything in the engine of Safari, which every browser on an iPhone uses.
const browserName = process.env.BROWSER === 'webkit' ? 'webkit' : 'chromium'

export default defineConfig({
  testDir: 'e2e',
  fullyParallel: true,
  workers: 3,
  // The tests share one database. The shell tests need it empty, so they go first.
  projects: [
    { name: 'shell', testMatch: 'shell.spec.ts' },
    { name: 'people', testMatch: 'people.setup.ts', dependencies: ['shell'] },
    { name: 'exercises', testMatch: 'exercises.spec.ts', dependencies: ['people'] },
    { name: 'progress', testMatch: 'progress.spec.ts', dependencies: ['people'] },
    { name: 'today', testMatch: 'today.spec.ts', dependencies: ['people'], timeout: 90_000 },
    { name: 'running', testMatch: 'running.spec.ts', dependencies: ['people'] },
    { name: 'together', testMatch: 'together.spec.ts', dependencies: ['people'] },
    // It adds exercises to the shared list, so it goes last.
    { name: 'settings', testMatch: 'settings.spec.ts', dependencies: ['exercises', 'today', 'progress', 'pc'] },
    { name: 'look', testMatch: 'look.spec.ts', dependencies: ['people'], timeout: 60_000 },
    // It adds an exercise and people to compare with, which others would see.
    { name: 'width', testMatch: 'width.spec.ts', dependencies: ['settings', 'together', 'journey'], timeout: 60_000 },
    { name: 'home', testMatch: 'home.spec.ts', dependencies: ['people'] },
    { name: 'extras', testMatch: 'extras.spec.ts', dependencies: ['settings', 'together'] },
    // It adds exercises too, and looks at a run of the running tests.
    { name: 'units', testMatch: 'units.spec.ts', dependencies: ['width', 'extras', 'running', 'home', 'look', 'refresh'], timeout: 60_000 },
    { name: 'daysoff', testMatch: 'daysoff.spec.ts', dependencies: ['settings', 'together'] },
    // Its people take part in the household, so it goes after the test that wants nobody there.
    { name: 'journey', testMatch: 'journey.spec.ts', dependencies: ['settings', 'together', 'extras'] },
    { name: 'refresh', testMatch: 'refresh.spec.ts', dependencies: ['people'] },
    {
      name: 'pc',
      testMatch: 'pc.spec.ts',
      dependencies: ['people'],
      use: { ...devices[browserName === 'webkit' ? 'Desktop Safari' : 'Desktop Chrome'], viewport: { width: 1440, height: 900 } },
    },
    // The demo with an invented year, on the day after it ended.
    ...(external ? [] : [
          { name: 'wrapped', testMatch: 'wrapped.spec.ts', use: { baseURL: 'http://127.0.0.1:8092/' } },
          // The demo again, on a day in March and on one before the first island.
          { name: 'island', testMatch: 'island.spec.ts', use: { baseURL: 'http://127.0.0.1:8093/' } },
          { name: 'access', testMatch: 'access.spec.ts', timeout: 90_000, use: { baseURL: 'http://127.0.0.1:8092/' } },
          // An own demo, because these save records, and one of them moves its clock.
          { name: 'trouble', testMatch: 'trouble.spec.ts', use: { baseURL: 'http://127.0.0.1:8095/' } },
          // A home in Los Angeles, looked at from Warsaw.
          { name: 'newyear', testMatch: 'newyear.spec.ts', use: { baseURL: 'http://127.0.0.1:8096/' } },
          { name: 'midnight', testMatch: 'midnight.spec.ts', dependencies: ['trouble'], use: { baseURL: 'http://127.0.0.1:8095/' } },
        ]),
  ],
  use: {
    ...devices['iPhone 13'],
    browserName,
    baseURL: external ?? 'http://127.0.0.1:8123/api/hassio_ingress/test-session/',
    viewport: { width: 390, height: 844 },
    timezoneId: 'Europe/Warsaw',
    launchOptions: { executablePath: (browserName === 'chromium' && process.env.CHROME_PATH) || undefined },
    screenshot: 'only-on-failure',
  },
  webServer: external
    ? undefined
    : [
        {
          command: 'rm -f /tmp/fitness-e2e.db* && go run .',
          cwd: '../backend',
          port: 8099,
          env: {
            FITNESS_DB: '/tmp/fitness-e2e.db',
            FITNESS_LISTEN: '127.0.0.1:8099',
            FITNESS_ALLOWED_ADDR: '127.0.0.1',
            FITNESS_HA_URL: 'http://127.0.0.1:8124/core/api/',
            SUPERVISOR_TOKEN: 'test-token',
            FITNESS_OPTIONS: '../frontend/e2e/options.json',
          },
        },
        { command: 'go run ./cmd/demo -date 2028-01-01 -addr 127.0.0.1:8092', cwd: '../backend', port: 8092 },
        { command: 'go run ./cmd/demo -islands -date 2027-03-20 -addr 127.0.0.1:8093', cwd: '../backend', port: 8093 },
        { command: 'go run ./cmd/demo -islands -date 2026-12-30 -addr 127.0.0.1:8094', cwd: '../backend', port: 8094 },
        { command: 'go run ./cmd/demo -clock -date 2027-09-02 -addr 127.0.0.1:8095', cwd: '../backend', port: 8095 },
        { command: 'go run ./cmd/demo -islands -clock -zone America/Los_Angeles -date 2026-12-31 -addr 127.0.0.1:8096', cwd: '../backend', port: 8096 },
        { command: 'node e2e/fake-home-assistant.mjs', url: 'http://127.0.0.1:8123/ready' },
      ],
})

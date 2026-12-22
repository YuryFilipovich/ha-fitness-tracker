import { defineConfig, devices } from '@playwright/test'

// With E2E_URL the tests use an app that is already running, such as the
// container. Otherwise they start one from ../backend; run "npm run build" first.
const external = process.env.E2E_URL

export default defineConfig({
  testDir: 'e2e',
  workers: 1, // the tests share one database
  use: {
    ...devices['iPhone 13'],
    browserName: 'chromium',
    baseURL: external ?? 'http://127.0.0.1:8123/api/hassio_ingress/test-session/',
    launchOptions: { executablePath: process.env.CHROME || undefined },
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
          },
        },
        { command: 'node e2e/fake-home-assistant.mjs', url: 'http://127.0.0.1:8123/ready' },
      ],
})

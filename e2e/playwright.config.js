const os = require('os');
const path = require('path');

const {defineConfig, devices} = require('@playwright/test');

const port = Number(process.env.RECALL_E2E_PORT || 7390);
const baseURL = `http://127.0.0.1:${port}`;
const dataDir = path.join(os.tmpdir(), 'recall-e2e');
const binary = path.resolve(__dirname, '..', 'dist', 'recall');

module.exports = defineConfig({
    testDir: './tests',
    fullyParallel: false,
    workers: 1,
    forbidOnly: !!process.env.CI,
    retries: process.env.CI ? 1 : 0,
    timeout: 30_000,
    expect: {timeout: 5_000},
    reporter: [['list'], ['html', {open: 'never', outputFolder: 'playwright-report'}]],
    outputDir: './test-results',

    use: {
        baseURL,
        trace: 'retain-on-failure',
        screenshot: 'only-on-failure',
        video: 'off',
    },

    webServer: {
        command: `rm -rf ${dataDir} && mkdir -p ${dataDir} && ${binary} serve --listen=127.0.0.1:${port} --data-dir=${dataDir} --auth.users=alice:alice,bob:bob,carol:carol,dave:dave,erin:erin --backup.every=0 --library.dir=${path.resolve(__dirname, "library")}`,
        url: `${baseURL}/ping`,
        reuseExistingServer: false,
        stdout: 'pipe',
        stderr: 'pipe',
    },

    projects: [
        {
            name: 'desktop',
            use: {...devices['Desktop Chrome'], viewport: {width: 1440, height: 900}},
        },
        {
            name: 'iphone',
            use: {...devices['iPhone 14'], viewport: {width: 390, height: 844}},
        },
    ],
});

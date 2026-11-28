const {expect, test} = require('@playwright/test');

test('ping answers without a session', async ({request}) => {
    const res = await request.get('/ping');

    expect(res.status()).toBe(200);
    expect(await res.text()).toBe('pong');
});

test('the app opens', async ({page}) => {
    await page.goto('/');

    await expect(page.getByTestId('app-title')).toHaveText('Recall');
});

const {expect, test} = require('@playwright/test');

const {signIn} = require('../support/session');

test('ping answers without a session', async ({request}) => {
    const res = await request.get('/ping');

    expect(res.status()).toBe(200);
    expect(await res.text()).toBe('pong');
});

test('a page without a session goes to the sign-in screen and comes back', async ({page}) => {
    await page.goto('/vocabulary');

    await expect(page).toHaveURL(/\/login\?from=%2Fvocabulary$/);
    await page.getByLabel('Username').fill('alice');
    await page.getByLabel('Password').fill('alice');
    await page.getByRole('button', {name: 'Sign in'}).click();

    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('a wrong password is refused', async ({page}) => {
    await page.goto('/login');
    await page.getByLabel('Username').fill('bob');
    await page.getByLabel('Password').fill('nope');
    await page.getByRole('button', {name: 'Sign in'}).click();

    await expect(page.getByTestId('login-error')).toHaveText('Wrong username or password');
});

test('the app opens after signing in', async ({page}) => {
    await signIn(page);

    await expect(page.getByTestId('app-title')).toHaveText('Recall');
});

test('me answers with the user and a csrf token', async ({page}) => {
    await signIn(page, 'bob');

    const me = await page.evaluate(() => fetch('/api/me').then((res) => res.json()));

    expect(me.user).toBe('bob');
    expect(me.csrf).not.toBe('');
});

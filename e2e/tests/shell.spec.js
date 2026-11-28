const {expect, test} = require('@playwright/test');

const {signIn} = require('../support/session');

async function waitForWorker(page) {
    await page.waitForFunction(async () => {
        const reg = await navigator.serviceWorker.getRegistration();
        return reg?.active?.state === 'activated' && navigator.serviceWorker.controller !== null;
    }, null, {timeout: 15_000});
}

test('the app opens from the copy on the device without network', async ({page, context}) => {
    await signIn(page);
    await expect(page.getByTestId('app-title')).toBeVisible();
    await waitForWorker(page).catch(async () => {
        await page.reload();
        await waitForWorker(page);
    });

    await context.setOffline(true);
    await page.reload();

    await expect(page.getByTestId('app-title')).toBeVisible();
    await page.getByTestId('tab-menu').click();
    await expect(page.getByText('Signed in as alice')).toBeVisible();
    await context.setOffline(false);
});

test('the tabs lead to their screens', async ({page}) => {
    await signIn(page);

    await page.getByTestId('tab-vocabulary').click();
    await expect(page).toHaveURL(/\/vocabulary$/);
    await page.getByTestId('tab-menu').click();
    await expect(page).toHaveURL(/\/menu$/);
    await page.getByTestId('tab-learn').click();
    await expect(page).toHaveURL(/\/$/);
});

test('switching the theme recolors the app without a reload', async ({page}) => {
    await signIn(page);
    await page.goto('/settings');
    const body = page.locator('body');

    await page.getByTestId('theme-dark').click();
    await expect(body).toHaveCSS('background-color', 'rgb(14, 14, 15)');
    await page.getByTestId('theme-light').click();
    await expect(body).toHaveCSS('background-color', 'rgb(242, 242, 247)');

    await page.reload();
    await expect(body).toHaveCSS('background-color', 'rgb(242, 242, 247)');
    await expect(page.locator('html')).toHaveAttribute('data-recall-theme', 'light');
});

test('signing out returns to the sign-in page', async ({page}) => {
    await signIn(page, 'bob');
    await page.getByTestId('tab-menu').click();

    await page.getByTestId('menu-signout').click();

    await expect(page).toHaveURL(/\/login/);
    const user = await page.evaluate(() => localStorage.getItem('recall.user'));
    expect(user).toBeNull();
});

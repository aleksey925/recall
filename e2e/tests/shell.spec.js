const {expect, test} = require('@playwright/test');

const {signIn} = require('../support/session');
const {waitForWorker} = require('../support/worker');

test('the app opens from the copy on the device without network', async ({page, context}) => {
    await signIn(page);
    await expect(page.getByTestId('main-learn')).toBeVisible();
    await waitForWorker(page);

    await context.setOffline(true);
    await page.reload();

    await expect(page.getByTestId('main-learn')).toBeVisible();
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

test('a tab tapped on a nested screen opens at once and leaves no way back', async ({page}) => {
    await signIn(page);
    await page.getByTestId('tab-menu').click();
    await page.getByTestId('menu-settings').click();
    await expect(page).toHaveURL(/\/settings$/);

    await page.getByTestId('tab-vocabulary').click();

    await expect(page).toHaveURL(/\/vocabulary$/);
    expect(await page.evaluate(() => window.history.state.idx)).toBe(0);
});

test('switching the theme recolors the app without a reload', async ({page}) => {
    await signIn(page);
    await page.goto('/settings');
    const body = page.locator('body');

    await page.getByTestId('settings-theme').click();
    await page.getByTestId('theme-dark').click();
    await expect(body).toHaveCSS('background-color', 'rgb(10, 10, 10)');
    await page.getByTestId('settings-theme').click();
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

test('reset all progress waits for the word to be typed', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/menu');

    // act
    await page.getByTestId('menu-reset').click();

    // assert
    await expect(page.getByTestId('confirm-ok')).toBeDisabled();
    await page.getByTestId('confirm-input').fill('RESET');
    await expect(page.getByTestId('confirm-ok')).toBeEnabled();
    await page.getByTestId('confirm-cancel').click();
    await expect(page.getByTestId('confirm-ok')).toHaveCount(0);
});

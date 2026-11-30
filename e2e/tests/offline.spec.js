const {expect, test} = require('@playwright/test');

const {patchSettings, pendingCount, seedCategory, serverSettings} = require('../support/api');
const {signIn} = require('../support/session');
const {waitForWorker} = require('../support/worker');

async function serverStudy(page) {
    return page.evaluate(async () => (await (await fetch('/api/offline/snapshot')).json()).study_set.map((s) => s.category_id));
}

test('an expired session keeps the queue and sends it after signing in again', async ({page, context}, info) => {
    await signIn(page);
    const id = await seedCategory(page, `Expire ${info.project.name}`, [['λέξη', 'слово']]);
    await page.reload();
    expect(await serverStudy(page)).toContain(id);

    await Promise.all([page.waitForResponse((r) => r.url().endsWith('/api/me')), page.goto('/choose')]);
    await expect(page.getByTestId('choose-row').filter({hasText: `Expire ${info.project.name}`})).toBeVisible();
    await page.getByTestId('choose').evaluate((element) => Promise.all(element.closest('[role=dialog]').getAnimations().map((a) => a.finished)));
    await context.clearCookies();
    await page.getByTestId('choose-row').filter({hasText: `Expire ${info.project.name}`}).click();

    await expect(page).toHaveURL(/\/login\?from=/);
    expect(await pendingCount(page, 'alice')).toBe(1);
    await page.getByLabel('Username').fill('alice');
    await page.getByLabel('Password').fill('alice');
    await page.getByRole('button', {name: 'Sign in'}).click();

    await expect.poll(() => pendingCount(page, 'alice'), {timeout: 15_000}).toBe(0);
    expect(await serverStudy(page)).not.toContain(id);
});

test('signing out without network asks first and wipes the copy', async ({page, context}, info) => {
    await signIn(page, 'bob');
    const id = await seedCategory(page, `Signout ${info.project.name}`, [['λέξη', 'слово']]);
    await page.reload();
    await waitForWorker(page);
    await page.goto('/choose');
    await expect(page.getByTestId('choose-row').filter({hasText: `Signout ${info.project.name}`})).toBeVisible();
    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));
    await page.goto(`/vocabulary/${id}`);
    await page.goto('/choose');
    await page.getByTestId('choose-row').filter({hasText: `Signout ${info.project.name}`}).click();
    await page.getByTestId('sheet-close').click();
    await page.getByTestId('tab-menu').click();

    await page.getByTestId('menu-signout').click();
    await expect(page.getByText('1 answer not synced yet - sign out anyway?')).toBeVisible();
    await page.getByTestId('confirm-ok').click();

    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByTestId('login-offline')).toBeVisible();
    const names = await page.evaluate(async () => (await indexedDB.databases()).map((d) => d.name));
    expect(names).not.toContain('recall-bob');
    expect(await page.evaluate(() => localStorage.getItem('recall.user'))).toBeNull();
    await context.setOffline(false);
});

test('two tabs change at the same time and both see the result', async ({page, context}, info) => {
    await signIn(page);
    const first = await seedCategory(page, `Tab A ${info.project.name}`, [['α', 'а']]);
    const second = await seedCategory(page, `Tab B ${info.project.name}`, [['β', 'б']]);
    const other = await context.newPage();
    await page.goto('/choose');
    await other.goto('/choose');

    await Promise.all([
        page.getByTestId('choose-row').filter({hasText: `Tab A ${info.project.name}`}).click(),
        other.getByTestId('choose-row').filter({hasText: `Tab B ${info.project.name}`}).click(),
    ]);

    await expect.poll(() => pendingCount(page, 'alice'), {timeout: 15_000}).toBe(0);
    await expect.poll(() => serverStudy(page)).not.toContain(first);
    expect(await serverStudy(page)).not.toContain(second);
    for (const tab of [page, other]) {
        for (const name of [`Tab A ${info.project.name}`, `Tab B ${info.project.name}`]) {
            await expect(tab.getByTestId('choose-row').filter({hasText: name})).not.toBeChecked();
        }
    }
});

test('settings of the device change without a network and reach the server when it is back', async ({page, context}) => {
    // arrange
    await signIn(page);
    await page.goto('/settings');
    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));
    await expect(page.getByTestId('settings-native')).toBeDisabled();

    // act
    await page.getByTestId('settings-goal').click();
    await page.getByTestId('goal-15').click();
    await expect(page.getByTestId('settings-goal')).toContainText('15');
    await context.setOffline(false);
    await page.evaluate(() => window.dispatchEvent(new Event('online')));

    // assert
    await expect.poll(async () => (await serverSettings(page)).daily_goal, {timeout: 15_000}).toBe(15);
    await expect(page.getByTestId('settings-native')).toBeEnabled();
    await expect(page.getByTestId('settings-theme')).toBeEnabled();
    await patchSettings(page, {daily_goal: 10});
});

test('the speaker on the study screen turns off without a network and the change reaches the server when it is back', async ({page, context}, info) => {
    // arrange
    await signIn(page, 'erin');
    await seedCategory(page, `Quiet ${info.project.name}`, [[`σιωπή ${info.project.name}`, 'тишина']]);
    await patchSettings(page, {auto_pronounce: true});
    await page.reload();
    await expect(page.getByTestId('main-choose')).toContainText(/[1-9]\d* categor(y|ies) chosen/);
    await page.getByTestId('main-learn').click();
    const speaker = page.getByTestId('study-pronounce');
    await expect(speaker).toHaveAttribute('aria-pressed', 'true');
    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));

    // act
    await speaker.click();
    await expect(speaker).toHaveAttribute('aria-pressed', 'false');
    await context.setOffline(false);
    await page.evaluate(() => window.dispatchEvent(new Event('online')));

    // assert
    await expect.poll(async () => (await serverSettings(page)).auto_pronounce, {timeout: 15_000}).toBe(false);
});

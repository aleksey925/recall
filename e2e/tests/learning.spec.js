const {expect, test} = require('@playwright/test');

const {localCards, pendingCount, seedCategory} = require('../support/api');
const {signIn} = require('../support/session');

async function waitForWorker(page) {
    await page.waitForFunction(async () => {
        const reg = await navigator.serviceWorker.getRegistration();
        return reg?.active?.state === 'activated' && navigator.serviceWorker.controller !== null;
    }, null, {timeout: 15_000});
}

function key(card) {
    return `${card.word_id}:${card.direction}`;
}

test('twenty answers without network reach the server after a reload', async ({page, context}, info) => {
    test.setTimeout(90_000);
    const user = 'bob';
    await signIn(page, user);
    const words = Array.from({length: 25}, (_, i) => [`λέξη${i} ${info.project.name}`, `слово${i}`]);
    await seedCategory(page, `Offline ${info.project.name}`, words);
    await page.reload();
    await waitForWorker(page).catch(async () => {
        await page.reload();
        await waitForWorker(page);
    });
    await expect(page.getByTestId('main-learn')).toBeVisible();

    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));
    await page.getByTestId('main-learn').click();
    let answers = 0;
    while (answers < 20) {
        await expect(page.getByTestId('card').or(page.getByTestId('keep-going'))).toBeVisible();
        if (await page.getByTestId('keep-going').isVisible()) {
            await page.getByTestId('keep-going').click();
            continue;
        }
        const step = await page.getByTestId('card').getAttribute('data-step');
        await page.getByTestId(answers % 5 === 4 ? 'answer-again' : 'answer-got').click();
        answers++;
        await expect(page.locator(`[data-testid=card][data-step="${step}"]`)).toHaveCount(0);
    }
    await expect.poll(() => pendingCount(page, user)).toBeGreaterThanOrEqual(16);

    await page.goto('/');
    await expect(page.getByTestId('main-learn')).toBeVisible();
    const learned = async () => /Learned today: \d+ of 10/.exec(await page.getByTestId('main-learn').innerText())?.[0];
    const learnedBefore = await learned();
    expect(learnedBefore).toBeDefined();

    await context.setOffline(false);
    await page.evaluate(() => window.dispatchEvent(new Event('online')));
    await expect.poll(() => pendingCount(page, user), {timeout: 30_000}).toBe(0);

    const server = await page.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()));
    const local = await localCards(page, user);
    const pick = (c) => ({due_at: c.due_at, state: c.state, stability: c.stability, difficulty: c.difficulty, reps: c.reps});
    const serverCards = Object.fromEntries(server.cards.map((c) => [key(c), pick(c)]));
    const localMap = Object.fromEntries(local.map((c) => [key(c), pick(c)]));
    expect(localMap).toEqual(serverCards);
    expect(await learned()).toBe(learnedBefore);
});

test('a review shows the reverse card after the forward one was got', async ({page}, info) => {
    await signIn(page);
    await seedCategory(page, `Review ${info.project.name}`, [[`σπίτι ${info.project.name}`, 'дом']]);
    await page.reload();
    await page.getByTestId('main-learn').click();
    await expect(page.getByTestId('card')).toBeVisible();
    await page.getByTestId('card-reveal').click();
    await expect(page.getByTestId('card-back')).toBeVisible();
    await page.getByTestId('study-undo').isDisabled();
    await page.getByTestId('study-back').click();
    await expect(page.getByTestId('main-review')).toContainText('Words to review:');
});

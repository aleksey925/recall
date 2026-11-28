const {expect, test} = require('@playwright/test');

const {localCards, seedCategory} = require('../support/api');
const {signIn} = require('../support/session');

test('a shared category is learned by bob and stays with him after alice deletes it', async ({browser}, info) => {
    const name = `Shared ${info.project.name}`;
    const aliceCtx = await browser.newContext();
    const bobCtx = await browser.newContext();
    const alice = await aliceCtx.newPage();
    const bob = await bobCtx.newPage();

    await signIn(alice, 'alice');
    const id = await seedCategory(alice, name, [[`κοινό ${info.project.name}`, 'общее']]);
    await alice.goto(`/vocabulary/${id}`);
    await alice.getByTestId('share').click();
    await expect(alice.getByTestId('share')).toHaveAttribute('aria-checked', 'true');

    await signIn(bob, 'bob');
    await bob.goto(`/vocabulary/${id}`);
    await expect(bob.getByTestId('shared-note')).toContainText('Shared by alice');
    await bob.getByTestId('learn-category').click();
    await expect(bob.getByTestId('learn-category')).toHaveAttribute('aria-checked', 'true');
    const wordId = await bob.evaluate(async (categoryId) => {
        const snap = await (await fetch('/api/offline/snapshot')).json();
        return snap.words.find((w) => w.category_id === categoryId).id;
    }, id);
    await bob.evaluate(async (wordId) => {
        const me = await (await fetch('/api/me')).json();
        await fetch('/api/actions', {
            method: 'POST', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf},
            body: JSON.stringify({actions: [{id: crypto.randomUUID(), action: 'got', word_id: wordId, direction: 'fwd', at: Math.floor(Date.now() / 1000)}]}),
        });
    }, wordId);
    await bob.reload();
    await expect.poll(async () => (await bob.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()))).cards.length,
        {timeout: 15_000}).toBeGreaterThan(0);

    await alice.reload();
    await alice.getByTestId('word-row').first().click();
    await alice.getByTestId('word-edit').click();
    await alice.getByTestId('word-translation-input').fill('общее, общий');
    await alice.getByTestId('word-save').click();

    await bob.goto(`/vocabulary/${id}`);
    await expect(bob.getByTestId('word-row').first()).toContainText('общее, общий');

    await alice.goto(`/vocabulary/${id}`);
    await alice.getByTestId('delete-category').click();
    await expect(alice.getByText('1 person is learning this category - they keep their own copy. This cannot be undone.')).toBeVisible();
    await alice.getByTestId('confirm-ok').click();
    await expect(alice).toHaveURL(/\/vocabulary$/);

    await bob.goto('/vocabulary');
    await bob.reload();
    const copy = bob.getByTestId('category-row').filter({hasText: name});
    await expect(copy).toContainText('Mine');
    await copy.click();
    await expect(bob.getByTestId('word-row').first()).toContainText('Review');
    const cards = await localCards(bob, 'bob');
    expect(cards.some((c) => c.state === 'review')).toBe(true);

    await aliceCtx.close();
    await bobCtx.close();
});

test('bob cannot change alice\'s shared category', async ({page}) => {
    await signIn(page, 'bob');

    const res = await page.evaluate(async () => {
        const me = await (await fetch('/api/me')).json();
        const snap = await (await fetch('/api/offline/snapshot')).json();
        const foreign = snap.categories.find((c) => c.owner === 'alice' && c.shared);
        if (foreign === undefined) return 'none';
        const r = await fetch(`/api/categories/${foreign.id}`, {
            method: 'PATCH', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: '{"name":"x"}',
        });
        return `${r.status} ${(await r.json()).error.code}`;
    });

    expect(['403 not_owner', 'none']).toContain(res);
});

test('a built-in category is read-only and can be learned', async ({page}) => {
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('filter-builtin').click();
    const row = page.getByTestId('category-row').filter({hasText: 'Greetings'});
    await expect(row).toContainText('Built-in');

    await row.click();

    await expect(page.getByTestId('shared-note')).toContainText('Built-in category');
    await expect(page.getByTestId('word-row')).toHaveCount(3);
    await page.getByTestId('learn-category').click();
    await expect(page.getByTestId('learn-category')).toHaveAttribute('aria-checked', 'true');
    await page.getByTestId('learn-category').click();
    await expect(page.getByTestId('learn-category')).toHaveAttribute('aria-checked', 'false');
});

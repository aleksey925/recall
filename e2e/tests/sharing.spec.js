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
    await alice.goto('/vocabulary');
    await alice.getByTestId('category-row').filter({hasText: name}).click();
    await expect(alice).toHaveURL(new RegExp(`/vocabulary/${id}$`));
    await alice.getByTestId('category-actions').click();
    await alice.getByTestId('share').click();
    await expect(alice.getByTestId('share')).toHaveAttribute('aria-checked', 'true');

    await signIn(bob, 'bob');
    await bob.goto(`/vocabulary/${id}`);
    await expect(bob.getByTestId('shared-note')).toContainText('Shared by alice');
    await bob.goto('/choose');
    const choice = bob.getByTestId('choose-row').filter({hasText: name});
    await choice.click();
    await expect(choice.getByRole('checkbox')).toHaveAttribute('aria-checked', 'true');
    const wordId = await bob.evaluate(async (categoryId) => {
        const snap = await (await fetch('/api/offline/snapshot')).json();
        return snap.words.find((w) => w.categories.includes(categoryId)).id;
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
    await alice.getByTestId('word-translation-input').fill('общее, общий');
    await alice.getByTestId('word-save').click();

    await bob.goto(`/vocabulary/${id}`);
    await expect(bob.getByTestId('word-row').first()).toContainText('общее, общий');

    await alice.goto(`/vocabulary/${id}`);
    await alice.getByTestId('category-actions').click();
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

test('a built-in category is read-only and has no learning switch of its own', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');
    const row = page.getByTestId('category-row').filter({hasText: 'Greetings'});
    await expect(row).toContainText('3 words');
    await expect(row).not.toContainText('Built-in');

    // act
    await row.click();

    // assert
    await expect(page.getByTestId('shared-note')).toContainText('Built-in category');
    await expect(page.getByText('Greek · Words · 3', {exact: true})).toBeVisible();
    await expect(page.getByTestId('word-row')).toHaveCount(3);
    await expect(page.getByRole('switch')).toHaveCount(0);
});

test('a right click on a built-in category in Vocabulary opens its menu, which has no editing', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');

    // act
    await page.getByTestId('category-row').filter({hasText: 'Greetings'}).click({button: 'right'});

    // assert
    const menu = page.getByTestId('category-menu');
    await expect(menu).toContainText('Greek · 3 words · Built-in');
    const items = await menu.locator('[data-testid]').evaluateAll((nodes) => nodes.map((node) => node.dataset.testid));
    expect(items).toEqual(['copy-category', 'export', 'reset-my-progress']);
    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('a word of a built-in category opens in the word form that cannot be changed', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('category-row').filter({hasText: 'Greetings'}).click();

    // act
    await page.getByTestId('word-row').filter({hasText: 'καλημέρα'}).click();

    // assert
    await expect(page).toHaveURL(/\/words\/\d+\/edit$/);
    await expect(page.getByTestId('word-term-input')).toHaveValue('καλημέρα');
    await expect(page.getByTestId('word-term-input')).not.toBeEditable();
    await expect(page.getByTestId('example-text')).not.toBeEditable();
    await expect(page.getByTestId('word-save')).toHaveCount(0);
    await expect(page.getByTestId('word-delete')).toHaveCount(0);
    await expect(page.getByTestId('add-example')).toHaveCount(0);
});

test('a built-in category is turned on and off in Choose categories', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/choose');
    const choice = page.getByTestId('choose-row').filter({hasText: 'Greetings'});
    const box = choice.getByRole('checkbox');
    await expect(box).toHaveAttribute('aria-checked', 'false');

    // act & assert
    await choice.click();
    await expect(box).toHaveAttribute('aria-checked', 'true');
    await choice.click();
    await expect(box).toHaveAttribute('aria-checked', 'false');
});

test('Deselect all and Select all turn every category of a language off and on', async ({page}, info) => {
    // arrange
    const lang = info.project.name === 'iphone' ? 'sv' : 'fi';
    await signIn(page);
    await seedCategory(page, `One ${info.project.name}`, [], lang);
    await seedCategory(page, `Two ${info.project.name}`, [], lang);
    await page.goto('/choose');
    await page.getByTestId('filter-lang').click();
    await page.getByTestId(`lang-${lang}`).click();
    const boxes = page.getByTestId('choose-row').getByRole('checkbox');
    const button = page.getByTestId(`select-all-${lang}`);
    await expect(boxes).toHaveCount(2);

    // act & assert
    await expect(button).toHaveText('Deselect all');
    await button.click();
    await expect(boxes.nth(0)).toHaveAttribute('aria-checked', 'false');
    await expect(boxes.nth(1)).toHaveAttribute('aria-checked', 'false');
    await expect(button).toHaveText('Select all');
    await button.click();
    await expect(boxes.nth(0)).toHaveAttribute('aria-checked', 'true');
    await expect(boxes.nth(1)).toHaveAttribute('aria-checked', 'true');
});

const {expect, test} = require('@playwright/test');

const {seedCategory} = require('../support/api');
const {signIn} = require('../support/session');

test('a category from the library opens with its words', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');
    const row = page.getByTestId('category-row').filter({hasText: 'Greetings'});
    await expect(row).toContainText('3 words');

    // act
    await row.click();

    // assert
    await expect(page.getByText('Greek · Words · 3', {exact: true})).toBeVisible();
    await expect(page.getByTestId('word-row')).toHaveCount(3);
    await expect(page.getByTestId('category-add-word')).toBeVisible();
});

test('a right click on a category from the library opens its menu', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');

    // act
    await page.getByTestId('category-row').filter({hasText: 'Greetings'}).click({button: 'right'});

    // assert
    const menu = page.getByTestId('category-menu');
    await expect(menu).toContainText('Greek · 3 words');
    await expect(menu.getByTestId('edit-category')).toBeVisible();
    await expect(menu.getByTestId('delete-category')).toBeVisible();
    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('a word of a category from the library opens in a form that can change it', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('category-row').filter({hasText: 'Greetings'}).click();

    // act
    await page.getByTestId('word-row').filter({hasText: 'καλημέρα'}).click();

    // assert
    await expect(page).toHaveURL(/\/words\/\d+\/edit$/);
    await expect(page.getByTestId('word-term-input')).toHaveValue('καλημέρα');
    await expect(page.getByTestId('word-term-input')).toBeEditable();
    await expect(page.getByTestId('word-save')).toBeVisible();
    await expect(page.getByTestId('word-delete')).toBeVisible();
});

test('every user has an own copy of a category from the library', async ({page, browser}) => {
    // arrange
    await signIn(page);
    const bob = await (await browser.newContext()).newPage();
    await signIn(bob, 'bob');

    // act
    const [alices, bobs] = await Promise.all([page, bob].map((p) => p.evaluate(async () => {
        const snap = await (await fetch('/api/offline/snapshot')).json();
        return snap.categories.filter((c) => c.name === 'Greetings').map((c) => c.id);
    })));

    // assert
    expect(alices).toHaveLength(1);
    expect(bobs).toHaveLength(1);
    expect(alices[0]).not.toBe(bobs[0]);
});

test('a category from the library is turned on and off in Choose categories', async ({page}) => {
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

test('Deselect all and Select all turn every category of a card off and on', async ({page}, info) => {
    // arrange
    const lang = info.project.name === 'iphone' ? 'sv' : 'fi';
    await signIn(page);
    await seedCategory(page, `One ${info.project.name}`, [], lang);
    await seedCategory(page, `Two ${info.project.name}`, [], lang);
    await page.goto('/choose');
    await page.getByTestId('filter-lang').click();
    await page.getByTestId(`lang-${lang}`).click();
    const boxes = page.getByTestId('choose-row').getByRole('checkbox');
    const button = page.getByTestId(`select-all-own-${lang}`);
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

test('Select all on the own card leaves the built-in card of the same language as it was', async ({page}, info) => {
    // arrange
    const lang = info.project.name === 'iphone' ? 'sk' : 'hr';
    await signIn(page);
    await seedCategory(page, `Own ${info.project.name}`, [], lang);
    await page.goto('/choose');
    await page.getByTestId('filter-lang').click();
    await page.getByTestId(`lang-${lang}`).click();
    const builtIn = page.getByTestId('library-section').getByTestId('choose-row').getByRole('checkbox');
    await expect(builtIn).toHaveCount(1);
    const before = await builtIn.getAttribute('aria-checked');
    const button = page.getByTestId(`select-all-own-${lang}`);
    await expect(button).toHaveText('Deselect all');

    // act
    await button.click();

    // assert
    await expect(button).toHaveText('Select all');
    await expect(builtIn).toHaveAttribute('aria-checked', before);
});

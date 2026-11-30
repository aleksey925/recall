const {expect, test} = require('@playwright/test');

const {removeCategory, seedCategory} = require('../support/api');
const {groupsStandOut} = require('../support/sheet');
const {signIn} = require('../support/session');

const csvFor = (tag) => `"μπορώ ${tag}";"боро";"мочь"\n"ξέρω ${tag}";"ксэро";"знать";"Το ξέρω.";"Я знаю."\n"τρώω";"троо";""\n`;

test('a CSV file is imported into a new category and exported back', async ({page}, info) => {
    await signIn(page);
    const name = `Imported ${info.project.name}`;
    await page.goto('/import');
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(name);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();

    await page.getByTestId('import-file').setInputFiles({name: 'verbs.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(info.project.name))});

    await expect(page.getByTestId('import-preview')).toBeVisible();
    await expect(page.locator('[data-testid=import-row][data-status=error]')).toContainText('no translation');
    await expect(page.getByTestId('import-apply')).toHaveText('Import 2 words');
    await page.getByTestId('import-apply').click();

    await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
    await expect(page.getByTestId('word-row')).toHaveCount(2);
    await expect(page.getByTestId('toast')).toContainText('Imported 2 new');

    await page.getByTestId('category-actions').click();
    const download = page.waitForEvent('download');
    await page.getByTestId('export').click();
    const file = await download;
    expect(file.suggestedFilename().replaceAll("_", " ")).toBe(`${name}.csv`);
});

test('an existing category for the import shows its icon in the form, its sheet and the preview', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await page.goto('/vocabulary');
    const icon = await page.getByTestId('category-row').filter({hasText: 'Greetings'}).locator('img').getAttribute('src');
    await page.goto('/import');

    // act & assert
    await page.getByTestId('import-existing').click();
    const choice = page.getByTestId('import-category').filter({hasText: 'Greetings'});
    await expect(choice.locator('img')).toHaveAttribute('src', icon);
    expect(await groupsStandOut(page.getByTestId('import-picker'))).toBe(true);
    await choice.click();
    await page.getByTestId('import-file').setInputFiles({name: 'hello.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`icon ${info.project.name}`))});
    await expect(page.getByTestId('import-summary').locator('img')).toHaveAttribute('src', icon);
    await expect(page.getByTestId('import-summary')).toContainText('3 rows → Greetings · Greek');
    await page.getByTestId('import-summary').click();
    await expect(page.getByTestId('import-existing').locator('img')).toHaveAttribute('src', icon);
    await expect(page.getByTestId('import-existing')).toContainText('Greetings · Greek');
});

test('an import starts in the first of My categories', async ({page}, info) => {
    // arrange
    const name = `0 Import ${info.project.name}`;
    await signIn(page, 'bob');
    const id = await seedCategory(page, name, []);
    await page.goto('/vocabulary');
    await expect(page.getByTestId('own-section')).toContainText(name);

    // act
    await page.goto('/import');

    // assert
    await expect(page.getByTestId('import-existing')).toContainText(`${name} · Greek`);
    await removeCategory(page, id);
});

test('the next import starts in the category of the last one, picked from a sheet without checkboxes', async ({page}, info) => {
    // arrange
    const name = `Last import ${info.project.name}`;
    await signIn(page, 'bob');
    const id = await seedCategory(page, name, []);
    await page.goto('/import');
    await page.getByTestId('import-existing').click();
    const choice = page.getByTestId('import-category').filter({hasText: name});
    await expect(choice).not.toHaveAttribute('role', 'checkbox');
    await choice.click();
    await page.getByTestId('import-file').setInputFiles({name: 'last.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`last ${info.project.name}`))});
    await page.getByTestId('import-apply').click();
    await expect(page).toHaveURL(new RegExp(`/vocabulary/${id}$`));

    // act
    await page.goto('/import');

    // assert
    await expect(page.getByTestId('import-existing')).toContainText(`${name} · Greek`);
    await removeCategory(page, id);
});

test('a new category for the import shows the chosen icon in the form and the preview', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await page.goto('/import');
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(`New icon ${info.project.name}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('icon-search').fill('kitten');
    await page.getByTestId('icon-cat').click();

    // act & assert
    await page.getByTestId('category-save').click();
    await expect(page.getByTestId('import-new').locator('img')).toHaveAttribute('src', /cat\.svg$/);
    await page.getByTestId('import-file').setInputFiles({name: 'pets.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`new icon ${info.project.name}`))});
    await expect(page.getByTestId('import-summary').locator('img')).toHaveAttribute('src', /cat\.svg$/);
});

test('the category from the address wins over the category of the last import', async ({page}, info) => {
    // arrange
    const last = `Remembered ${info.project.name}`;
    const wanted = `Addressed ${info.project.name}`;
    await signIn(page, 'bob');
    const lastId = await seedCategory(page, last, []);
    const wantedId = await seedCategory(page, wanted, []);
    await page.evaluate((id) => localStorage.setItem('recall.import.category', String(id)), lastId);
    await page.goto('/vocabulary');
    await expect(page.getByTestId('own-section')).toContainText(wanted);

    // act
    await page.goto(`/import?category=${wantedId}`);

    // assert
    await expect(page.getByTestId('import-existing')).toContainText(`${wanted} · Greek`);
    await removeCategory(page, lastId);
    await removeCategory(page, wantedId);
});

test('Start learning these words makes the words Learning and keeps its place, Study this category is locked once studied', async ({page}, info) => {
    // arrange
    const name = `Learn now ${info.project.name}`;
    await signIn(page, 'bob');
    const id = await seedCategory(page, name, []);
    await page.goto('/vocabulary');
    await expect(page.getByTestId('own-section')).toContainText(name);
    await page.goto(`/import?category=${id}`);
    await page.getByTestId('import-file').setInputFiles({name: 'now.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`now ${info.project.name}`))});
    await expect(page.getByTestId('import-study')).toHaveAttribute('aria-checked', 'true');
    await expect(page.getByTestId('import-learn')).toHaveAttribute('aria-checked', 'false');

    // act
    await page.getByTestId('import-learn').click();
    await page.getByTestId('import-apply').click();

    // assert
    await expect(page.getByTestId('word-row')).toHaveCount(2);
    for (const row of await page.getByTestId('word-row').all()) {
        await expect(row).toContainText('Learning');
    }
    await page.goto(`/import?category=${id}`);
    await page.getByTestId('import-file').setInputFiles({name: 'again.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`again now ${info.project.name}`))});
    await expect(page.getByTestId('import-study')).toBeDisabled();
    await expect(page.getByTestId('import-study')).toHaveAttribute('aria-checked', 'true');
    await expect(page.getByTestId('import-preview')).toContainText('Already in study');
    await expect(page.getByTestId('import-learn')).toHaveAttribute('aria-checked', 'true');
    await removeCategory(page, id);
});

test('the same file can be picked again after it was refused', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await page.goto('/import');
    const input = page.getByTestId('import-file');

    // act
    await input.setInputFiles({name: 'again.csv', mimeType: 'text/csv', buffer: Buffer.from('just words\nmore words\n')});

    // assert
    await expect(page.getByText('Could not find the columns')).toBeVisible();
    await expect(input).toHaveValue('');
    await input.setInputFiles({name: 'again.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`again ${info.project.name}`))});
    await expect(page.getByTestId('import-preview')).toBeVisible();
});

test('an import is undone from its toast', async ({page}, info) => {
    await signIn(page, 'bob');
    await page.goto('/import');
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(`Undo import ${info.project.name}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await page.getByTestId('import-file').setInputFiles({name: 'verbs.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`undo ${info.project.name}`))});
    await page.getByTestId('import-apply').click();
    await expect(page.getByTestId('word-row')).toHaveCount(2);

    await page.getByTestId('toast-undo').click();

    await page.goto('/vocabulary');
    await expect(page.getByTestId('category-row').filter({hasText: `Undo import ${info.project.name}`})).toHaveCount(0);
});

test('back walks through the import steps and then leaves the import', async ({page}, info) => {
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('import').click();
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(`Steps ${info.project.name}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await page.getByTestId('import-file').setInputFiles({name: 'verbs.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`steps ${info.project.name}`))});
    await page.getByTestId('import-rule').click();
    await expect(page.getByTestId('import-rules')).toBeVisible();

    await page.goBack();
    await expect(page.getByTestId('import-preview')).toBeVisible();
    await page.goBack();
    await expect(page.getByTestId('import-pick')).toBeVisible();
    await page.goBack();
    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('an import started from a category returns to it and back leads to the vocabulary', async ({page}, info) => {
    await signIn(page, 'bob');
    await page.goto('/vocabulary');
    await page.getByTestId('add-category').click();
    await page.getByTestId('category-name').fill(`Return ${info.project.name}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
    const categoryURL = page.url();

    await page.getByTestId('category-actions').click();
    await page.getByTestId('category-import').click();
    await page.getByTestId('import-file').setInputFiles({name: 'verbs.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`return ${info.project.name}`))});
    await page.getByTestId('import-apply').click();

    await expect(page).toHaveURL(categoryURL);
    await expect(page.getByTestId('word-row')).toHaveCount(2);
    await page.getByTestId('back').click();
    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('after a reload on the preview the import starts over and close leaves it', async ({page}, info) => {
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('import').click();
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(`Reload ${info.project.name}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await page.getByTestId('import-file').setInputFiles({name: 'verbs.csv', mimeType: 'text/csv', buffer: Buffer.from(csvFor(`reload ${info.project.name}`))});
    await expect(page.getByTestId('import-preview')).toBeVisible();

    await page.reload();
    await expect(page.getByTestId('import-pick')).toBeVisible();
    await page.getByRole('button', {name: 'Close'}).click();

    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('pasted text with tabs and a header is imported, and a broken line is shown as an error', async ({page}, info) => {
    const tag = info.project.name;
    await signIn(page, 'bob');
    await page.goto('/import');
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(`Pasted ${tag}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await page.getByTestId('import-source-text').click();
    await page.getByTestId('import-text').fill(`word\ttranslation\nσπίτι ${tag}\tдом\n"broken\tvoid\nνερό ${tag}\tвода\n`);

    await page.getByTestId('import-text-preview').click();

    await expect(page.getByTestId('import-preview')).toBeVisible();
    await expect(page.getByTestId('import-format')).toHaveText('Read as: separated by tabs · header row skipped');
    await expect(page.locator('[data-testid=import-row][data-status=error]')).toContainText('broken quotes');
    await expect(page.getByTestId('import-apply')).toHaveText('Import 2 words');
    await page.getByTestId('import-apply').click();
    await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
    await expect(page.getByTestId('word-row')).toHaveCount(2);
});

test('Change on the preview of pasted text goes back to the same text', async ({page}, info) => {
    const text = `σπίτι - дом ${info.project.name}\nνερό - вода\n`;
    await signIn(page, 'bob');
    await page.goto('/import');
    await page.getByTestId('import-new').click();
    await page.getByTestId('category-name').fill(`Change ${info.project.name}`);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await page.getByTestId('import-source-text').click();
    await page.getByTestId('import-text').fill(text);
    await page.getByTestId('import-text-preview').click();
    await expect(page.getByTestId('import-format')).toHaveText('Read as: separated by dashes');

    await page.getByText('Pasted text').click();

    await expect(page.getByTestId('import-pick')).toBeVisible();
    await expect(page.getByTestId('import-text')).toHaveValue(text);
});

const {expect, test} = require('@playwright/test');

const {removeCategory, seedCategory} = require('../support/api');
const {groupsStandOut} = require('../support/sheet');
const {signIn} = require('../support/session');

const png = Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
    'base64',
);

async function createCategory(page, name) {
    await page.goto('/vocabulary');
    await page.getByTestId('add-category').click();
    await page.getByTestId('category-name').fill(name);
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-el').click();
    await page.getByTestId('category-save').click();
    await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
}

async function categoryIcon(page, name) {
    const back = page.url();
    await page.goto('/vocabulary');
    const src = await page.getByTestId('category-row').filter({hasText: name}).locator('img').getAttribute('src');
    await page.goto(back);
    return src;
}

async function addWord(page, term, translation, withImage = false) {
    await page.getByTestId('category-add-word').click();
    await page.getByTestId('word-term-input').fill(term);
    await page.getByTestId('word-translation-input').fill(translation);
    if (withImage) {
        await page.getByTestId('word-image-input').setInputFiles({name: 'p.png', mimeType: 'image/png', buffer: png});
        await expect(page.locator('label img')).toBeVisible();
    }
    await page.getByTestId('word-save').click();
    await expect(page.getByTestId('word-row').filter({hasText: term})).toBeVisible();
}

test('words and categories are edited, undone and seen in a second tab', async ({page, context}, info) => {
    const suffix = info.project.name;
    await signIn(page);
    await createCategory(page, `Verbs ${suffix}`);
    const other = await context.newPage();
    await other.goto(page.url());

    for (const [term, tr] of [['μπορώ', 'мочь'], ['θέλω', 'хотеть'], ['ξέρω', 'знать']]) {
        await addWord(page, term, tr, true);
    }
    await expect(other.getByTestId('word-row')).toHaveCount(3);
    await expect(page.getByText('Greek · Words · 3', {exact: true})).toBeVisible();

    await page.getByTestId('category-actions').click();
    await page.getByTestId('edit-category').click();
    await page.getByTestId('category-name').fill(`Glagoly ${suffix}`);
    await page.getByTestId('category-save').click();
    await expect(page.getByText(`Glagoly ${suffix}`)).toBeVisible();
    await expect(other.getByText(`Glagoly ${suffix}`)).toBeVisible();

    const glagolyURL = page.url();
    await createCategory(page, `Target ${suffix}`);
    const targetURL = page.url();
    await page.goto(glagolyURL);
    await page.getByTestId('word-row').filter({hasText: 'ξέρω'}).click();
    await page.getByTestId('word-category').click();
    await page.getByTestId('category-choice').filter({hasText: `Target ${suffix}`}).click();
    await page.getByTestId('category-choice').filter({hasText: `Glagoly ${suffix}`}).click();
    await page.keyboard.press('Escape');
    await page.getByTestId('word-save').click();
    await expect(page.getByTestId('word-row')).toHaveCount(2);
    await page.goto(targetURL);
    await expect(page.getByTestId('word-row').filter({hasText: 'ξέρω'})).toBeVisible();

    await page.goto(glagolyURL);
    await page.getByTestId('category-actions').click();
    await page.getByTestId('delete-category').click();
    await expect(page).toHaveURL(/\/vocabulary$/);
    await expect(page.getByTestId('category-row').filter({hasText: `Glagoly ${suffix}`})).toHaveCount(0);
    await page.getByTestId('toast-undo').click();
    await expect(page.getByTestId('category-row').filter({hasText: `Glagoly ${suffix}`})).toBeVisible();
    await other.goto(glagolyURL);
    await expect(other.getByTestId('word-row')).toHaveCount(2);
});

test('a duplicate word shows a chip and can be edited instead', async ({page}, info) => {
    await signIn(page, 'bob');
    await createCategory(page, `Dups ${info.project.name}`);
    await addWord(page, 'μένω', 'жить');

    await page.getByTestId('category-add-word').click();
    await page.getByTestId('word-term-input').fill('Μένω');

    const chip = page.getByTestId('duplicate-chip').filter({hasText: `Dups ${info.project.name}`});
    await expect(chip).toBeVisible();
    await chip.click();
    await page.getByTestId('duplicate-edit').click();
    await expect(page).toHaveURL(/\/words\/\d+\/edit$/);
    await expect(page.getByTestId('word-term-input')).toHaveValue('μένω');
});

test('a duplicate chip shows the icon of the category the word is in, without the language code', async ({page}, info) => {
    // arrange
    const name = `Dup icon ${info.project.name}`;
    await signIn(page, 'bob');
    await createCategory(page, name);
    await addWord(page, 'πίνω', 'пить');
    const icon = await categoryIcon(page, name);
    await page.getByTestId('category-add-word').click();

    // act
    await page.getByTestId('word-term-input').fill('πίνω');

    // assert
    const chip = page.getByTestId('duplicate-chip').filter({hasText: name});
    await expect(chip.locator('img')).toHaveAttribute('src', icon);
    await expect(chip).toHaveText(`пить· ${name}`);
});

test('a duplicate chip of a word in two categories shows the icon of the first one', async ({page}, info) => {
    // arrange
    const first = `Dup first ${info.project.name}`;
    const second = `Dup second ${info.project.name}`;
    await signIn(page, 'bob');
    await createCategory(page, first);
    await addWord(page, 'κοιτάζω', 'смотреть');
    const icon = await categoryIcon(page, first);
    const fromURL = page.url();
    await seedCategory(page, second, []);
    await page.goto(fromURL);
    await page.getByTestId('word-row').click({button: 'right'});
    await page.getByTestId('word-copy').click();
    await page.getByTestId('copy-target').filter({hasText: second}).click();
    await expect(page.getByTestId('toast')).toContainText(second);
    await page.goto('/words/new');

    // act
    await page.getByTestId('word-term-input').fill('κοιτάζω');

    // assert
    const chip = page.getByTestId('duplicate-chip').filter({hasText: first});
    await expect(chip).toContainText(`· ${first}, ${second}`);
    await expect(chip.locator('img')).toHaveAttribute('src', icon);
});

test('a duplicate chip of a category with no icon shows no picture', async ({page}, info) => {
    // arrange
    const name = `Dup plain ${info.project.name}`;
    await signIn(page, 'bob');
    await seedCategory(page, name, [['ακούω', 'слышать']]);
    await page.goto('/words/new');

    // act
    await page.getByTestId('word-term-input').fill('ακούω');

    // assert
    const chip = page.getByTestId('duplicate-chip').filter({hasText: name});
    await expect(chip).toBeVisible();
    await expect(chip.locator('img')).toHaveCount(0);
});

test('the same picture can be picked twice in the word form', async ({page}) => {
    // arrange
    await signIn(page, 'bob');
    await page.goto('/words/new');
    const picture = {name: 'p.png', mimeType: 'image/png', buffer: png};
    await page.getByTestId('word-image-input').setInputFiles(picture);
    await page.getByRole('button', {name: 'Remove picture'}).click();
    await expect(page.locator('label img')).toHaveCount(0);

    // act
    await page.getByTestId('word-image-input').setInputFiles(picture);

    // assert
    await expect(page.locator('label img')).toBeVisible();
    await expect(page.getByTestId('word-image-input')).toHaveValue('');
});

test('an existing word goes into another category as the same word', async ({page}, info) => {
    const suffix = info.project.name;
    await signIn(page, 'bob');
    await createCategory(page, `Home ${suffix}`);
    await addWord(page, 'σπίτι', 'дом');
    const homeURL = page.url();
    await createCategory(page, `Places ${suffix}`);
    const placesURL = page.url();

    await page.getByTestId('category-add-word').click();
    await page.getByTestId('word-term-input').fill('σπίτι');
    await page.getByTestId('duplicate-chip').filter({hasText: `Home ${suffix}`}).click();
    await page.getByTestId('duplicate-add').click();
    await expect(page).toHaveURL(placesURL);
    await expect(page.getByTestId('word-row').filter({hasText: 'σπίτι'})).toBeVisible();

    await page.getByTestId('word-row').filter({hasText: 'σπίτι'}).click({button: 'right'});
    await expect(page.getByTestId('word-menu')).toContainText(`Home ${suffix}, Places ${suffix}`);
    await page.getByTestId('word-remove').click();
    await expect(page.getByTestId('word-row')).toHaveCount(0);
    await page.goto(homeURL);
    await expect(page.getByTestId('word-row').filter({hasText: 'σπίτι'})).toBeVisible();
});

test('Copy to category lists own categories of the word language above built-in ones, with their icons', async ({page}, info) => {
    // arrange
    const suffix = info.project.name;
    await signIn(page, 'bob');
    await createCategory(page, `Copy from ${suffix}`);
    await addWord(page, 'τρώω', 'есть');
    const fromURL = page.url();
    await createCategory(page, `Copy into ${suffix}`);
    const icon = await categoryIcon(page, `Copy into ${suffix}`);
    await page.goto(fromURL);
    await page.getByTestId('word-row').click({button: 'right'});

    // act
    await page.getByTestId('word-copy').click();

    // assert
    const sheet = page.getByTestId('copy-sheet');
    await expect(sheet.locator('h2')).toHaveText(['Copy to category', 'My categories', 'Built-in']);
    const target = sheet.getByTestId('copy-target').filter({hasText: `Copy into ${suffix}`});
    await expect(target.locator('img')).toHaveAttribute('src', icon);
    await expect(sheet.getByTestId('copy-target').filter({hasText: `Copy from ${suffix}`})).toHaveCount(0);
    expect(await groupsStandOut(sheet)).toBe(true);
});

test('without network the forms are not available', async ({page, context}) => {
    await signIn(page);
    await page.goto('/vocabulary');
    await expect(page.getByTestId('add-word')).toBeEnabled();

    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));

    await expect(page.getByTestId('offline-note')).toBeVisible();
    await expect(page.getByTestId('add-word')).toBeDisabled();
    await expect(page.getByTestId('add-category')).toBeDisabled();
    await context.setOffline(false);
});

test('the question mark next to the learning switch explains it', async ({page}) => {
    await signIn(page);
    await page.goto('/words/new');
    await expect(page.getByTestId('word-learning-hint')).toHaveCount(0);

    await page.getByTestId('word-learning-help').click();

    await expect(page.getByTestId('word-learning-hint')).toContainText('comes first in Learn new');
    await page.keyboard.press('Escape');
    await expect(page.getByTestId('word-learning-hint')).toHaveCount(0);
    await expect(page.getByTestId('word-term-input')).toBeVisible();
});

test('a failed undo shows why', async ({page, context}, info) => {
    await signIn(page, 'bob');
    await createCategory(page, `Undo offline ${info.project.name}`);
    await addWord(page, 'πίνω', 'пить');
    await page.getByTestId('word-row').click({button: 'right'});
    await page.getByTestId('word-delete').click();
    await expect(page.getByTestId('word-row')).toHaveCount(0);
    await context.setOffline(true);

    await page.getByTestId('toast-undo').click();

    await expect(page.getByTestId('toast')).toContainText('No connection');
    await context.setOffline(false);
});

test('a word added with Start learning is Learning, and the switch keeps its place for the next word', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await createCategory(page, `Switch ${info.project.name}`);
    await page.getByTestId('category-add-word').click();
    await expect(page.getByTestId('word-learning')).not.toBeChecked();
    await page.getByTestId('word-term-input').fill('τρέχω');
    await page.getByTestId('word-translation-input').fill('бежать');

    // act
    await page.getByTestId('word-learning').check();
    await page.getByTestId('word-save').click();

    // assert
    await expect(page.getByTestId('word-row').filter({hasText: 'τρέχω'})).toContainText('Learning');
    await page.getByTestId('category-add-word').click();
    await expect(page.getByTestId('word-learning')).toBeChecked();
});

test('the edit screen of a word has no learning switch', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await createCategory(page, `No switch ${info.project.name}`);
    await addWord(page, 'γράφω', 'писать');

    // act
    await page.getByTestId('word-row').click();

    // assert
    await expect(page.getByTestId('word-term-input')).toHaveValue('γράφω');
    await expect(page.getByTestId('word-learning')).toHaveCount(0);
});

test('Don\'t learn this word pauses a new word, and Start learning brings it back', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await createCategory(page, `Pause ${info.project.name}`);
    await addWord(page, 'κολυμπάω', 'плавать');
    const row = page.getByTestId('word-row');

    // act
    await row.click({button: 'right'});
    await page.getByTestId('word-pause').click();

    // assert
    await expect(row).toContainText('Paused');

    // act
    await row.click({button: 'right'});

    // assert
    await expect(page.getByTestId('word-pause')).toHaveCount(0);
    await page.getByTestId('word-start').click();
    await expect(row).toContainText('Learning');
});

test('a word started by hand shows Learning without a toast, and its reset shows New again', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await createCategory(page, `Start ${info.project.name}`);
    await addWord(page, 'κοιμάμαι', 'спать');
    const row = page.getByTestId('word-row');

    // act
    await row.click({button: 'right'});
    await page.getByTestId('word-start').click();

    // assert
    await expect(row).toContainText('Learning');

    // act
    await row.click({button: 'right'});

    // assert
    await expect(page.getByTestId('word-menu')).toBeVisible();
    await expect(page.getByTestId('word-start')).toHaveCount(0);
    await expect(page.getByTestId('toast')).toHaveCount(0);

    // act
    await page.getByTestId('word-reset').click();

    // assert
    await expect(row).toContainText('New');
});

test('without a voice for the language the listen buttons are disabled', async ({page}) => {
    await page.addInitScript(() => {
        if (window.SpeechSynthesis !== undefined) {
            SpeechSynthesis.prototype.getVoices = () => [];
        }
    });
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('category-row').filter({hasText: 'Greetings'}).click();

    await expect(page.getByTestId('word-row').first().getByRole('button', {name: 'Listen'})).toBeDisabled();
});

test('a tap on a word opens its form', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    await createCategory(page, `Tap ${info.project.name}`);
    await addWord(page, 'τρώω', 'есть');

    // act
    await page.getByTestId('word-row').click();

    // assert
    await expect(page).toHaveURL(/\/words\/\d+\/edit$/);
    await expect(page.getByTestId('word-term-input')).toHaveValue('τρώω');
});

test('the actions of a category are in its menu, not on the screen', async ({page}, info) => {
    // arrange
    const name = `Actions ${info.project.name}`;
    await signIn(page, 'bob');
    await createCategory(page, name);
    await expect(page.getByTestId('edit-category')).toHaveCount(0);

    // act
    await page.getByTestId('category-actions').click();

    // assert
    const menu = page.getByTestId('category-menu');
    await expect(menu).toContainText('Greek · 0 words');
    const items = await menu.locator('[data-testid]').evaluateAll((nodes) => nodes.map((node) => node.dataset.testid));
    expect(items).toEqual(['edit-category', 'copy-category', 'category-import', 'export', 'reset-category', 'clear-category', 'delete-category']);
});

test('a category is copied with its words', async ({page}, info) => {
    // arrange
    const name = `Copy ${info.project.name}`;
    await signIn(page, 'bob');
    await createCategory(page, name);
    await addWord(page, 'γράφω', 'писать');
    const original = page.url();

    // act
    await page.getByTestId('category-actions').click();
    await page.getByTestId('copy-category').click();

    // assert
    await expect(page).not.toHaveURL(original);
    await expect(page.getByText(`${name} (2)`)).toBeVisible();
    await expect(page.getByTestId('word-row')).toHaveText([/γράφω/]);
});

test('with a voice for the language the listen buttons work', async ({page}, info) => {
    await page.addInitScript(() => {
        if (window.SpeechSynthesis !== undefined) {
            const voice = {lang: 'el-GR', localService: true, name: 'Greek', voiceURI: 'greek', default: true};
            SpeechSynthesis.prototype.getVoices = () => [voice];
        }
    });
    await signIn(page, 'bob');
    await createCategory(page, `Voiced ${info.project.name}`);
    await addWord(page, 'μιλάω', 'говорить');

    await expect(page.getByTestId('word-row').getByRole('button', {name: 'Listen'})).toBeEnabled();
});

test('the word form shows the category icon, and its category list checks the chosen one', async ({page}, info) => {
    // arrange
    const name = `Icon row ${info.project.name}`;
    await signIn(page, 'bob');
    await createCategory(page, name);
    await addWord(page, 'διαβάζω', 'читать');
    const icon = await categoryIcon(page, name);
    await page.getByTestId('word-row').click();

    // act
    await page.getByTestId('word-category').click();

    // assert
    await expect(page.getByTestId('word-category').locator('img')).toHaveAttribute('src', icon);
    const choice = page.getByTestId('category-choice').filter({hasText: name});
    await expect(choice.locator('img')).toHaveAttribute('src', icon);
    await expect(choice).toBeChecked();
    expect(await groupsStandOut(page.getByTestId('category-picker'))).toBe(true);
});

test('the category row of the word form is as high as its other rows', async ({page}) => {
    // arrange
    await signIn(page, 'bob');

    // act
    await page.goto('/words/new');

    // assert
    const category = await page.getByTestId('word-category').boundingBox();
    const example = await page.getByTestId('add-example').boundingBox();
    expect(category.height).toBe(example.height);
});

test('a category name in Vocabulary starts where Add category does', async ({page}) => {
    // arrange
    await signIn(page, 'bob');

    // act
    await page.goto('/vocabulary');

    // assert
    const category = await page.getByTestId('category-row').getByText('Animals', {exact: true}).boundingBox();
    const add = await page.getByTestId('add-category').getByText('Add category', {exact: true}).boundingBox();
    expect(category.x).toBe(add.x);
});

test('the letters of a category with no icon fill the column of row icons', async ({page}, info) => {
    // arrange
    const name = `Letters ${info.project.name}`;
    await signIn(page, 'bob');
    await seedCategory(page, name, []);

    // act
    await page.goto('/vocabulary');

    // assert
    const row = page.getByTestId('category-row').filter({hasText: name});
    const letters = await row.getByTestId('icon-letters').boundingBox();
    const column = await row.getByTestId('icon-letters').locator('..').boundingBox();
    expect({width: letters.width, height: letters.height}).toEqual({width: column.width, height: column.width});
});

test('a duplicate chip is 36px high', async ({page}, info) => {
    // arrange
    const name = `Dup low ${info.project.name}`;
    await signIn(page, 'bob');
    await seedCategory(page, name, [['τρέχω', 'бегать']]);
    await page.goto('/words/new');

    // act
    await page.getByTestId('word-term-input').fill('τρέχω');

    // assert
    const chip = await page.getByTestId('duplicate-chip').filter({hasText: name}).boundingBox();
    expect(chip.height).toBe(36);
});

test('a new word with no last category starts in the first of My categories', async ({page}, info) => {
    // arrange
    await signIn(page, 'bob');
    const name = `0 Default ${info.project.name}`;
    const id = await seedCategory(page, name, []);
    await page.goto('/vocabulary');
    await expect(page.getByTestId('own-section')).toContainText(name);

    // act
    await page.goto('/words/new');

    // assert
    await expect(page.getByTestId('word-category')).toContainText(name);
    await removeCategory(page, id);
});

test('a new category keeps the icon chosen in the search', async ({page}, info) => {
    // arrange
    const name = `Pets ${info.project.name}`;
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('add-category').click();
    await page.getByTestId('category-name').fill(name);
    await page.getByTestId('icon-search').fill('kitten');

    // act
    await page.getByTestId('icon-cat').click();
    await page.getByTestId('category-save').click();

    // assert
    await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
    await page.goto('/vocabulary');
    const row = page.getByTestId('category-row').filter({hasText: name});
    await expect(row.locator('img')).toHaveAttribute('src', /cat\.svg$/);
    await expect(row).toContainText('0 words');
});

test('the language filter goes back to all languages, and a language card has its name above', async ({page}, info) => {
    // arrange
    const [code, language] = info.project.name === 'iphone' ? ['it', 'Italian'] : ['de', 'German'];
    await signIn(page);
    await seedCategory(page, `Other ${info.project.name}`, [], code);
    await page.goto('/vocabulary');
    await page.getByTestId('filter-lang').click();
    await page.getByTestId('lang-el').click();
    await expect(page.getByTestId('lang-section').filter({hasText: language})).toHaveCount(0);

    // act
    await page.getByTestId('filter-lang').click();
    await page.getByTestId('lang-all').click();

    // assert
    await expect(page.getByTestId('filter-lang')).toContainText('All languages');
    await expect(page.getByTestId('lang-section').filter({hasText: language})).toBeVisible();
    await expect(page.getByTestId('library-section').getByTestId('lang-section').filter({hasText: 'Greek'})).toBeVisible();
});

test('a new category starts with the language of the Vocabulary filter', async ({page}, info) => {
    // arrange
    const [code, language] = info.project.name === 'iphone' ? ['nl', 'Dutch'] : ['pl', 'Polish'];
    await signIn(page);
    await seedCategory(page, `Start ${info.project.name}`, [], code);
    await page.goto('/vocabulary');
    await page.getByTestId('filter-lang').click();
    await page.getByTestId(`lang-${code}`).click();

    // act
    await page.getByTestId('add-category').click();

    // assert
    await expect(page.getByTestId('category-lang')).toContainText(language);
});

test('the language sheet finds a language by its own name and takes any language code', async ({page}) => {
    // arrange
    await signIn(page);
    await page.goto('/vocabulary');
    await page.getByTestId('add-category').click();
    await page.getByTestId('category-lang').click();
    await page.getByTestId('lang-search').fill('ελλ');
    await expect(page.getByTestId('lang-el')).toContainText('Ελληνικά');
    await expect(page.getByTestId('lang-en')).toHaveCount(0);

    // act
    await page.getByTestId('lang-other-input').fill('pt-br');
    await page.getByTestId('lang-other').click();

    // assert
    await expect(page.getByTestId('category-lang')).toContainText('Brazilian Portuguese');
});

test('My categories stand above Built-in, each split by language', async ({page}, info) => {
    // arrange
    const name = `Zeta own ${info.project.name}`;
    await signIn(page);
    await seedCategory(page, name, []);

    // act
    await page.goto('/vocabulary');

    // assert
    const own = page.getByTestId('own-section');
    const library = page.getByTestId('library-section');
    await expect(own).toContainText('My categories');
    await expect(own.getByTestId('lang-section').filter({hasText: 'Greek'})).toContainText(name);
    await expect(library).toContainText('Built-in');
    await expect(library.getByTestId('lang-section').filter({hasText: 'Greek'})).toContainText('Animals');
    await expect(library).not.toContainText(name);
    const ownBox = await own.boundingBox();
    const libraryBox = await library.boundingBox();
    expect(ownBox.y).toBeLessThan(libraryBox.y);
});

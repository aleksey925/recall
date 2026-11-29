const {expect, test} = require('@playwright/test');

const {seedCategory} = require('../support/api');
const {signIn} = require('../support/session');

test('search finds words by accents, typos and works offline', async ({page, context}, info) => {
    await signIn(page);
    const tag = info.project.name === 'desktop' ? 'αγαπώ' : 'αγαπάω';
    await seedCategory(page, `Search ${info.project.name}`, [[tag, 'любить']]);
    await page.reload();
    await page.goto('/vocabulary');
    await page.getByTestId('search-open').click();

    const plain = info.project.name === 'desktop' ? 'αγαπω' : 'αγαπαω';
    await page.getByTestId('search-input').fill(plain);
    await expect(page.getByTestId('search-hit').first()).toContainText(tag);

    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));
    await page.getByTestId('search-input').fill('любит');
    await expect(page.getByTestId('search-hit').first()).toContainText('любить');

    await page.getByTestId('search-hit').first().click();
    await expect(page.getByTestId('word-term-input')).toHaveValue(tag);
    await context.setOffline(false);
});

test('a search hit shows its category by name, without the language code', async ({page}, info) => {
    // arrange
    const name = `Hit ${info.project.name}`;
    await signIn(page);
    await seedCategory(page, name, [['καρέκλα', 'стул']]);
    await page.goto('/search');

    // act
    await page.getByTestId('search-input').fill('καρέκλα');

    // assert
    const hit = page.getByTestId('search-hit').filter({hasText: name});
    await expect(hit).toContainText('καρέκλα');
    await expect(hit).not.toContainText('EL');
});

test('nothing found offers to add the word', async ({page}) => {
    await signIn(page);
    await page.goto('/search');

    await page.getByTestId('search-input').fill('ξκψζθ');

    await expect(page.getByTestId('search-empty')).toBeVisible();
    await page.getByTestId('search-add').click();
    await expect(page).toHaveURL(/\/words\/new\?term=/);
    await expect(page.getByTestId('word-term-input')).toHaveValue('ξκψζθ');
});

test('closing the search goes back instead of adding a step', async ({page}) => {
    await signIn(page);
    await page.getByTestId('tab-vocabulary').click();
    await page.getByTestId('search-open').click();

    await page.getByTestId('search-close').click();
    await expect(page).toHaveURL(/\/vocabulary$/);
    await page.goBack();

    await expect(page.getByTestId('main')).toBeVisible();
});

test('a tap on Search words opens the search with the same field focused, so the keyboard stays open', async ({page}) => {
    // arrange
    await signIn(page);
    await page.getByTestId('tab-vocabulary').click();
    await page.evaluate(() => {
        window.focused = [];
        document.addEventListener('focusin', (e) => window.focused.push(e.target.dataset.testid));
    });

    // act
    await page.getByTestId('search-open').click();

    // assert
    await expect(page.getByTestId('search-input')).toBeFocused();
    expect(await page.evaluate(() => window.focused)).toEqual(['search-open']);
});

test('typing into Search words opens the search once with the letters typed', async ({page}) => {
    // arrange
    await signIn(page);
    await page.getByTestId('tab-vocabulary').click();
    await page.getByTestId('search-open').focus();

    // act
    await page.keyboard.type('νερ');

    // assert
    await expect(page).toHaveURL(/\/search/);
    await expect(page.getByTestId('search-input')).toHaveValue('νερ');
    await expect(page.getByTestId('search-input')).toBeFocused();
    await page.getByTestId('search-close').click();
    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('going forward to a closed search brings its query back', async ({page}) => {
    // arrange
    await signIn(page);
    await page.getByTestId('tab-vocabulary').click();
    await page.getByTestId('search-open').click();
    await page.getByTestId('search-input').fill('νερό');
    await expect(page).toHaveURL(/q=/);
    await page.getByTestId('search-close').click();
    await expect(page).toHaveURL(/\/vocabulary$/);

    // act
    await page.goForward();

    // assert
    await expect(page.getByTestId('search-input')).toHaveValue('νερό');
});

test('closing the search leaves an empty Search words field without focus', async ({page}) => {
    // arrange
    await signIn(page);
    await page.getByTestId('tab-vocabulary').click();
    await page.getByTestId('search-open').click();
    await page.getByTestId('search-input').fill('νερό');

    // act
    await page.getByTestId('search-close').click();

    // assert
    await expect(page.getByTestId('search-open')).toHaveValue('');
    await expect(page.getByTestId('search-open')).not.toBeFocused();
});

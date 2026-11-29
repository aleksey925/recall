const {expect} = require('@playwright/test');

async function speak(page, code) {
    await page.getByTestId('first-language-more').click();
    await page.getByTestId('lang-search').fill(code);
    await page.getByTestId('lang-sheet').getByTestId(`lang-${code}`).click();
    await page.getByTestId('first-language-continue').click();
    await expect(page.getByTestId('first-language')).toHaveCount(0);
}

async function signIn(page, user = 'alice', password = user) {
    await page.goto('/login');
    await page.getByLabel('Username').fill(user);
    await page.getByLabel('Password').fill(password);
    await page.getByRole('button', {name: 'Sign in'}).click();
    await expect(page).not.toHaveURL(/\/login/);
    const first = page.getByTestId('first-language');
    await expect(first.or(page.locator('[data-screen]').first())).toBeVisible();
    if (await first.isVisible()) {
        await speak(page, 'ru');
    }
}

module.exports = {signIn, speak};

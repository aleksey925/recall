const {expect} = require('@playwright/test');

async function signIn(page, user = 'alice', password = user) {
    await page.goto('/login');
    await page.getByLabel('Username').fill(user);
    await page.getByLabel('Password').fill(password);
    await page.getByRole('button', {name: 'Sign in'}).click();
    await expect(page).not.toHaveURL(/\/login/);
}

module.exports = {signIn};

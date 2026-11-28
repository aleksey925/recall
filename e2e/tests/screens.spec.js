const path = require('path');

const {expect, test} = require('@playwright/test');

const {seedCategory} = require('../support/api');
const {signIn} = require('../support/session');

const screens = ['/', '/vocabulary', '/menu', '/settings', '/search?q=λέξη', '/choose', '/import', '/words/new', '/study/learn'];

test.describe('key screens fit narrow and wide phones in both themes', () => {
    test.skip(({isMobile}) => isMobile, 'one run is enough');

    for (const width of [375, 430]) {
        for (const theme of ['light', 'dark']) {
            test(`${width} px, ${theme}`, async ({browser}) => {
                const context = await browser.newContext({viewport: {width, height: 844}, colorScheme: theme});
                const page = await context.newPage();
                await signIn(page, 'alice');
                const id = await seedCategory(page, `Screens ${width} ${theme}`, [['λέξη', 'слово с длинным переводом для проверки']]);
                await page.reload();
                for (const target of [...screens, `/vocabulary/${id}`]) {
                    await page.goto(target);
                    await page.waitForTimeout(300);
                    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
                    expect(overflow, `${target} scrolls sideways`).toBeLessThanOrEqual(0);
                    const name = `${width}-${theme}-${target.replace(/[^a-z0-9]+/gi, '_')}.png`;
                    await page.screenshot({path: path.join(__dirname, '..', 'screenshots', name)});
                }
                await context.close();
            });
        }
    }
});

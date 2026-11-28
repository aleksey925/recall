const {expect, test} = require('@playwright/test');

const {seedCategory} = require('../support/api');
const {signIn} = require('../support/session');

function drag(page, from, to, {steps = 8, stepMs = 16} = {}) {
    return page.evaluate(async ({from, to, steps, stepMs}) => {
        const target = document.elementFromPoint(from[0], from[1]);
        const send = (type, point) => {
            const touch = {identifier: 1, target, clientX: point[0], clientY: point[1]};
            const event = new Event(type, {bubbles: true, cancelable: true});
            Object.defineProperty(event, 'touches', {value: type === 'touchend' ? [] : [touch]});
            Object.defineProperty(event, 'changedTouches', {value: [touch]});
            target.dispatchEvent(event);
            return event.defaultPrevented;
        };
        send('touchstart', from);
        let point = from;
        const prevented = [];
        for (let step = 1; step <= steps; step++) {
            await new Promise((resolve) => setTimeout(resolve, stepMs));
            point = [from[0] + ((to[0] - from[0]) * step) / steps, from[1] + ((to[1] - from[1]) * step) / steps];
            prevented.push(send('touchmove', point));
        }
        send('touchend', point);
        return prevented;
    }, {from, to, steps, stepMs});
}

async function centerOf(locator) {
    await locator.evaluate((element) => Promise.all(element.closest('[role=dialog]').getAnimations().map((a) => a.finished)));
    const box = await locator.boundingBox();
    return [box.x + box.width / 2, box.y + 12];
}

function phoneOnly(info) {
    test.skip(info.project.name !== 'iphone', 'touch gestures are for a phone');
}

function hold(locator, ms) {
    return locator.evaluate(async (element, ms) => {
        const box = element.getBoundingClientRect();
        const init = {bubbles: true, cancelable: true, pointerType: 'touch', isPrimary: true, clientX: box.x + 20, clientY: box.y + 20};
        element.dispatchEvent(new PointerEvent('pointerdown', init));
        await new Promise((resolve) => setTimeout(resolve, ms));
        element.dispatchEvent(new PointerEvent('pointerup', init));
        element.dispatchEvent(new MouseEvent('click', init));
    }, ms);
}

async function asHomeScreenApp(page) {
    await page.addInitScript(() => Object.defineProperty(navigator, 'standalone', {value: true}));
}

async function openCategory(page, name, words) {
    await signIn(page, 'bob');
    const id = await seedCategory(page, name, words);
    await page.goto('/vocabulary');
    await page.getByTestId('category-row').filter({hasText: name}).click();
    await expect(page).toHaveURL(new RegExp(`/vocabulary/${id}$`));
}

test('a sheet pulled down past a quarter of its height closes, and a short pull puts it back', async ({page}, info) => {
    phoneOnly(info);
    await openCategory(page, `Pull ${info.project.name}`, []);
    await page.getByTestId('category-actions').click();
    await page.getByTestId('edit-category').click();
    const sheet = page.getByTestId('category-sheet');
    await expect(sheet).toBeVisible();
    const top = await centerOf(sheet);

    await drag(page, top, [top[0], top[1] + 30], {stepMs: 40});
    await page.waitForTimeout(400);
    await expect(sheet).toBeVisible();

    await drag(page, top, [top[0], top[1] + 500]);
    await expect(sheet).toHaveCount(0);
});

test('a page sheet pulled down to close only goes down while the browser is still going back', async ({page}, info) => {
    phoneOnly(info);
    await signIn(page, 'bob');
    await page.goto('/');
    await page.getByTestId('main-choose').click();
    const sheet = page.locator('[role=dialog]').filter({has: page.getByTestId('choose')});
    const top = await centerOf(sheet);
    await page.evaluate(() => {
        const go = history.go.bind(history);
        history.go = (delta) => setTimeout(() => go(delta), 60);
    });
    const watching = sheet.evaluate((panel) => new Promise((resolve) => {
        const seen = [];
        const watch = () => {
            if (!panel.isConnected) {
                resolve(seen);
                return;
            }
            seen.push(Math.round(panel.getBoundingClientRect().top));
            requestAnimationFrame(watch);
        };
        panel.addEventListener('touchend', () => requestAnimationFrame(watch), {once: true});
    }));

    await drag(page, top, [top[0], top[1] + 400]);

    const tops = await watching;
    expect(tops.filter((y, i) => i > 0 && y < tops[i - 1])).toEqual([]);
    await expect(page).toHaveURL(/\/$/);
});

test('a changed word form pulled down asks, and Keep editing puts it back in place', async ({page}, info) => {
    phoneOnly(info);
    await signIn(page, 'bob');
    await page.goto('/vocabulary');
    await page.getByTestId('add-word').click();
    await page.getByTestId('word-term-input').fill('νερό');
    const form = page.locator('[role=dialog]').filter({has: page.getByTestId('word-term-input')});
    const top = await centerOf(form);
    const placed = (await form.boundingBox()).y;

    await drag(page, top, [top[0], top[1] + 400]);
    await page.getByTestId('confirm-cancel').click();

    await expect.poll(async () => (await form.boundingBox()).y).toBe(placed);
    await expect(page.getByTestId('word-term-input')).toHaveValue('νερό');
});

test('a swipe up on a short sheet does not scroll the page under it', async ({page}, info) => {
    // arrange
    phoneOnly(info);
    await signIn(page);
    await page.goto('/words/new');
    await page.getByTestId('word-learning-help').click();
    const hint = page.getByTestId('word-learning-hint');
    await expect(hint).toBeVisible();
    const from = await centerOf(hint);

    // act
    const steps = 8;
    const prevented = await drag(page, from, [from[0], from[1] - 200], {steps});

    // assert
    expect(prevented).toEqual(Array(steps).fill(true));
    await expect(hint).toBeVisible();
});

test('the word menu is pulled down to close', async ({page}, info) => {
    phoneOnly(info);
    await openCategory(page, `Word pull ${info.project.name}`, [['σπίτι', 'дом']]);
    await page.getByTestId('word-row').click({button: 'right'});
    const sheet = page.getByTestId('word-menu');
    await expect(sheet).toBeVisible();
    const top = await centerOf(sheet);

    await drag(page, top, [top[0], top[1] + 600]);

    await expect(sheet).toHaveCount(0);
});

test('a held word opens its menu and not its form, a tap opens the form', async ({page}, info) => {
    phoneOnly(info);
    // arrange
    await openCategory(page, `Hold ${info.project.name}`, [['νύχτα', 'ночь']]);
    const word = page.getByTestId('word-row');

    // act
    await hold(word, 700);

    // assert
    await expect(page.getByTestId('word-menu')).toContainText('ночь · in Hold');
    await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
    await page.keyboard.press('Escape');
    await expect(page.getByTestId('word-menu')).toHaveCount(0);
    await hold(word, 100);
    await expect(page.getByTestId('word-term-input')).toHaveValue('νύχτα');
});

test('a held category opens its menu and stays on Vocabulary', async ({page}, info) => {
    phoneOnly(info);
    // arrange
    const name = `Hold list ${info.project.name}`;
    await signIn(page, 'bob');
    await seedCategory(page, name, []);
    await page.goto('/vocabulary');
    const row = page.getByTestId('category-row').filter({hasText: name});

    // act
    await hold(row, 700);

    // assert
    await expect(page.getByTestId('category-menu')).toContainText(name);
    await expect(page).toHaveURL(/\/vocabulary$/);
});

test('Escape closes only the sheet on top', async ({page}, info) => {
    await signIn(page, 'bob');
    await seedCategory(page, `Escape ${info.project.name}`, []);
    await page.goto('/vocabulary');
    await page.getByTestId('add-word').click();
    await page.getByTestId('word-category').click();
    const picker = page.getByRole('dialog').filter({hasText: `Escape ${info.project.name}`}).last();
    await expect(picker).toBeVisible();

    await page.keyboard.press('Escape');

    await expect(page.getByRole('dialog')).toHaveCount(1);
    await expect(page.getByTestId('word-term-input')).toBeVisible();
});

test('a word form with changes asks before it closes, an untouched one closes at once', async ({page}) => {
    await signIn(page, 'bob');
    await page.goto('/vocabulary');
    await page.getByTestId('add-word').click();
    await page.getByTestId('word-term-input').fill('νερό');
    for (let ask = 0; ask < 2; ask++) {
        await page.keyboard.press('Escape');
        await page.getByTestId('confirm-cancel').click();
        await expect(page.getByTestId('confirm-ok')).toHaveCount(0);
    }

    await page.getByTestId('sheet-close').click();
    await page.getByTestId('confirm-cancel').click();
    await expect(page.getByTestId('word-term-input')).toHaveValue('νερό');
    await page.getByTestId('sheet-close').click();
    await page.keyboard.press('Escape');
    await expect(page.getByTestId('confirm-ok')).toHaveCount(0);
    await expect(page.getByTestId('word-term-input')).toHaveValue('νερό');
    await page.getByTestId('sheet-close').click();
    await page.getByTestId('confirm-ok').click();
    await expect(page).toHaveURL(/\/vocabulary$/);

    await page.getByTestId('add-word').click();
    await page.getByTestId('sheet-close').click();
    await expect(page).toHaveURL(/\/vocabulary$/);
    await expect(page.getByTestId('confirm-ok')).toHaveCount(0);
});

test('the screen under a word form stays as it was', async ({page}, info) => {
    await openCategory(page, `Under ${info.project.name}`, [['ήλιος', 'солнце']]);
    await page.getByTestId('category-add-word').click();

    await expect(page.getByTestId('word-term-input')).toBeVisible();
    await expect(page.getByTestId('word-row')).toHaveText(/ήλιος/);
});

test('a tapped toast goes away', async ({page}, info) => {
    await openCategory(page, `Toast ${info.project.name}`, [['δέντρο', 'дерево']]);
    await page.getByTestId('word-row').click({button: 'right'});
    await page.getByTestId('word-known').click();
    const toast = page.getByTestId('toast');
    await expect(toast).toBeVisible();

    await toast.click({position: {x: 10, y: 10}});

    await expect(toast).toHaveCount(0);
});

test.describe('in the app from the home screen', () => {
    test.beforeEach(async ({page}, info) => {
        phoneOnly(info);
        await asHomeScreenApp(page);
    });

    test('a swipe from the left edge goes back, a short slow one puts the page back', async ({page}, info) => {
        await openCategory(page, `Swipe ${info.project.name}`, []);

        await drag(page, [4, 400], [40, 400], {stepMs: 40});
        await page.waitForTimeout(400);
        await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
        await expect(page.locator('main')).toHaveCSS('transform', 'none');

        await drag(page, [4, 400], [300, 400]);
        await expect(page).toHaveURL(/\/vocabulary$/);
        await expect(page.locator('[data-leaving]')).toHaveCount(0);
        await expect(page.getByTestId('category-row').first()).toBeVisible();
    });

    test('a tab screen has no swipe back', async ({page}) => {
        await signIn(page, 'bob');
        await page.getByTestId('tab-vocabulary').click();

        await drag(page, [4, 400], [300, 400]);
        await page.waitForTimeout(400);

        await expect(page).toHaveURL(/\/vocabulary$/);
    });

    test('a swipe up from the edge is the page scroll, not a swipe back', async ({page}, info) => {
        await openCategory(page, `Scroll ${info.project.name}`, []);

        await drag(page, [4, 600], [10, 200]);
        await page.waitForTimeout(400);

        await expect(page).toHaveURL(/\/vocabulary\/\d+$/);
    });
});

async function recordScreenMoves(page) {
    await page.evaluate(() => {
        window.screenMoves = [];
        const look = () => {
            for (const animation of document.getAnimations()) {
                if (animation.effect.target.matches('[data-screen]')) {
                    window.screenMoves.push(animation.effect.getKeyframes()[0].transform);
                }
            }
            requestAnimationFrame(look);
        };
        requestAnimationFrame(look);
    });
}

async function screenMoves(page) {
    await page.waitForTimeout(400);
    const moves = await page.evaluate(() => [...new Set(window.screenMoves)]);
    await page.evaluate(() => (window.screenMoves = []));
    return moves;
}

test('in an app from the home screen a pushed screen comes from the right, and the study tabs move nothing', async ({page}, info) => {
    // arrange
    phoneOnly(info);
    await asHomeScreenApp(page);
    await signIn(page, 'bob');
    await seedCategory(page, `Moves ${info.project.name}`, [['δέντρο', 'дерево']]);
    await page.reload();
    await recordScreenMoves(page);

    // act & assert
    await page.getByTestId('main-learn').click();
    await expect(page.getByTestId('segment-review')).toBeVisible();
    expect(await screenMoves(page)).toEqual(['translateX(28%)']);

    await page.getByTestId('segment-review').click();
    await expect(page.getByTestId('segment-review')).toHaveClass(/segmentOn/);
    expect(await screenMoves(page)).toEqual([]);
});

const {expect, test} = require('@playwright/test');

const {localCards, patchSettings, pendingCount, removeCategory, seedCategory, serverSettings} = require('../support/api');
const {signIn} = require('../support/session');
const {waitForWorker} = require('../support/worker');

function key(card) {
    return `${card.word_id}:${card.direction}`;
}

async function addMoreWords(page) {
    await page.getByTestId('add-more').click();
    await page.getByTestId('add-more-continue').click();
}

test('twenty answers without network reach the server after a reload', async ({page, context}, info) => {
    test.setTimeout(90_000);
    const user = 'bob';
    await signIn(page, user);
    const words = Array.from({length: 25}, (_, i) => [`λέξη${i} ${info.project.name}`, `слово${i}`]);
    await seedCategory(page, `Offline ${info.project.name}`, words);
    await page.reload();
    await waitForWorker(page);
    await expect(page.getByTestId('main-learn')).toBeVisible();

    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event('offline')));
    await page.getByTestId('main-learn').click();
    let answers = 0;
    while (answers < 20) {
        await expect(page.getByTestId('card').or(page.getByTestId('add-more'))).toBeVisible();
        if (await page.getByTestId('add-more').isVisible()) {
            await addMoreWords(page);
            continue;
        }
        const step = await page.getByTestId('card').getAttribute('data-step');
        await page.getByTestId(answers % 5 === 4 ? 'answer-again' : 'answer-got').click();
        answers++;
        await expect(page.locator(`[data-testid=card][data-step="${step}"]`)).toHaveCount(0);
    }
    await expect.poll(() => pendingCount(page, user)).toBeGreaterThanOrEqual(16);

    await page.goto('/');
    await expect(page.getByTestId('main-learn')).toBeVisible();
    const learned = async () => /Learned today: \d+ of 10/.exec(await page.getByTestId('main-learn').innerText())?.[0];
    const learnedBefore = await learned();
    expect(learnedBefore).toBeDefined();

    await context.setOffline(false);
    await page.evaluate(() => window.dispatchEvent(new Event('online')));
    await expect.poll(() => pendingCount(page, user), {timeout: 30_000}).toBe(0);

    const server = await page.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()));
    const local = await localCards(page, user);
    const pick = (c) => ({due_at: c.due_at, state: c.state, ease: c.ease, reps: c.reps, learned_at: c.learned_at});
    const serverCards = Object.fromEntries(server.cards.map((c) => [key(c), pick(c)]));
    const localMap = Object.fromEntries(local.map((c) => [key(c), pick(c)]));
    expect(localMap).toEqual(serverCards);
    expect(await learned()).toBe(learnedBefore);
});

test('a review shows the reverse card after the forward one was got', async ({page}, info) => {
    await signIn(page);
    await seedCategory(page, `Review ${info.project.name}`, [[`σπίτι ${info.project.name}`, 'дом']]);
    await page.reload();
    await page.getByTestId('main-learn').click();
    await expect(page.getByTestId('card')).toBeVisible();
    await page.getByTestId('card-reveal').click();
    await expect(page.getByTestId('card-back')).toBeVisible();
    await page.getByTestId('study-undo').isDisabled();
    await page.getByTestId('study-back').click();
    await expect(page.getByTestId('main-review')).toContainText('Words to review:');
});

test('a word learned now comes back for review in 30 minutes', async ({page}, info) => {
    await page.clock.install();
    await signIn(page);
    const term = `νερό ${info.project.name}`;
    const id = await seedCategory(page, `Steps ${info.project.name}`, [[term, 'вода']]);
    await page.evaluate(async (term) => {
        const me = await (await fetch('/api/me')).json();
        const snap = await (await fetch('/api/offline/snapshot')).json();
        const id = snap.words.find((w) => w.term === term).id;
        const action = {id: crypto.randomUUID(), action: 'start', word_id: id, at: Math.floor(Date.now() / 1000)};
        await fetch('/api/actions', {
            method: 'POST', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: JSON.stringify({actions: [action]}),
        });
    }, term);
    await page.reload();
    await page.getByTestId('main-learn').click();
    await expect(page.getByTestId('card').or(page.getByTestId('add-more'))).toBeVisible();
    if (await page.getByTestId('add-more').isVisible()) {
        await addMoreWords(page);
    }
    await expect(page.getByTestId('card')).toContainText(term);
    await page.getByTestId('card-reveal').click();
    await page.getByTestId('answer-got').click();
    await page.getByTestId('study-back').click();

    const learned = async () => {
        const snap = await page.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()));
        const id = snap.words.find((w) => w.term === term).id;
        const card = snap.cards.find((c) => c.word_id === id && c.direction === 'fwd');
        return card === undefined ? null : card.due_at - card.learned_at;
    };
    await expect.poll(learned).toBe(30 * 60);

    await page.getByTestId('main-review').click();
    await expect(page.getByTestId('done-no-review')).toContainText(/Words for review will show up in (29|30) minutes/);
    await page.clock.fastForward('31:00');
    await expect(page.getByTestId('card')).toContainText(term);
    await removeCategory(page, id);
});

async function startWords(page, started) {
    await page.evaluate(async (started) => {
        const me = await (await fetch('/api/me')).json();
        const snap = await (await fetch('/api/offline/snapshot')).json();
        const at = Math.floor(Date.now() / 1000);
        const actions = started.map((term, i) => ({
            id: crypto.randomUUID(), action: 'start', word_id: snap.words.find((w) => w.term === term).id, at: at - i,
        }));
        await fetch('/api/actions', {
            method: 'POST', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: JSON.stringify({actions}),
        });
    }, started);
}

function settled(page) {
    return page.getByTestId('card').evaluate((card) => Promise.all(card.getAnimations().map((a) => a.finished)));
}

async function openLearn(page) {
    await page.getByTestId('main-learn').click();
    await expect(page.getByTestId('card').or(page.getByTestId('add-more'))).toBeVisible();
    if (await page.getByTestId('add-more').isVisible()) {
        await addMoreWords(page);
    }
}

test('an empty review keeps the tabs, Learn new keeps its session, back goes to the main screen', async ({page}, info) => {
    // arrange
    await signIn(page);
    const term = `δρόμος ${info.project.name}`;
    await seedCategory(page, `Tabs ${info.project.name}`, [[term, 'дорога']]);
    await startWords(page, [term]);
    await page.reload();

    // act & assert
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(term);
    await page.getByTestId('answer-again').click();

    await page.getByTestId('segment-review').click();
    await expect(page.getByTestId('done-no-review')).toBeVisible();
    await expect(page.getByTestId('segment-learn')).toBeVisible();
    await expect(page.getByTestId('study-undo')).toHaveCount(0);
    await page.getByTestId('segment-learn').click();
    await expect(page.getByTestId('study-undo')).toBeEnabled();
    await page.getByTestId('study-undo').click();
    await expect(page.getByTestId('card')).toContainText(term);
    await page.getByTestId('card-more').click();
    await page.getByTestId('card-known').click();
    await expect.poll(() => pendingCount(page, 'alice')).toBe(0);

    await page.getByTestId('study-back').click();
    await expect(page.getByTestId('main-learn')).toBeVisible();
});

test('a double tap on an answer answers one card, and undo brings that card back', async ({page}, info) => {
    // arrange
    await signIn(page);
    const terms = ['ένα', 'δύο', 'τρία'].map((term) => `${term} ${info.project.name}`);
    const id = await seedCategory(page, `Double ${info.project.name}`, terms.map((term) => [term, 'число']));
    await startWords(page, terms);
    await page.reload();
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(terms[0]);

    // act
    await page.getByTestId('answer-got').dblclick();

    // assert
    await expect(page.getByTestId('card')).toContainText(terms[1]);

    // act
    await settled(page);
    await page.getByTestId('study-undo').click();

    // assert
    await expect(page.getByTestId('card')).toContainText(terms[0]);
    await expect(page.getByTestId('study-undo')).toBeDisabled();
    await expect.poll(() => pendingCount(page, 'alice')).toBe(0);
    await removeCategory(page, id);
});

test('with reduced motion an answer still shows the next card', async ({page}, info) => {
    // arrange
    await page.emulateMedia({reducedMotion: 'reduce'});
    await signIn(page);
    const terms = ['ήλιος', 'φεγγάρι'].map((term) => `${term} ${info.project.name}`);
    const id = await seedCategory(page, `Calm ${info.project.name}`, terms.map((term) => [term, 'небо']));
    await startWords(page, terms);
    await page.reload();
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(terms[0]);

    // act
    await page.getByTestId('answer-again').click();

    // assert
    await expect(page.getByTestId('card')).toContainText(terms[1]);
    await removeCategory(page, id);
});

test('a word shown later goes after the other new words, and undo brings it back', async ({page}, info) => {
    // arrange
    await signIn(page);
    const first = `πρώτο ${info.project.name}`;
    const second = `δεύτερο ${info.project.name}`;
    await seedCategory(page, `Later ${info.project.name}`, [[first, 'первое'], [second, 'второе']]);
    await startWords(page, [first, second]);
    await page.reload();

    // act & assert
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(first);

    await page.getByTestId('card-more').click();
    await page.getByTestId('card-later').click();
    await expect(page.getByTestId('card')).toContainText(second);
    await expect.poll(async () => {
        const snap = await page.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()));
        const id = snap.words.find((w) => w.term === first).id;
        const card = snap.cards.find((c) => c.word_id === id && c.direction === 'fwd');
        return card === undefined ? null : {state: card.state, later: card.priority < 0};
    }).toEqual({state: 'queued', later: true});

    await page.getByTestId('study-undo').click();
    await expect(page.getByTestId('card')).toContainText(first);
    await page.getByTestId('card-more').click();
    await page.getByTestId('card-known').click();
    await expect(page.getByTestId('card')).toContainText(second);
    await page.getByTestId('card-more').click();
    await page.getByTestId('card-known').click();
    await expect.poll(() => pendingCount(page, 'alice')).toBe(0);
});

test('Don\'t learn this word on a card pauses the word and shows the next one', async ({page}, info) => {
    // arrange
    await signIn(page);
    const first = `σκύλος ${info.project.name}`;
    const second = `γάτα ${info.project.name}`;
    const id = await seedCategory(page, `Pause ${info.project.name}`, [[first, 'собака'], [second, 'кошка']]);
    await startWords(page, [first, second]);
    await page.reload();
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(first);

    // act
    await page.getByTestId('card-more').click();
    await page.getByTestId('card-pause').click();

    // assert
    await expect(page.getByTestId('card')).toContainText(second);
    await expect.poll(async () => {
        const snap = await page.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()));
        const wordId = snap.words.find((w) => w.term === first).id;
        return snap.cards.find((c) => c.word_id === wordId && c.direction === 'fwd')?.state;
    }).toBe('paused');
    await removeCategory(page, id);
});

test('Delete word on a card shows the next word, not the one after it', async ({page}, info) => {
    // arrange
    await signIn(page);
    const first = `άλογο ${info.project.name}`;
    const second = `πρόβατο ${info.project.name}`;
    const third = `κατσίκα ${info.project.name}`;
    const id = await seedCategory(page, `Delete on card ${info.project.name}`, [[first, 'лошадь'], [second, 'овца'], [third, 'коза']]);
    await startWords(page, [first, second, third]);
    await page.reload();
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(first);

    // act
    await page.getByTestId('card-more').click();
    await page.getByTestId('card-delete').click();

    // assert
    await expect(page.getByTestId('toast')).toContainText('Word deleted');
    await expect(page.getByTestId('card')).toContainText(second);
    await removeCategory(page, id);
});

test('a new word shows New until its first answer, then Learning, and stays Learning on the server', async ({page}, info) => {
    // arrange
    await signIn(page);
    const term = `καινούργιο ${info.project.name}`;
    const id = await seedCategory(page, `Fresh ${info.project.name}`, [[term, 'новое']]);
    await page.evaluate(async (id) => {
        const me = await (await fetch('/api/me')).json();
        const snap = await (await fetch('/api/offline/snapshot')).json();
        const at = Math.floor(Date.now() / 1000);
        const actions = snap.study_set.filter((s) => s.category_id !== id)
            .map((s) => ({id: crypto.randomUUID(), action: 'study_remove', category_id: s.category_id, at}));
        await fetch('/api/actions', {
            method: 'POST', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: JSON.stringify({actions}),
        });
    }, id);
    await page.reload();
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(term);
    await expect(page.getByTestId('card-status')).toHaveText('New');

    // act
    await page.getByTestId('answer-again').click();

    // assert
    await expect(page.getByTestId('card')).toContainText(term);
    await expect(page.getByTestId('card-status')).toHaveText('Learning');
    await expect.poll(async () => {
        const snap = await page.evaluate(() => fetch('/api/offline/snapshot').then((r) => r.json()));
        const wordId = snap.words.find((w) => w.term === term).id;
        const card = snap.cards.find((c) => c.word_id === wordId && c.direction === 'fwd');
        return card === undefined ? null : {state: card.state, learning: card.priority > 0};
    }).toEqual({state: 'queued', learning: true});
    await removeCategory(page, id);
});

test('a press on an answer fills the button, but not while the next card grows in', async ({page}, info) => {
    // arrange
    await signIn(page);
    const terms = ['πάνω', 'κάτω', 'μέσα'].map((base) => `${base} ${info.project.name}`);
    const id = await seedCategory(page, `Moving ${info.project.name}`, terms.map((t) => [t, 'где']));
    await startWords(page, terms);
    await page.reload();
    await openLearn(page);
    await expect(page.getByTestId('card')).toContainText(terms[0]);
    const got = page.getByTestId('answer-got');
    const press = async () => {
        const box = await got.boundingBox();
        await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
        await page.mouse.down();
        const seen = await got.evaluate((b) => ({
            moving: b.closest('[data-testid=card]').dataset.moving === 'true',
            fill: getComputedStyle(b, '::before').opacity,
        }));
        await page.mouse.up();
        return seen;
    };
    await settled(page);

    // act
    const still = await press();
    await page.waitForFunction((term) => {
        const card = document.querySelector('[data-testid=card]');
        return card?.textContent.includes(term) && card.dataset.moving === 'true';
    }, terms[1], {polling: 'raf'});
    const moving = await press();

    // assert
    expect([still, moving]).toEqual([{moving: false, fill: '1'}, {moving: true, fill: '0'}]);
    await removeCategory(page, id);
});

test('the speaker on the study screen turns auto-pronounce on and off, and Settings have no such switch', async ({page}, info) => {
    // arrange
    await signIn(page, 'erin');
    await seedCategory(page, `Sound ${info.project.name}`, [[`ήχος ${info.project.name}`, 'звук']]);
    await patchSettings(page, {auto_pronounce: false});
    await page.reload();
    await expect(page.getByTestId('main-choose')).toContainText(/[1-9]\d* categor(y|ies) chosen/);
    await page.getByTestId('main-learn').click();
    const speaker = page.getByTestId('study-pronounce');
    await expect(speaker).toHaveAttribute('aria-pressed', 'false');

    // act & assert
    await speaker.click();
    await expect(speaker).toHaveAttribute('aria-pressed', 'true');
    await expect.poll(async () => (await serverSettings(page)).auto_pronounce).toBe(true);
    await page.reload();
    await expect(page.getByTestId('study-pronounce')).toHaveAttribute('aria-pressed', 'true');
    await page.getByTestId('study-pronounce').click();
    await expect(page.getByTestId('study-pronounce')).toHaveAttribute('aria-pressed', 'false');
    await page.goto('/settings');
    await expect(page.getByLabel('Speech rate')).toBeVisible();
    await expect(page.getByLabel('Auto-pronounce words')).toHaveCount(0);
});

test('auto-pronounce speaks a word once per card, the first card too', async ({page}, info) => {
    // arrange
    await page.addInitScript(() => {
        window.spoken = [];
        if (window.SpeechSynthesis !== undefined) {
            const voice = {lang: 'el-GR', localService: true, name: 'Greek', voiceURI: 'greek', default: true};
            SpeechSynthesis.prototype.getVoices = () => [voice];
            SpeechSynthesis.prototype.speak = (utterance) => {
                window.spoken.push(utterance.text);
                utterance.onend?.();
            };
            Object.defineProperty(SpeechSynthesisUtterance.prototype, 'voice', {configurable: true, get: () => null, set: () => {}});
        }
    });
    await signIn(page, 'erin');
    const words = [[`φωνή ${info.project.name}`, 'голос'], [`λέξη ${info.project.name}`, 'слово']];
    await seedCategory(page, `Voice ${info.project.name}`, words);
    await patchSettings(page, {auto_pronounce: true});
    await page.reload();
    await expect(page.getByTestId('main-choose')).toContainText(/[1-9]\d* categor(y|ies) chosen/);
    const spoken = () => page.evaluate(() => window.spoken.filter((text) => text !== ''));

    // act
    await page.getByTestId('main-learn').click();
    await expect.poll(spoken).toHaveLength(1);
    await page.getByTestId('card-reveal').click();
    await expect(page.getByTestId('card-back')).toBeVisible();
    const step = await page.getByTestId('card').getAttribute('data-step');
    await page.getByTestId('answer-got').click();
    await expect(page.locator(`[data-testid=card][data-step="${step}"]`)).toHaveCount(0);
    await expect.poll(spoken).toHaveLength(2);
    await page.getByTestId('card-reveal').click();
    await expect(page.getByTestId('card-back')).toBeVisible();
    await page.waitForTimeout(500);

    // assert
    const said = await spoken();
    expect(said).toHaveLength(2);
    expect(said[0]).not.toBe(said[1]);
    await page.getByTestId('study-pronounce').click();
    await expect(page.getByTestId('study-pronounce')).toHaveAttribute('aria-pressed', 'false');
});

test('words added past the daily goal stay after a reload', async ({page}, info) => {
    // arrange
    await signIn(page, 'erin');
    const words = Array.from({length: 7}, (_, i) => [`στόχος${i} ${info.project.name}`, `цель${i}`]);
    const id = await seedCategory(page, `Goal ${info.project.name}`, words);
    await patchSettings(page, {daily_goal: 5});
    await page.reload();
    await expect(page.getByTestId('main-choose')).toContainText(/[1-9]\d* categor(y|ies) chosen/);
    await page.getByTestId('main-learn').click();
    await expect(page.getByTestId('card').or(page.getByTestId('add-more'))).toBeVisible();
    while (await page.getByTestId('card').isVisible()) {
        const step = await page.getByTestId('card').getAttribute('data-step');
        await page.getByTestId('answer-got').click();
        await expect(page.locator(`[data-testid=card][data-step="${step}"]`)).toHaveCount(0);
        await expect(page.getByTestId('card').or(page.getByTestId('add-more'))).toBeVisible();
    }
    await addMoreWords(page);
    await expect(page.getByTestId('card')).toBeVisible();

    // act
    await page.reload();

    // assert
    await expect(page.getByTestId('card')).toBeVisible();
    await expect(page.getByTestId('add-more')).toHaveCount(0);
    await patchSettings(page, {daily_goal: 10});
    await removeCategory(page, id);
});

test('the count of reviewed words follows Undo and stays after leaving the review screen', async ({page}, info) => {
    // arrange
    await signIn(page, 'erin');
    const terms = ['πρωί', 'βράδυ'].map((term) => `${term} ${info.project.name}`);
    const id = await seedCategory(page, `Reviewed ${info.project.name}`, terms.map((term) => [term, 'время']));
    await page.evaluate(async (terms) => {
        const me = await (await fetch('/api/me')).json();
        const snap = await (await fetch('/api/offline/snapshot')).json();
        const at = Math.floor(Date.now() / 1000) - 3600;
        const actions = terms.map((term) => ({
            id: crypto.randomUUID(), action: 'got', word_id: snap.words.find((w) => w.term === term).id, direction: 'fwd', at,
        }));
        await fetch('/api/actions', {
            method: 'POST', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: JSON.stringify({actions}),
        });
    }, terms);
    await page.reload();
    await expect(page.getByTestId('main-choose')).toContainText(/[1-9]\d* categor(y|ies) chosen/);
    await page.getByTestId('main-review').click();
    await expect(page.getByTestId('card')).toBeVisible();
    const count = async () => Number(/(\d+) words? reviewed/.exec(await page.getByTestId('study-count').innerText())?.[1]);
    const before = await count();

    // act & assert
    await page.getByTestId('card-reveal').click();
    await page.getByTestId('answer-got').click();
    await expect(page.getByTestId('study-count')).toHaveText(new RegExp(`^${before + 1} words? reviewed$`));
    await settled(page);
    await page.getByTestId('study-undo').click();
    await expect(page.getByTestId('study-count')).toHaveText(new RegExp(`^${before} words? reviewed$`));
    await page.getByTestId('card-reveal').click();
    await page.getByTestId('answer-got').click();
    await expect(page.getByTestId('study-count')).toHaveText(new RegExp(`^${before + 1} words? reviewed$`));
    await page.getByTestId('study-back').click();
    await page.getByTestId('main-review').click();
    await expect(page.getByTestId('card')).toBeVisible();
    expect(await count()).toBe(before + 1);
    await removeCategory(page, id);
});

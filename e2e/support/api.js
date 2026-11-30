async function seedCategory(page, name, words, lang = 'el') {
    return page.evaluate(async ({name, words, lang}) => {
        const me = await (await fetch('/api/me')).json();
        const call = async (method, path, body) => {
            const res = await fetch(path, {
                method, headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: JSON.stringify(body),
            });
            if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${await res.text()}`);
            return res.json();
        };
        const category = await call('POST', '/api/categories', {name, lang});
        for (const [term, translation] of words) {
            await call('POST', '/api/words', {category_ids: [category.id], term, translation, examples: []});
        }
        return category.id;
    }, {name, words, lang});
}

async function removeCategory(page, id) {
    await page.evaluate(async (id) => {
        const me = await (await fetch('/api/me')).json();
        const res = await fetch(`/api/categories/${id}`, {method: 'DELETE', headers: {'X-CSRF-Token': me.csrf}});
        if (!res.ok) throw new Error(`DELETE /api/categories/${id}: ${res.status}`);
    }, id);
}

async function localCards(page, user) {
    return page.evaluate((user) => new Promise((resolve, reject) => {
        const open = indexedDB.open(`recall-${user}`);
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
            const tx = open.result.transaction('cards', 'readonly');
            const req = tx.objectStore('cards').getAll();
            req.onsuccess = () => {
                resolve(req.result);
                open.result.close();
            };
            req.onerror = () => reject(req.error);
        };
    }), user);
}

async function pendingCount(page, user) {
    return page.evaluate((user) => new Promise((resolve, reject) => {
        const open = indexedDB.open(`recall-${user}`);
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
            const req = open.result.transaction('queue', 'readonly').objectStore('queue').count();
            req.onsuccess = () => {
                resolve(req.result);
                open.result.close();
            };
        };
    }), user);
}

async function patchSettings(page, patch) {
    await page.evaluate(async (patch) => {
        const me = await (await fetch('/api/me')).json();
        const res = await fetch('/api/settings', {
            method: 'PATCH', headers: {'Content-Type': 'application/json', 'X-CSRF-Token': me.csrf}, body: JSON.stringify(patch),
        });
        if (!res.ok) throw new Error(`PATCH /api/settings: ${res.status}`);
    }, patch);
}

async function serverSettings(page) {
    return page.evaluate(async () => (await (await fetch('/api/offline/snapshot')).json()).settings);
}

module.exports = {seedCategory, removeCategory, localCards, pendingCount, patchSettings, serverSettings};

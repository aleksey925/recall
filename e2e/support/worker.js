async function controlled(page, timeout) {
    await page.evaluate(() => navigator.serviceWorker.ready.then(() => true));
    await page.waitForFunction(() => navigator.serviceWorker.controller !== null, null, {timeout});
}

async function waitForWorker(page) {
    try {
        await controlled(page, 5_000);
    } catch {
        await page.reload();
        await controlled(page, 10_000);
    }
}

module.exports = {waitForWorker};

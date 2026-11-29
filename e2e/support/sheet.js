async function groupsStandOut(sheet) {
    return sheet.evaluate((panel) => {
        const group = panel.querySelector('[data-testid=lang-section] > div:last-child');
        return getComputedStyle(panel).backgroundColor !== getComputedStyle(group).backgroundColor;
    });
}

module.exports = {groupsStandOut};

import { describe, expect, it } from 'vitest';

import { defaultIcon, iconGroups, iconUrl, icons, initials, searchIcons, suggestIcons } from './icons';

describe('icons', () => {
  it('every icon has a file and a known group', () => {
    // arrange
    const groups = iconGroups.map((g) => g.key);

    // act
    const broken = icons.filter((icon) => icon.url === '' || !groups.includes(icon.group));

    // assert
    expect(broken).toEqual([]);
  });

  it('the default icon exists', () => {
    // act & assert
    expect(iconUrl(defaultIcon)).toBeDefined();
  });

  it('suggests icons by the words of a title', () => {
    // act
    const found = suggestIcons('Animals & Pets').map((icon) => icon.id);

    // assert
    expect(found).toEqual(['elephant', 'dog']);
  });

  it('matches the start of a keyword only for a word of 4 letters or more', () => {
    // act
    const found = suggestIcons('Words for Food').map((icon) => icon.id);

    // assert
    expect(found).toEqual(['abc', 'plate']);
  });

  it('suggests nothing for an empty title', () => {
    // act & assert
    expect(suggestIcons(' ')).toEqual([]);
  });

  it('searches by a part of a keyword', () => {
    // act
    const found = searchIcons('coff').map((icon) => icon.id);

    // assert
    expect(found).toEqual(['coffee']);
  });

  it.each([
    { name: 'Animals', want: 'Ani' },
    { name: '  1.1 extra', want: '1.1' },
    { name: 'Ζώα', want: 'Ζώα' },
    { name: '', want: '' },
  ])('takes up to 3 characters of the first word of "$name"', ({ name, want }) => {
    // act & assert
    expect(initials(name)).toBe(want);
  });
});

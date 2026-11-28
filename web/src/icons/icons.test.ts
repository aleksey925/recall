import { describe, expect, it } from 'vitest';

import { defaultIcon, iconGroups, iconUrl, icons, searchIcons, suggestIcons } from './icons';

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
});

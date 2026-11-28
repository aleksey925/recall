import { useSyncExternalStore } from 'react';

import { Group, Title } from '../shell/List';
import { Segmented } from '../shell/Segmented';
import { t } from '../strings';
import { setThemeChoice, subscribeTheme, type ThemeChoice, themeChoice } from '../theme';

const themeOptions = [
  { value: 'auto', label: 'Auto' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
] as const;

export function useThemeChoice(): ThemeChoice {
  return useSyncExternalStore(subscribeTheme, themeChoice);
}

export function Settings() {
  const choice = useThemeChoice();
  return (
    <>
      <Title>{t.screens.settings}</Title>
      <Group label="Theme">
        <div style={{ padding: '12px 0' }}>
          <Segmented value={choice} options={themeOptions} onChange={setThemeChoice} testId="theme" />
        </div>
      </Group>
    </>
  );
}

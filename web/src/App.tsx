import { type CSSVariablesResolver, createTheme, MantineProvider } from '@mantine/core';
import { ModalsProvider } from '@mantine/modals';
import { useEffect, useState, useSyncExternalStore } from 'react';
import { createBrowserRouter, Navigate, RouterProvider } from 'react-router';

import { SessionContext } from './offline/hooks';
import { type Session, startSession } from './offline/session';
import { CategoryScreen } from './screens/Category';
import { Choose } from './screens/Choose';
import { Main } from './screens/Main';
import { Menu } from './screens/Menu';
import { Search } from './screens/Search';
import { Settings } from './screens/Settings';
import { Study } from './screens/Study';
import { Stub } from './screens/Stub';
import { Vocabulary } from './screens/Vocabulary';
import { WordFormScreen } from './screens/WordForm';
import { FullLayout, TabsLayout } from './shell/Layout';
import s from './shell/shell.module.css';
import { ToastProvider } from './shell/Toast';
import { t } from './strings';
import { resolvedScheme, subscribeTheme } from './theme';

const theme = createTheme({
  fontFamily: "-apple-system, BlinkMacSystemFont, 'SF Pro Text', 'Inter Variable', Inter, system-ui, sans-serif",
  defaultRadius: 'md',
});

const resolver: CSSVariablesResolver = () => {
  const shared = {
    '--mantine-color-body': 'var(--recall-bg)',
    '--mantine-color-text': 'var(--recall-text)',
    '--mantine-color-dimmed': 'var(--recall-textSecondary)',
    '--mantine-color-default': 'var(--recall-card)',
    '--mantine-color-default-border': 'var(--recall-separator)',
    '--mantine-color-default-color': 'var(--recall-text)',
    '--mantine-primary-color-filled': 'var(--recall-accentButton)',
    '--mantine-primary-color-filled-hover': 'var(--recall-accentButton)',
    '--mantine-color-anchor': 'var(--recall-accent)',
    '--mantine-color-error': 'var(--recall-danger)',
    '--mantine-color-placeholder': 'var(--recall-textFaint)',
  };
  return { variables: {}, light: shared, dark: shared };
};

const router = createBrowserRouter([
  {
    element: <TabsLayout />,
    children: [
      { path: '/', element: <Main /> },
      { path: '/vocabulary', element: <Vocabulary /> },
      { path: '/vocabulary/:id', element: <CategoryScreen /> },
      { path: '/search', element: <Search /> },
      { path: '/menu', element: <Menu /> },
      { path: '/settings', element: <Settings /> },
    ],
  },
  {
    element: <FullLayout />,
    children: [
      { path: '/choose', element: <Choose /> },
      { path: '/study/:mode', element: <Study /> },
      { path: '/words/new', element: <WordFormScreen /> },
      { path: '/words/:id/edit', element: <WordFormScreen /> },
      { path: '/import', element: <Stub title={t.screens.import} /> },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
]);

function useScheme() {
  return useSyncExternalStore(subscribeTheme, () => resolvedScheme());
}

type Boot = { kind: 'starting' } | { kind: 'loading' } | { kind: 'ready'; session: Session } | { kind: 'failed' };

export function App() {
  const scheme = useScheme();
  const [boot, setBoot] = useState<Boot>({ kind: 'starting' });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let alive = true;
    startSession(() => alive && setBoot({ kind: 'loading' }))
      .then((session) => {
        if (alive && session !== null) {
          setBoot({ kind: 'ready', session });
        }
      })
      .catch((error: unknown) => {
        console.error(error);
        if (alive) {
          setBoot({ kind: 'failed' });
        }
      });
    return () => {
      alive = false;
    };
  }, [attempt]);

  return (
    <MantineProvider theme={theme} forceColorScheme={scheme} cssVariablesResolver={resolver}>
      <ModalsProvider>
        <ToastProvider>
          {boot.kind === 'ready' ? (
            <SessionContext.Provider value={boot.session}>
              <RouterProvider router={router} />
            </SessionContext.Provider>
          ) : (
            <div className={s.center} data-testid="boot">
              {boot.kind === 'loading' && <span>{t.loading}</span>}
              {boot.kind === 'failed' && (
                <>
                  <span>{t.loadFailed}</span>
                  <button type="button" className={s.button} onClick={() => setAttempt((n) => n + 1)}>
                    {t.retry}
                  </button>
                </>
              )}
            </div>
          )}
        </ToastProvider>
      </ModalsProvider>
    </MantineProvider>
  );
}

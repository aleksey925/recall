import { type CSSVariablesResolver, createTheme, MantineProvider } from '@mantine/core';
import { ModalsProvider } from '@mantine/modals';
import { useEffect, useLayoutEffect, useState, useSyncExternalStore } from 'react';
import { createBrowserRouter, type Location, matchPath, Navigate, Route, RouterProvider, Routes, useLocation } from 'react-router';

import { SessionContext, useOnline, useSettings } from './offline/hooks';
import { type Session, startSession } from './offline/session';
import { CategoryScreen } from './screens/Category';
import { Choose } from './screens/Choose';
import { FirstLanguage } from './screens/FirstLanguage';
import { Main } from './screens/Main';
import { Menu } from './screens/Menu';
import { Import } from './screens/Import';
import { Search } from './screens/Search';
import { Settings } from './screens/Settings';
import { Study } from './screens/Study';
import { Vocabulary, VocabularyLayout } from './screens/Vocabulary';
import { WordFormScreen } from './screens/WordForm';
import { FullLayout, TabsLayout } from './shell/Layout';
import { PageSheet } from './shell/PageSheet';
import { bindRouter } from './shell/nav';
import { bindHistoryAction, forgetMotion } from './shell/screenMotion';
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

const sheets = [
  { path: '/choose', home: '/', element: <Choose /> },
  { path: '/words/new', home: '/vocabulary', element: <WordFormScreen /> },
  { path: '/words/:id/edit', home: '/vocabulary', element: <WordFormScreen /> },
  { path: '/import', home: '/vocabulary', element: <Import /> },
];

function sheetOf(pathname: string) {
  return sheets.find((sheet) => matchPath(sheet.path, pathname) !== null);
}

let behind: Location | undefined;

function Screens() {
  const location = useLocation();
  const sheet = sheetOf(location.pathname);
  if (sheet === undefined) {
    behind = location;
  }
  const base = behind ?? { pathname: sheet?.home ?? '/', search: '', hash: '', state: null, key: 'home' };
  useLayoutEffect(forgetMotion, [location.key]);
  const settings = useSettings();
  const online = useOnline();
  if (online && settings.native_lang === '') {
    return <FirstLanguage />;
  }
  return (
    <>
      <Routes location={base}>
        <Route element={<TabsLayout />}>
          <Route path="/" element={<Main />} />
          <Route element={<VocabularyLayout />}>
            <Route path="/vocabulary" element={<Vocabulary />} />
            <Route path="/search" element={<Search />} />
          </Route>
          <Route path="/vocabulary/:id" element={<CategoryScreen />} />
          <Route path="/menu" element={<Menu />} />
          <Route path="/settings" element={<Settings />} />
        </Route>
        <Route element={<FullLayout />}>
          <Route path="/study/:mode" element={<Study />} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
      <PageSheet
        location={sheet === undefined ? null : location}
        home={sheet?.home ?? '/'}
        render={(at) => (
          <Routes location={at}>
            {sheets.map((entry) => (
              <Route key={entry.path} path={entry.path} element={entry.element} />
            ))}
          </Routes>
        )}
      />
    </>
  );
}

const router = createBrowserRouter([{ path: '*', element: <Screens /> }]);
bindRouter((to, options) => (typeof to === 'number' ? router.navigate(to) : router.navigate(to, options)));
bindHistoryAction(() => router.state.historyAction);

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

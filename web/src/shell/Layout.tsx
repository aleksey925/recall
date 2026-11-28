import { Book, Cards, Gear } from '@phosphor-icons/react';
import { type MouseEvent, type ReactNode, useRef } from 'react';
import { NavLink, Outlet, useLocation } from 'react-router';

import { SessionGuard } from '../offline/Guard';
import { t } from '../strings';

import { reducedMotion } from './motion';
import { go, historyIndex } from './nav';
import { planMotion, useScreenEnter } from './screenMotion';
import s from './shell.module.css';
import { useSwipeBack } from './useSwipeBack';

export function TabBar() {
  const { pathname } = useLocation();
  const tabs = [
    { to: '/', label: t.tabs.learn, icon: <Cards size={31} weight="fill" />, end: true },
    { to: '/vocabulary', label: t.tabs.vocabulary, icon: <Book size={27} weight="fill" />, end: false },
    { to: '/menu', label: t.tabs.menu, icon: <Gear size={27} weight="fill" />, end: false },
  ];
  const open = async (event: MouseEvent, to: string) => {
    event.preventDefault();
    if (pathname === to) {
      window.scrollTo({ top: 0, behavior: reducedMotion() ? 'instant' : 'smooth' });
      return;
    }
    const depth = historyIndex();
    const root = document.documentElement;
    root.dataset.jumping = 'true';
    try {
      if (depth > 0) {
        planMotion('none');
        await go(-depth);
      }
      planMotion('none');
      await go(to, { replace: true });
    } finally {
      window.requestAnimationFrame(() => delete root.dataset.jumping);
    }
  };
  return (
    <nav className={s.tabBar} aria-label="Tabs">
      {tabs.map((tab) => (
        <NavLink
          key={tab.to}
          to={tab.to}
          end={tab.end}
          className={({ isActive }) => (isActive ? `${s.tab} ${s.tabActive}` : s.tab)}
          onClick={(event) => void open(event, tab.to)}
          data-testid={`tab-${tab.to === '/' ? 'learn' : tab.to.slice(1)}`}
        >
          <span className={s.tabIcon}>{tab.icon}</span>
          {tab.label}
        </NavLink>
      ))}
    </nav>
  );
}

export function Column({ children, full = false }: { children: ReactNode; full?: boolean }) {
  const screen = useRef<HTMLElement>(null);
  useScreenEnter(screen);
  useSwipeBack(screen);
  return (
    <div className={s.column}>
      <div className={s.statusBar} aria-hidden="true" />
      <main ref={screen} className={full ? s.full : s.content} data-screen>
        {children}
      </main>
    </div>
  );
}

export function TabsLayout() {
  return (
    <>
      <SessionGuard />
      <Column>
        <Outlet />
      </Column>
      <TabBar />
    </>
  );
}

export function FullLayout() {
  return (
    <Column full>
      <SessionGuard />
      <Outlet />
    </Column>
  );
}

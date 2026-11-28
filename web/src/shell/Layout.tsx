import { BookOpen, Cards, List } from '@phosphor-icons/react';
import { type ReactNode, useRef } from 'react';
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router';

import { SessionGuard } from '../offline/Guard';
import { t } from '../strings';

import { historyIndex, isStandalone } from './nav';
import s from './shell.module.css';

const tabRoots = ['/', '/vocabulary', '/menu'];
const edge = 24;
const swipeDistance = 80;

export function TabBar() {
  const tabs = [
    { to: '/', label: t.tabs.learn, icon: <Cards size={26} weight="light" />, end: true },
    { to: '/vocabulary', label: t.tabs.vocabulary, icon: <BookOpen size={26} weight="light" />, end: false },
    { to: '/menu', label: t.tabs.menu, icon: <List size={26} weight="light" />, end: false },
  ];
  return (
    <nav className={s.tabBar} aria-label="Tabs">
      {tabs.map((tab) => (
        <NavLink
          key={tab.to}
          to={tab.to}
          end={tab.end}
          className={({ isActive }) => (isActive ? `${s.tab} ${s.tabActive}` : s.tab)}
          data-testid={`tab-${tab.to === '/' ? 'learn' : tab.to.slice(1)}`}
        >
          {tab.icon}
          {tab.label}
        </NavLink>
      ))}
    </nav>
  );
}

function useSwipeBack(enabled: boolean) {
  const navigate = useNavigate();
  const start = useRef<{ x: number; y: number } | null>(null);
  return {
    onTouchStart: (event: React.TouchEvent) => {
      const touch = event.touches[0];
      const target = event.target as Element;
      const inside = event.currentTarget.contains(target) && target.closest('[data-own-swipe]') === null;
      start.current =
        enabled && inside && touch !== undefined && touch.clientX < edge && historyIndex() > 0 ? { x: touch.clientX, y: touch.clientY } : null;
    },
    onTouchEnd: (event: React.TouchEvent) => {
      const from = start.current;
      const touch = event.changedTouches[0];
      start.current = null;
      if (from === null || touch === undefined) {
        return;
      }
      const dx = touch.clientX - from.x;
      if (dx > swipeDistance && Math.abs(touch.clientY - from.y) < dx) {
        void navigate(-1);
      }
    },
  };
}

export function Column({ children, full = false }: { children: ReactNode; full?: boolean }) {
  const { pathname } = useLocation();
  const swipe = useSwipeBack(isStandalone() && !tabRoots.includes(pathname));
  return (
    <div className={s.column} {...swipe}>
      <main className={full ? s.full : s.content}>{children}</main>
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

import { X } from '@phosphor-icons/react';
import { type ReactNode, type RefObject, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import { watchClose, watchesClose } from './closeWatcher';
import { releaseMotion } from './gesture';
import { motionMs, sheetEasing } from './motion';
import s from './shell.module.css';
import { type DragRelease, useSheetDrag } from './useSheetDrag';

const exitMs = 250;
const releaseFreshMs = 300;

const openSheets: symbol[] = [];

function dialogOpen(): boolean {
  return document.querySelector('.mantine-Modal-content') !== null;
}

export function sheetOpen(): boolean {
  return openSheets.length > 0 || dialogOpen();
}

function useCloseRequest(open: boolean, onClose: () => void) {
  const closeRef = useRef(onClose);
  useEffect(() => {
    closeRef.current = onClose;
  });
  useEffect(() => {
    if (!open) {
      return undefined;
    }
    const token = Symbol('sheet');
    openSheets.push(token);
    let stopWatching: () => void = () => undefined;
    const watch = () => {
      stopWatching = watchClose(() => {
        watch();
        if (!dialogOpen()) {
          closeRef.current();
        }
      });
    };
    watch();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && openSheets[openSheets.length - 1] === token && !dialogOpen()) {
        closeRef.current();
      }
    };
    if (!watchesClose) {
      window.addEventListener('keydown', onKey);
    }
    return () => {
      stopWatching();
      window.removeEventListener('keydown', onKey);
      openSheets.splice(openSheets.indexOf(token), 1);
    };
  }, [open]);
}

function useFocusInside(open: boolean, panel: RefObject<HTMLElement | null>) {
  useEffect(() => {
    if (!open) {
      return undefined;
    }
    const before = document.activeElement;
    if (!panel.current?.contains(before)) {
      panel.current?.focus({ preventScroll: true });
    }
    return () => {
      if (before instanceof HTMLElement && before.isConnected) {
        before.focus({ preventScroll: true });
      }
    };
  }, [open]);
}

interface FrameProps {
  open: boolean;
  onClose: () => void;
  panelClass: string | undefined;
  overlayClass: string | undefined;
  children: ReactNode;
  testId?: string;
  onExited?: () => void;
}

export function SheetFrame({ open, onClose, panelClass, overlayClass, children, testId, onExited }: FrameProps) {
  const [shown, setShown] = useState(open);
  if (open && !shown) {
    setShown(true);
  }
  const panel = useRef<HTMLDivElement>(null);
  const overlay = useRef<HTMLDivElement>(null);
  const exitedRef = useRef(onExited);
  useEffect(() => {
    exitedRef.current = onExited;
  });
  const released = useRef<(DragRelease & { at: number }) | null>(null);
  useSheetDrag(panel, overlay, open && shown, (release) => {
    released.current = { ...release, at: performance.now() };
    onClose();
  });
  useCloseRequest(open && shown, onClose);
  useFocusInside(open && shown, panel);

  useLayoutEffect(() => {
    const node = panel.current;
    const shade = overlay.current;
    if (open || !shown || node === null || shade === null) {
      return undefined;
    }
    const drag = released.current;
    released.current = null;
    const motion =
      drag !== null && performance.now() - drag.at < releaseFreshMs
        ? releaseMotion(node.offsetHeight - drag.offset, drag.speed)
        : { duration: exitMs, easing: sheetEasing };
    const timing = { duration: motionMs(motion.duration), easing: motion.easing, fill: 'forwards' as const };
    const from = getComputedStyle(node).translate;
    const animations = [
      node.animate([{ translate: from === 'none' ? '0 0' : from }, { translate: '0 100%' }], timing),
      shade.animate([{ opacity: getComputedStyle(shade).opacity }, { opacity: 0 }], timing),
    ];
    let cancelled = false;
    const done = () => {
      if (!cancelled) {
        setShown(false);
        exitedRef.current?.();
      }
    };
    void Promise.all(animations.map((a) => a.finished)).then(done, done);
    return () => {
      cancelled = true;
      for (const animation of animations) {
        animation.cancel();
      }
      node.style.translate = '';
      shade.style.opacity = '';
    };
  }, [open, shown]);

  if (!shown) {
    return null;
  }
  const closing = open ? undefined : 'true';
  return createPortal(
    <div className={s.layer}>
      <div ref={overlay} className={overlayClass} onClick={onClose} aria-hidden="true" data-closing={closing} />
      <div ref={panel} className={panelClass} role="dialog" aria-modal="true" tabIndex={-1} data-testid={testId} data-closing={closing} inert={!open}>
        {children}
      </div>
    </div>,
    document.body,
  );
}

export function ActionSheet({ open, onClose, children, testId }: { open: boolean; onClose: () => void; children: ReactNode; testId?: string }) {
  return (
    <SheetFrame open={open} onClose={onClose} panelClass={s.actionSheet} overlayClass={s.overlay} testId={testId}>
      {children}
    </SheetFrame>
  );
}

interface SheetProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  plain?: boolean;
  testId?: string;
}

export function Sheet({ open, onClose, children, plain = false, testId }: SheetProps) {
  return (
    <SheetFrame open={open} onClose={onClose} panelClass={plain ? `${s.sheet} ${s.sheetFill}` : s.sheet} overlayClass={s.overlay} testId={testId}>
      <div className={s.handle} />
      {children}
    </SheetFrame>
  );
}

interface MenuSheetProps {
  open: boolean;
  onClose: () => void;
  icon?: ReactNode;
  title: string;
  subtitle: string;
  children: ReactNode;
  testId?: string;
}

export function MenuSheet({ open, onClose, icon, title, subtitle, children, testId }: MenuSheetProps) {
  return (
    <SheetFrame open={open} onClose={onClose} panelClass={`${s.sheet} ${s.menu}`} overlayClass={s.overlay} testId={testId}>
      <div className={s.handle} />
      <div className={s.menuHead}>
        {icon}
        <div className={s.menuTitles}>
          <div className={s.menuTitle}>{title}</div>
          <div className={s.menuSubtitle}>{subtitle}</div>
        </div>
        <button type="button" className={s.menuClose} aria-label="Close" onClick={onClose}>
          <X size={20} />
        </button>
      </div>
      {children}
    </SheetFrame>
  );
}

export function HelpSheet({ open, onClose, title, children, testId }: { open: boolean; onClose: () => void; title: string; children: ReactNode; testId?: string }) {
  return (
    <Sheet open={open} onClose={onClose} testId={testId}>
      <h2 className={s.helpTitle}>{title}</h2>
      <p className={s.helpText}>{children}</p>
    </Sheet>
  );
}

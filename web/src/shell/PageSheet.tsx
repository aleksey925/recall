import { Fragment, type ReactNode, useState } from 'react';
import { type Location, useNavigate } from 'react-router';

import { currentSheetClose, historyIndex } from './nav';
import { SheetFrame } from './Sheet';
import s from './shell.module.css';

export function PageSheet({ location, home, render }: { location: Location | null; home: string; render: (at: Location) => ReactNode }) {
  const navigate = useNavigate();
  const [kept, setKept] = useState(location);
  const [opened, setOpened] = useState(location !== null);
  const [opening, setOpening] = useState(0);
  if (location !== null && location.key !== kept?.key) {
    setKept(location);
  }
  if (location !== null && !opened) {
    setOpened(true);
    setOpening((n) => n + 1);
  }
  if (location === null && opened) {
    setOpened(false);
  }
  const shown = location ?? kept;
  if (shown === null) {
    return null;
  }
  const close = () => {
    const own = currentSheetClose();
    if (own !== null) {
      own();
    } else if (historyIndex() > 0) {
      void navigate(-1);
    } else {
      void navigate(home, { replace: true });
    }
  };
  return (
    <SheetFrame open={location !== null} onClose={close} panelClass={s.page} overlayClass={s.pageOverlay} onExited={() => setKept(null)}>
      <div className={s.handle} />
      <Fragment key={opening}>{render(shown)}</Fragment>
    </SheetFrame>
  );
}

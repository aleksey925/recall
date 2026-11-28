import { ArrowsClockwise, ClockCounterClockwise, Gear, Info, SignOut, Warning } from '@phosphor-icons/react';
import { useState } from 'react';

import { request } from '../api/client';
import { mutate } from '../api/vocab';
import { useOnline, useSession, useSyncState } from '../offline/hooks';
import { endSession } from '../offline/session';
import { applyUpdate, useUpdateReady } from '../offline/update';
import { confirm, confirmTyping } from '../shell/confirm';
import { errorText } from '../shell/errors';
import { Group, Header, Note, Row, Title } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';
import { t } from '../strings';

import m from './menu.module.css';

function version(): string {
  return document.getElementById('recall-root')?.dataset.version ?? '';
}

export function Menu() {
  const session = useSession();
  const sync = useSyncState();
  const online = useOnline();
  const update = useUpdateReady();
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const [about, setAbout] = useState(false);

  const signOut = async () => {
    setBusy(true);
    await session.sync.run();
    const pending = session.copy.state.queue.length;
    if (pending > 0) {
      const ok = await confirm({
        title: 'Sign out?',
        text: `${pending} ${pending === 1 ? 'answer' : 'answers'} not synced yet - sign out anyway?`,
        action: 'Sign out',
        danger: true,
      });
      if (!ok) {
        setBusy(false);
        return;
      }
    }
    await request('POST', '/logout').catch(() => undefined);
    await endSession(session);
    window.location.assign('/login');
  };

  const resetAll = async () => {
    const ok = await confirmTyping({
      title: 'Reset all progress?',
      text: 'Every word becomes new again. Your categories and words stay. This cannot be undone. Type RESET to go on.',
      word: 'RESET',
    });
    if (!ok) {
      return;
    }
    try {
      await mutate(session, 'POST', '/api/progress/reset');
      toast('All progress reset');
    } catch (err) {
      toast(errorText(err));
    }
  };

  return (
    <>
      <Header>
        <Title>{t.menu.title}</Title>
      </Header>
      {update && (
        <Group>
          <Row icon={<ArrowsClockwise size={24} className={ui.check} />} onClick={applyUpdate} testId="update">
            New version - Reload
          </Row>
        </Group>
      )}
      {!window.isSecureContext && (
        <Group>
          <Row icon={<Warning size={24} />}>
            <span className={m.warning}>This page is not on HTTPS, so the app cannot work without a network here.</span>
          </Row>
        </Group>
      )}
      <Group>
        <Row icon={<Gear size={24} weight="light" />} to="/settings" chevron testId="menu-settings">
          {t.menu.settings}
        </Row>
        <Row icon={<Info size={24} />} onClick={() => setAbout(true)} chevron>
          {t.menu.about}
        </Row>
      </Group>
      <Group>
        <Row icon={<ClockCounterClockwise size={24} />} onClick={() => void resetAll()} danger disabled={!online} testId="menu-reset">
          {t.menu.resetAll}
        </Row>
      </Group>
      <Group>
        <Row icon={<SignOut size={24} weight="light" />} onClick={() => void signOut()} disabled={busy} testId="menu-signout">
          {t.menu.signOut}
        </Row>
      </Group>
      <Note>
        {t.menu.signedInAs(session.user)}
        {sync.pending > 0 ? ` · ${sync.pending} not synced` : ''}
      </Note>
      <Sheet open={about} onClose={() => setAbout(false)}>
        <div className={m.about}>
          <div className={m.aboutName}>Recall</div>
          <div className={m.aboutBuild}>Build {version()}</div>
          <p className={m.aboutText}>Flashcards with spaced repetition for words of any language.</p>
          <p className={m.aboutCredit}>
            Category icons: <a href="https://github.com/jdecked/twemoji" target="_blank" rel="noreferrer">Twemoji</a>, CC-BY 4.0
          </p>
        </div>
      </Sheet>
    </>
  );
}

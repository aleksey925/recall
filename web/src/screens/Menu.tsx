import { Gear, SignOut } from '@phosphor-icons/react';
import { useState } from 'react';

import { request } from '../api/client';
import { endSession } from '../offline/session';
import { useSession } from '../offline/hooks';
import { Group, Note, Row, Title } from '../shell/List';
import { t } from '../strings';

export function Menu() {
  const session = useSession();
  const [busy, setBusy] = useState(false);
  const signOut = async () => {
    setBusy(true);
    try {
      await request('POST', '/logout');
    } catch {
      setBusy(false);
      return;
    }
    await endSession(session);
    window.location.assign('/login');
  };
  return (
    <>
      <Title>{t.menu.title}</Title>
      <Group>
        <Row icon={<Gear size={24} weight="light" />} to="/settings" chevron testId="menu-settings">
          {t.menu.settings}
        </Row>
      </Group>
      <Group>
        <Row icon={<SignOut size={24} weight="light" />} onClick={() => void signOut()} disabled={busy} testId="menu-signout">
          {t.menu.signOut}
        </Row>
      </Group>
      <Note>{t.menu.signedInAs(session.user)}</Note>
    </>
  );
}

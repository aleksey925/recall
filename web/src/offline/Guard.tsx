import { useEffect } from 'react';
import { useLocation } from 'react-router';

import { useSyncState } from './hooks';
import { goToLogin } from './session';
import { applyUpdate, useUpdateReady } from './update';

export function SessionGuard() {
  const { status } = useSyncState();
  const update = useUpdateReady();
  const { pathname } = useLocation();
  useEffect(() => {
    if (status === 'signed-out') {
      goToLogin();
    }
  }, [status]);
  useEffect(() => {
    if (update && pathname === '/') {
      applyUpdate();
    }
  }, [update, pathname]);
  return null;
}

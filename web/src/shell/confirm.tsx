import { Button } from '@mantine/core';
import { modals } from '@mantine/modals';
import { useState } from 'react';

import s from './confirm.module.css';

export function confirm(options: { title: string; text: string; action: string; cancel?: string; danger?: boolean }): Promise<boolean> {
  return new Promise((resolve) => {
    modals.openConfirmModal({
      title: options.title,
      children: options.text,
      centered: true,
      radius: 'lg',
      labels: { confirm: options.action, cancel: options.cancel ?? 'Cancel' },
      confirmProps: { color: options.danger === true ? 'red' : undefined, 'data-testid': 'confirm-ok' } as Record<string, unknown>,
      cancelProps: { variant: 'subtle', 'data-testid': 'confirm-cancel' } as Record<string, unknown>,
      onConfirm: () => resolve(true),
      onCancel: () => resolve(false),
      onClose: () => resolve(false),
    });
  });
}

function TypeToConfirm({ word, onDone }: { word: string; onDone: (ok: boolean) => void }) {
  const [text, setText] = useState('');
  return (
    <div className={s.typeConfirm}>
      <input
        className={s.typeInput}
        value={text}
        onChange={(e) => setText(e.target.value)}
        placeholder={word}
        aria-label={`Type ${word}`}
        autoCapitalize="characters"
        data-testid="confirm-input"
      />
      <div className={s.typeButtons}>
        <Button variant="subtle" onClick={() => onDone(false)}>
          Cancel
        </Button>
        <Button color="red" disabled={text.trim() !== word} onClick={() => onDone(true)} data-testid="confirm-ok">
          Reset
        </Button>
      </div>
    </div>
  );
}

export function confirmTyping(options: { title: string; text: string; word: string }): Promise<boolean> {
  return new Promise((resolve) => {
    let settled = false;
    const finish = (ok: boolean) => {
      if (!settled) {
        settled = true;
        resolve(ok);
      }
      modals.close(id);
    };
    const id = modals.open({
      title: options.title,
      centered: true,
      radius: 'lg',
      onClose: () => finish(false),
      children: (
        <>
          <p className={s.typeText}>{options.text}</p>
          <TypeToConfirm word={options.word} onDone={finish} />
        </>
      ),
    });
  });
}

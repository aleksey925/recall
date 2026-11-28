import { modals } from '@mantine/modals';
import { useState } from 'react';

import { watchClose } from './closeWatcher';
import s from './confirm.module.css';

interface DialogProps {
  title: string;
  text: string;
  action: string;
  cancel: string;
  danger: boolean;
  word?: string;
}

function Dialog({ title, text, action, cancel, danger, word, onDone }: DialogProps & { onDone: (ok: boolean) => void }) {
  const [typed, setTyped] = useState('');
  return (
    <div className={s.dialog}>
      <p className={s.title}>{title}</p>
      <p className={s.text}>{text}</p>
      {word !== undefined && (
        <input
          className={s.typeInput}
          value={typed}
          onChange={(e) => setTyped(e.target.value)}
          placeholder={word}
          aria-label={`Type ${word}`}
          autoCapitalize="characters"
          data-autofocus
          data-testid="confirm-input"
        />
      )}
      <div className={s.buttons}>
        <button
          type="button"
          className={danger ? `${s.button} ${s.danger}` : s.button}
          disabled={word !== undefined && typed.trim() !== word}
          onClick={() => onDone(true)}
          data-testid="confirm-ok"
        >
          {action}
        </button>
        <button type="button" className={s.button} onClick={() => onDone(false)} data-autofocus={word === undefined ? true : undefined} data-testid="confirm-cancel">
          {cancel}
        </button>
      </div>
    </div>
  );
}

function openDialog(props: DialogProps): Promise<boolean> {
  return new Promise((resolve) => {
    let settled = false;
    const finish = (ok: boolean) => {
      if (!settled) {
        settled = true;
        resolve(ok);
      }
      stopWatching();
      modals.close(id);
    };
    const stopWatching = watchClose(() => finish(false));
    const id = modals.open({
      centered: true,
      withCloseButton: false,
      padding: 0,
      size: 320,
      classNames: { content: s.content },
      onClose: () => finish(false),
      children: <Dialog {...props} onDone={finish} />,
    });
  });
}

export function confirm(options: { title: string; text: string; action: string; cancel?: string; danger?: boolean }): Promise<boolean> {
  return openDialog({ ...options, cancel: options.cancel ?? 'Cancel', danger: options.danger === true });
}

export function confirmTyping(options: { title: string; text: string; word: string }): Promise<boolean> {
  return openDialog({ ...options, action: 'Reset', cancel: 'Cancel', danger: true });
}

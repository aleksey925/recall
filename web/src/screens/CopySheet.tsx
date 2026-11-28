import { useState } from 'react';

import { vocab } from '../api/vocab';
import { useLocal, useSession } from '../offline/hooks';
import { LangChip } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';

interface Props {
  wordId: number | null;
  onClose: () => void;
}

export function CopySheet({ wordId, onClose }: Props) {
  const session = useSession();
  const state = useLocal();
  const toast = useToast();
  const [error, setError] = useState('');
  const [kept, setKept] = useState(wordId);
  if (wordId !== null && wordId !== kept) {
    setKept(wordId);
  }
  const open = wordId !== null;
  const [wasOpen, setWasOpen] = useState(open);
  if (open !== wasOpen) {
    setWasOpen(open);
    if (open) {
      setError('');
    }
  }
  const word = kept === null ? undefined : state.words.get(kept);
  const targets = [...state.categories.values()]
    .filter((c) => c.lang === word?.lang && !word.categories.includes(c.id))
    .sort((a, b) => a.name.localeCompare(b.name));
  const copy = async (categoryId: number, name: string) => {
    if (kept === null) {
      return;
    }
    try {
      await vocab.copyWord(session, kept, categoryId);
      onClose();
      toast(`Copied to “${name}”`);
    } catch (err) {
      setError(errorText(err));
    }
  };
  return (
    <Sheet open={open} onClose={onClose} testId="copy-sheet">
      <h2 className={ui.headerTitle}>Copy to category</h2>
      {error !== '' && <p className={ui.error}>{error}</p>}
      <Group>
        {targets.map((c) => (
          <Row key={c.id} icon={<LangChip lang={c.lang} />} onClick={() => void copy(c.id, c.name)} testId="copy-target">
            {c.name}
          </Row>
        ))}
      </Group>
      {open && targets.length === 0 && <p className={ui.empty}>There is no other category in this language.</p>}
    </Sheet>
  );
}

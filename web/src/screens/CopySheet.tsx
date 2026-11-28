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
  const word = wordId === null ? undefined : state.words.get(wordId);
  const own = [...state.categories.values()]
    .filter((c) => c.owner === session.user && c.lang === word?.lang && !word.categories.includes(c.id))
    .sort((a, b) => a.name.localeCompare(b.name));
  const copy = async (categoryId: number, name: string) => {
    if (wordId === null) {
      return;
    }
    try {
      await vocab.copyWord(session, wordId, categoryId);
      onClose();
      toast(`Copied to “${name}”`);
    } catch (err) {
      setError(errorText(err));
    }
  };
  return (
    <Sheet open={wordId !== null} onClose={onClose} testId="copy-sheet">
      <h2 className={ui.headerTitle}>Copy to my category</h2>
      {error !== '' && <p className={ui.error}>{error}</p>}
      <Group>
        {own.map((c) => (
          <Row key={c.id} icon={<LangChip lang={c.lang} />} onClick={() => void copy(c.id, c.name)} testId="copy-target">
            {c.name}
          </Row>
        ))}
      </Group>
      {own.length === 0 && <p className={ui.empty}>You have no categories in this language yet.</p>}
    </Sheet>
  );
}

import { Check, Plus } from '@phosphor-icons/react';
import { useEffect, useState } from 'react';

import { vocab } from '../api/vocab';
import type { Category } from '../api/types';
import { languages } from '../langs';
import { useOnline, useSession } from '../offline/hooks';
import { LangChip, SheetHeader } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import ui from '../shell/ui.module.css';

interface Props {
  open: boolean;
  onClose: () => void;
  onSaved?: (id: number) => void;
  category?: Category;
  hasWords?: boolean;
  initialName?: string;
  onPick?: (name: string, lang: string) => void;
}

export function CategorySheet({ open, onClose, onSaved, category, hasWords = false, initialName = '', onPick }: Props) {
  const session = useSession();
  const online = useOnline();
  const [name, setName] = useState('');
  const [lang, setLang] = useState('el');
  const [other, setOther] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (open) {
      setName(category?.name ?? initialName);
      setLang(category?.lang ?? 'el');
      setOther(category !== undefined && !languages.some((l) => l.code === category.lang));
      setError('');
    }
  }, [open, category, initialName]);

  const save = async () => {
    if (onPick !== undefined) {
      onPick(name.trim(), lang.trim());
      onClose();
      return;
    }
    setBusy(true);
    setError('');
    try {
      if (category === undefined) {
        const res = await vocab.createCategory(session, name, lang);
        onClose();
        if (res.id !== undefined) {
          onSaved?.(res.id);
        }
      } else {
        await vocab.updateCategory(session, category.id, { name, ...(lang === category.lang ? {} : { lang }) });
        onClose();
        onSaved?.(category.id);
      }
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  };

  const langLocked = category !== undefined && hasWords;
  return (
    <Sheet open={open} onClose={onClose} plain testId="category-sheet">
      <SheetHeader
        title={category === undefined ? 'New category' : 'Edit category'}
        onClose={onClose}
        action={category === undefined ? 'Create' : 'Save'}
        onAction={() => void save()}
        actionDisabled={busy || !online || name.trim() === '' || lang.trim() === ''}
        actionTestId="category-save"
      />
      <div className={ui.inputs}>
        <input
          className={ui.input}
          value={name}
          maxLength={100}
          placeholder="Category name"
          aria-label="Category name"
          onChange={(e) => setName(e.target.value)}
          data-testid="category-name"
        />
      </div>
      {error !== '' && <p className={ui.error}>{error}</p>}
      <Group label="Language of words">
        {languages.map((l) => (
          <Row
            key={l.code}
            icon={<LangChip lang={l.code} neutral={l.code !== lang} />}
            onClick={() => {
              setLang(l.code);
              setOther(false);
            }}
            end={!other && lang === l.code ? <Check size={20} className={ui.check} /> : undefined}
            disabled={langLocked && l.code !== lang}
            testId={`lang-${l.code}`}
          >
            {l.name}
          </Row>
        ))}
      </Group>
      <Group>
        {other ? (
          <input
            className={ui.input}
            value={lang}
            placeholder="Language code, like pt-BR"
            aria-label="Language code"
            onChange={(e) => setLang(e.target.value)}
            disabled={langLocked}
          />
        ) : (
          <Row icon={<Plus size={24} className={ui.check} />} onClick={() => setOther(true)} disabled={langLocked}>
            Other language…
          </Row>
        )}
      </Group>
      <p className={ui.hint}>
        The language sets pronunciation and field labels. Translations are always in your native language.
      </p>
    </Sheet>
  );
}

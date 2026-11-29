import { Image as ImageIcon, MinusCircle, PencilSimple, Plus, Question, Trash, X } from '@phosphor-icons/react';
import { useEffect, useMemo, useState } from 'react';
import { Navigate, useNavigate, useParams, useSearchParams } from 'react-router';

import { imageURL, undoOf, vocab } from '../api/vocab';
import type { Category, Example, Word } from '../api/types';
import { IconMark, IconTile } from '../icons/IconTile';
import { categoriesOf, categoryNames, compareCategories } from '../learn/categories';
import { langName } from '../langs';
import { compressImage } from '../media/image';
import { useCategories, useLocal, useOnline, useSession } from '../offline/hooks';
import { norm } from '../search/norm';
import { OfflineNote, SheetHeader, Switch } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { confirm } from '../shell/confirm';
import { useBack, useSheetClose } from '../shell/nav';
import { HelpSheet, MenuSheet, Sheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';
import { recall, remember } from '../storage';

import { CategoryCheck, CategoryRow, CategorySections } from './CategoryList';
import { CategorySheet } from './CategorySheet';
import f from './form.module.css';

const lastCategoryKey = 'recall.lastCategory';
const startLearningKey = 'recall.startLearning';
const duplicateDelay = 300;

export function WordFormScreen() {
  const params = useParams();
  const state = useLocal();
  if (params.id === undefined) {
    return <WordForm />;
  }
  const word = state.words.get(Number(params.id));
  if (word === undefined || categoriesOf(word, state.categories).length === 0) {
    return <Navigate to="/vocabulary" replace />;
  }
  return <WordForm key={word.id} word={word} />;
}

function useDuplicates(term: string, lang: string | undefined, except: number | undefined): Word[] {
  const state = useLocal();
  const [key, setKey] = useState('');
  useEffect(() => {
    const timer = setTimeout(() => setKey(norm(term)), duplicateDelay);
    return () => clearTimeout(timer);
  }, [term]);
  return useMemo(() => {
    if (key === '' || lang === undefined) {
      return [];
    }
    const res: Word[] = [];
    for (const w of state.words.values()) {
      if (w.id !== except && w.lang === lang && norm(w.term) === key) {
        res.push(w);
      }
    }
    return res;
  }, [key, lang, except, state.words]);
}

function WordForm({ word }: { word?: Word }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const toast = useToast();
  const [query] = useSearchParams();
  const categories = useCategories();
  const all = useMemo(() => [...categories].sort((a, b) => a.name.localeCompare(b.name)), [categories]);
  const initialCategories = (): number[] => {
    if (word !== undefined) {
      return word.categories;
    }
    const wanted = [Number(query.get('category')), Number(recall(lastCategoryKey, ''))];
    const first = wanted.find((id) => all.some((c) => c.id === id)) ?? all[0]?.id;
    return first === undefined ? [] : [first];
  };
  const [categoryIds, setCategoryIds] = useState<number[]>(initialCategories);
  const [term, setTerm] = useState(word?.term ?? query.get('term') ?? '');
  const [transcription, setTranscription] = useState(word?.transcription ?? '');
  const [translation, setTranslation] = useState(word?.translation ?? '');
  const [examples, setExamples] = useState<Example[]>(word?.examples ?? []);
  const [imageId, setImageId] = useState<number | null>(word?.image_id ?? null);
  const [learning, setLearning] = useState(() => recall(startLearningKey, '0') === '1');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [picker, setPicker] = useState(false);
  const [newCategory, setNewCategory] = useState(false);
  const [help, setHelp] = useState(false);
  const [duplicate, setDuplicate] = useState<Word | null>(null);

  const chosen = categoryIds.map((id) => state.categories.get(id)).filter((c): c is Category => c !== undefined);
  const category: Category | undefined = chosen[0];
  const duplicates = useDuplicates(term, word?.lang ?? category?.lang, word?.id);
  const choices = (word === undefined ? all : all.filter((c) => c.lang === word.lang)).toSorted(compareCategories);
  const toggle = (c: Category) => {
    if (category !== undefined && c.lang !== category.lang) {
      setCategoryIds([c.id]);
    } else if (!categoryIds.includes(c.id)) {
      setCategoryIds([...categoryIds, c.id]);
    } else if (categoryIds.length > 1) {
      setCategoryIds(categoryIds.filter((id) => id !== c.id));
    }
  };
  const lang = word?.lang ?? category?.lang;
  const targetLang = lang === undefined ? 'Word' : langName(lang);
  const native = langName(state.settings.native_lang);

  const close = useBack('/vocabulary');
  const snapshot = JSON.stringify([categoryIds, term, transcription, translation, examples, imageId, learning]);
  const [initial] = useState(snapshot);
  const leave = async () => {
    if (
      snapshot !== initial &&
      !(await confirm({
        title: 'Discard changes?',
        text: 'The changes to this word are not saved.',
        action: 'Discard',
        cancel: 'Keep editing',
        danger: true,
      }))
    ) {
      return;
    }
    close();
  };
  useSheetClose(() => void leave());
  const save = async () => {
    if (category === undefined) {
      return;
    }
    setBusy(true);
    setError('');
    const input = {
      category_ids: categoryIds,
      term,
      transcription,
      translation,
      examples: examples.filter((ex) => ex.text.trim() !== ''),
      image_id: imageId,
    };
    try {
      if (word === undefined) {
        await vocab.createWord(session, { ...input, start_learning: learning });
        remember(startLearningKey, learning ? '1' : '0');
      } else {
        await vocab.updateWord(session, word.id, input);
      }
      remember(lastCategoryKey, String(category.id));
      close();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  };
  const remove = async () => {
    const only = word?.categories[0];
    if (word === undefined || only === undefined) {
      return;
    }
    try {
      const res = await vocab.deleteWord(session, word.id, only);
      close();
      toast('Word deleted', { undo: undoOf(session, res.undo_id) });
    } catch (err) {
      setError(errorText(err));
    }
  };
  const pickImage = async (file: File | undefined) => {
    if (file === undefined) {
      return;
    }
    setError('');
    setBusy(true);
    try {
      setImageId(await vocab.uploadImage(await compressImage(file)));
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  };
  const addDuplicate = async () => {
    if (duplicate === null || category === undefined) {
      return;
    }
    try {
      await vocab.copyWord(session, duplicate.id, category.id);
      setDuplicate(null);
      toast(`Added to “${category.name}”`);
      close();
    } catch (err) {
      setError(errorText(err));
    }
  };

  return (
    <div className={f.form}>
      <SheetHeader
        title={word === undefined ? 'New word' : 'Edit word'}
        onClose={() => void leave()}
        action="Save"
        onAction={() => void save()}
        actionDisabled={busy || !online || category === undefined || term.trim() === '' || translation.trim() === ''}
        actionTestId="word-save"
      />
      {!online && <OfflineNote text="Adding and editing words works online." />}
      {error !== '' && <p className={ui.error}>{error}</p>}
      <Group>
        {category === undefined ? (
          <Row icon={<Plus size={24} className={ui.check} />} onClick={() => setNewCategory(true)} disabled={!online}>
            Create a category first
          </Row>
        ) : (
          <Row icon={<IconTile icon={category.icon} name={category.name} />} onClick={() => setPicker(true)} chevron testId="word-category">
            {chosen.map((c) => c.name).join(', ')}
          </Row>
        )}
      </Group>
      <div className={f.gap} />
      <div className={ui.inputs}>
        <div className={f.withClear}>
          <input
            className={ui.input}
            value={term}
            maxLength={200}
            placeholder={`Word (${targetLang})`}
            aria-label="Word"
            lang={lang}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            onChange={(e) => setTerm(e.target.value)}
            data-testid="word-term-input"
          />
          {term !== '' && (
            <button type="button" className={f.clear} aria-label="Clear" onClick={() => setTerm('')}>
              <X size={18} />
            </button>
          )}
        </div>
        <input
          className={ui.input}
          value={transcription}
          maxLength={200}
          placeholder="Transcription (optional)"
          aria-label="Transcription"
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          onChange={(e) => setTranscription(e.target.value)}
          data-testid="word-transcription-input"
        />
        <input
          className={ui.input}
          value={translation}
          maxLength={500}
          placeholder={`Translation (${native})`}
          aria-label="Translation"
          lang={state.settings.native_lang}
          autoCapitalize="none"
          onChange={(e) => setTranslation(e.target.value)}
          data-testid="word-translation-input"
        />
      </div>
      {duplicates.length > 0 && (
        <div className={f.duplicates} data-testid="duplicates">
          <div className={f.duplicatesTitle}>This word already exists</div>
          {duplicates.map((d) => {
            const from = categoriesOf(d, state.categories)[0];
            return (
            <button key={d.id} type="button" className={f.duplicate} onClick={() => setDuplicate(d)} data-testid="duplicate-chip">
              {from !== undefined && <IconMark icon={from.icon} name={from.name} />}
              <span>{d.translation}</span>
              <span className={f.duplicateWhere}>· {categoryNames(d, state.categories)}</span>
            </button>
            );
          })}
        </div>
      )}
      <label className={f.image}>
        {imageId === null ? <ImageIcon size={32} /> : <img src={imageURL(imageId)} alt="" />}
        <input
          type="file"
          accept="image/*"
          hidden
          disabled={busy || !online}
          onChange={(e) => {
            void pickImage(e.target.files?.[0]);
            e.target.value = '';
          }}
          data-testid="word-image-input"
        />
      </label>
      {imageId !== null && (
        <button type="button" className={`${ui.link} ${f.removePicture}`} disabled={busy} onClick={() => setImageId(null)}>
          Remove picture
        </button>
      )}
      {examples.map((ex, i) => (
        <div key={i} className={f.example}>
          <div className={f.exampleFields}>
            <input
              className={ui.input}
              value={ex.text}
              maxLength={500}
              placeholder={`Example (${targetLang})`}
              aria-label="Example"
              lang={lang}
              autoCorrect="off"
              spellCheck={false}
              onChange={(e) => setExamples(examples.map((x, j) => (j === i ? { ...x, text: e.target.value } : x)))}
              data-testid="example-text"
            />
            <input
              className={ui.input}
              value={ex.translation}
              maxLength={500}
              placeholder="Example translation"
              aria-label="Example translation"
              lang={state.settings.native_lang}
              onChange={(e) => setExamples(examples.map((x, j) => (j === i ? { ...x, translation: e.target.value } : x)))}
              data-testid="example-translation"
            />
          </div>
          <button type="button" className={f.removeExample} aria-label="Remove example" onClick={() => setExamples(examples.filter((_, j) => j !== i))}>
            <MinusCircle size={26} />
          </button>
        </div>
      ))}
      {examples.length > 0 && (
        <p className={ui.hint}>
          To highlight part of a phrase, wrap it in <span className={ui.hintMark}>#</span>: this phrase has a{' '}
          <span className={ui.hintMark}>#marked part#</span>.
        </p>
      )}
      <Group>
        <Row
          icon={<Plus size={24} className={ui.check} />}
          onClick={() => setExamples([...examples, { text: '', translation: '' }])}
          disabled={examples.length >= 10}
          testId="add-example"
        >
          New example
        </Row>
      </Group>
      {word === undefined && (
        <>
          <div className={f.gap} />
          <Group>
            <div className={f.toggleRow}>
              <span className={f.toggleLabel}>Start learning this word</span>
              <button
                type="button"
                className={f.help}
                aria-label="What does it mean?"
                onClick={() => setHelp(true)}
                data-testid="word-learning-help"
              >
                <Question size={24} />
              </button>
              <Switch checked={learning} onChange={setLearning} label="Start learning this word" testId="word-learning" />
            </div>
          </Group>
          <HelpSheet open={help} onClose={() => setHelp(false)} title="Start learning this word" testId="word-learning-hint">
            On: the word is Learning and comes first in Learn new. Off: the word is New and comes in Learn new in the usual
            order.
          </HelpSheet>
        </>
      )}
      {word !== undefined && word.categories.length === 1 && (
        <>
          <div className={f.gap} />
          <Group>
            <Row icon={<Trash size={24} />} onClick={() => void remove()} danger disabled={!online} testId="word-delete">
              Delete word
            </Row>
          </Group>
        </>
      )}
      <Sheet open={picker} onClose={() => setPicker(false)}>
        <CategorySections
          list={choices}
          aside={() => null}
          row={(c) => (
            <CategoryRow
              key={c.id}
              category={c}
              after={<CategoryCheck on={categoryIds.includes(c.id)} />}
              onClick={() => toggle(c)}
              testId="category-choice"
            />
          )}
        />
      </Sheet>
      <MenuSheet
        open={duplicate !== null}
        onClose={() => setDuplicate(null)}
        title={duplicate?.term ?? ''}
        subtitle={`${duplicate?.translation ?? ''} · in ${duplicate === null ? '' : categoryNames(duplicate, state.categories)}`}
        testId="duplicate-actions"
      >
        <Group>
          <Row
            icon={<PencilSimple size={22} weight="light" />}
            onClick={() => {
              const target = duplicate;
              setDuplicate(null);
              if (target !== null) {
                navigate(`/words/${target.id}/edit`, { replace: true });
              }
            }}
            testId="duplicate-edit"
          >
            Edit existing word
          </Row>
          {category !== undefined && duplicate !== null && !duplicate.categories.includes(category.id) && (
            <Row icon={<Plus size={22} weight="light" />} onClick={() => void addDuplicate()} disabled={!online} testId="duplicate-add">
              Add to “{category.name}”
            </Row>
          )}
        </Group>
      </MenuSheet>
      <CategorySheet open={newCategory} onClose={() => setNewCategory(false)} onSaved={(id) => setCategoryIds([id])} />
    </div>
  );
}

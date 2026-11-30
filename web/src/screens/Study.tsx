import {
  ArrowCounterClockwise,
  ArrowLeft,
  ArrowUUpLeft,
  ClipboardText,
  ClockCountdown,
  Copy,
  DotsThree,
  Eye,
  Keyboard,
  Minus,
  PencilSimple,
  Play,
  Plus,
  Prohibit,
  SpeakerHigh,
  SpeakerSlash,
  SquaresFour,
  Trash,
} from '@phosphor-icons/react';
import { type RefObject, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { useNavigate, useParams } from 'react-router';

import { imageURL, mutate, undoOf, vocab } from '../api/vocab';
import type { Action, Card, Category, Direction, Word } from '../api/types';
import { cardKey } from '../api/types';
import { addedLimit, saveAddedLimit } from '../learn/added';
import { newAction, undoAction } from '../learn/act';
import { categoriesOf, categoryNames } from '../learn/categories';
import { allowedNewWords, dueCards, dueWordCount, isLearning, learnedToday, mixedReviewsPerNew, nextReview, orderReview, whenText } from '../learn/queue';
import { wordStatus } from '../learn/status';
import { useDueTick } from '../learn/useDueTick';
import targetIcon from '../icons/emoji/target.svg';
import { iconUrl } from '../icons/icons';
import { langName } from '../langs';
import type { LocalState } from '../offline/copy';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { norm } from '../search/norm';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { useBack, useSwipeAction } from '../shell/nav';
import { MenuSheet, Sheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';
import { speech } from '../tts/speech';
import { useCanSpeak } from '../tts/useVoices';

import { enterCard, flyOut, holdMs, type Side } from './cardMotion';
import { CopySheet } from './CopySheet';
import { Examples } from './Examples';
import st from './study.module.css';

type Mode = 'learn' | 'review' | 'mixed';

export interface Item {
  kind: 'new' | 'review';
  wordId: number;
  direction: Direction;
  retrain?: boolean;
}

type Done = 'goal' | 'no-new' | 'no-review';

interface Entry {
  item: Item;
  action: Action | null;
  outcome: 'answered' | 'again' | 'retrain' | 'skipped' | 'menu';
}

const againAfter = 4;

function itemKey(item: Item): string {
  return item.kind === 'new' ? `new:${item.wordId}` : cardKey(item.wordId, item.direction);
}

function ordinal(n: number): string {
  const tens = n % 100;
  if (tens >= 11 && tens <= 13) {
    return `${n}th`;
  }
  const suffix = { 1: 'st', 2: 'nd', 3: 'rd' }[n % 10] ?? 'th';
  return `${n}${suffix}`;
}

export function Study() {
  const mode = (useParams().mode ?? 'learn') as Mode;
  const decks = useRef(new Map<Mode, Deck>());
  let deck = decks.current.get(mode);
  if (deck === undefined) {
    deck = new Deck();
    decks.current.set(mode, deck);
  }
  return <Session key={mode} mode={mode} deck={deck} />;
}

export class Deck {
  readonly seed = Math.floor(Math.random() * 2 ** 31);
  shown = 0;
  reviewed = 0;
  sinceNew = 0;
  limit = addedLimit();
  answered = new Set<string>();
  later = new Set<number>();
  again: { item: Item; at: number }[] = [];
  history: Entry[] = [];

  next(mode: Mode, state: LocalState): Item | Done {
    this.again = this.again.filter((a) => state.words.has(a.item.wordId));
    const newItem = (id: number): Item => ({ kind: 'new', wordId: id, direction: 'fwd' });
    const reviewItem = (c: Card): Item => ({ kind: 'review', wordId: c.word_id, direction: c.direction });
    const goal = learnedToday(state) >= this.target(state);
    if (mode === 'learn' && goal) {
      return 'goal';
    }
    const pile = goal ? this.again.filter((a) => a.item.kind !== 'new') : this.again;
    const dueAgain = pile.find((a) => a.at <= this.shown);
    if (dueAgain !== undefined) {
      return dueAgain.item;
    }
    if (mode === 'review') {
      const first = this.reviews(state)[0];
      return first === undefined ? (pile[0]?.item ?? 'no-review') : reviewItem(first);
    }
    const fresh = this.fresh(state);
    if (mode === 'learn') {
      const first = fresh[0];
      if (first !== undefined && !this.later.has(first)) {
        return newItem(first);
      }
      return pile[0]?.item ?? (first === undefined ? 'no-new' : newItem(first));
    }
    const reviews = this.reviews(state);
    const canNew = !goal && fresh[0] !== undefined;
    if (canNew && fresh[0] !== undefined && (this.sinceNew >= mixedReviewsPerNew || reviews.length === 0)) {
      return newItem(fresh[0]);
    }
    if (reviews[0] !== undefined) {
      return reviewItem(reviews[0]);
    }
    return pile[0]?.item ?? (goal ? 'goal' : 'no-review');
  }

  target(state: LocalState): number {
    return Math.max(state.settings.daily_goal, this.limit);
  }

  answer(item: Item, good: boolean, state: LocalState): Action | null {
    const key = itemKey(item);
    this.shown++;
    this.again = this.again.filter((a) => itemKey(a.item) !== key);
    if (!good && (item.kind === 'new' || item.retrain === true)) {
      this.again.push({ item, at: this.shown + againAfter });
      const start =
        item.kind === 'new' && !isLearning(state.cards.get(cardKey(item.wordId, 'fwd'))) ? newAction('start', { word_id: item.wordId }) : null;
      this.history.push({ item, action: start, outcome: 'again' });
      return start;
    }
    if (item.kind === 'review' && good) {
      this.reviewed++;
    }
    if (item.retrain === true) {
      this.history.push({ item, action: null, outcome: 'skipped' });
      return null;
    }
    this.answered.add(key);
    if (item.kind === 'review') {
      this.sinceNew++;
    } else {
      this.sinceNew = 0;
    }
    if (item.kind === 'review' && !good) {
      this.again.push({ item: { ...item, retrain: true }, at: this.shown + againAfter });
    }
    const action = newAction(good ? 'got' : 'missed', { word_id: item.wordId, direction: item.direction });
    this.history.push({ item, action, outcome: item.kind === 'review' && !good ? 'retrain' : 'answered' });
    return action;
  }

  undo(): Entry | undefined {
    const entry = this.history.pop();
    if (entry === undefined) {
      return undefined;
    }
    const key = itemKey(entry.item);
    if (entry.outcome === 'menu') {
      this.later.delete(entry.item.wordId);
    } else {
      this.shown = Math.max(0, this.shown - 1);
    }
    this.again = this.again.filter((a) => itemKey(a.item) !== key);
    if (entry.item.retrain === true) {
      this.again.push({ item: entry.item, at: this.shown });
    } else {
      this.answered.delete(key);
    }
    if (entry.item.kind === 'review' && (entry.outcome === 'answered' || entry.outcome === 'skipped')) {
      this.reviewed = Math.max(0, this.reviewed - 1);
    }
    return entry;
  }

  progress(due: number): number {
    const missed = this.again.filter((a) => a.item.retrain === true).length;
    return this.reviewed / Math.max(1, this.reviewed + due + missed);
  }

  private fresh(state: LocalState): number[] {
    const waiting = allowedNewWords(state, this.target(state)).filter((id) => !this.answered.has(`new:${id}`) && !this.again.some((a) => a.item.wordId === id));
    return [...waiting.filter((id) => !this.later.has(id)), ...waiting.filter((id) => this.later.has(id))];
  }

  private reviews(state: LocalState): Card[] {
    return orderReview(
      dueCards(state).filter((c) => !this.answered.has(cardKey(c.word_id, c.direction))),
      this.seed,
    );
  }
}

const dashPitch = 9;
const dotPitch = 6;

export function goalBarShape(width: number, target: number): 'dashes' | 'dots' | 'line' {
  const pitch = width / target;
  if (pitch >= dashPitch) {
    return 'dashes';
  }
  return pitch >= dotPitch ? 'dots' : 'line';
}

function GoalBar({ learned, target }: { learned: number; target: number }) {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);

  useLayoutEffect(() => {
    const node = ref.current;
    if (node === null) {
      return undefined;
    }
    setWidth(node.clientWidth);
    const observer = new ResizeObserver(() => setWidth(node.clientWidth));
    observer.observe(node);
    return () => observer.disconnect();
  }, []);

  const shape = goalBarShape(width, target);
  if (shape === 'line') {
    return (
      <div ref={ref} className={st.goalLine} data-testid="goal-bar" data-shape={shape}>
        <span style={{ transform: `scaleX(${Math.min(1, learned / target)})` }} />
      </div>
    );
  }
  return (
    <div ref={ref} className={shape === 'dots' ? `${st.goalBar} ${st.goalDots}` : st.goalBar} data-testid="goal-bar" data-shape={shape}>
      {Array.from({ length: target }, (_, i) => (
        <span key={i} className={i < learned ? `${st.goalStep} ${st.goalDone}` : st.goalStep} />
      ))}
    </div>
  );
}

function Session({ mode, deck }: { mode: Mode; deck: Deck }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const back = useBack('/');
  useSwipeAction(back);
  const toast = useToast();
  const [current, setCurrent] = useState<Item | Done | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [menu, setMenu] = useState(false);
  const [addMore, setAddMore] = useState(false);
  const [copyOf, setCopyOf] = useState<number | null>(null);
  const [serial, setSerial] = useState(0);
  const [pressed, setPressed] = useState<boolean | null>(null);
  const [sending, setSending] = useState<boolean | null>(null);
  const cardNode = useRef<HTMLDivElement>(null);
  const animateIn = useRef(false);
  const busy = useRef(false);
  const timer = useRef<number | null>(null);
  const pending = useRef<(() => void) | null>(null);

  const advance = (animate = true) => {
    setRevealed(false);
    setPressed(null);
    animateIn.current = animate;
    setSerial((n) => n + 1);
    setCurrent(deck.next(mode, session.copy.state));
  };

  const commit = () => {
    const fn = pending.current;
    pending.current = null;
    fn?.();
  };

  const after = (ms: number, fn: () => void) => {
    timer.current = window.setTimeout(() => {
      timer.current = null;
      fn();
    }, ms);
  };

  useEffect(
    () => () => {
      if (timer.current !== null) {
        window.clearTimeout(timer.current);
      }
      commit();
    },
    [],
  );

  useLayoutEffect(() => {
    const node = cardNode.current;
    if (node === null || !animateIn.current) {
      busy.current = false;
      return;
    }
    busy.current = true;
    node.dataset.moving = 'true';
    const release = () => {
      delete node.dataset.moving;
      if (cardNode.current === node) {
        busy.current = false;
      }
    };
    void enterCard(node).finished.then(release, release);
  }, [serial]);

  useEffect(() => {
    if (current === null) {
      advance(false);
    }
  }, [current]);

  const item = typeof current === 'object' ? current : null;
  const word = item === null ? undefined : state.words.get(item.wordId);
  const categories = word === undefined ? [] : categoriesOf(word, state.categories);
  const category = categories.find((c) => state.study.has(c.id)) ?? categories[0];

  useEffect(() => {
    if (item !== null && (word === undefined || category === undefined)) {
      advance();
    }
  }, [item, word, category]);

  useEffect(() => {
    if (typeof current !== 'string') {
      return;
    }
    const next = deck.next(mode, state);
    if (typeof next !== 'string' && next.kind === 'new') {
      advance();
    }
  }, [state]);

  const answer = (good: boolean) => {
    if (item === null) {
      return;
    }
    const action = deck.answer(item, good, session.copy.state);
    if (action !== null) {
      void session.sync.enqueue(action);
    }
    advance();
  };

  const press = (good: boolean) => {
    if (busy.current || item === null) {
      return;
    }
    busy.current = true;
    if (cardNode.current !== null) {
      cardNode.current.dataset.moving = 'true';
    }
    setPressed(good);
    const side: Side = good ? 'left' : 'right';
    pending.current = () => answer(good);
    after(holdMs, () => after(cardNode.current === null ? 0 : flyOut(cardNode.current, side), commit));
  };

  const pronounce = sending ?? state.settings.auto_pronounce;
  const togglePronounce = async () => {
    if (sending !== null) {
      return;
    }
    setSending(!pronounce);
    try {
      await mutate(session, 'PATCH', '/api/settings', { auto_pronounce: !pronounce });
    } catch (err) {
      toast(errorText(err));
    } finally {
      setSending(null);
    }
  };
  const undo = async () => {
    if (busy.current) {
      return;
    }
    const entry = deck.undo();
    if (entry === undefined) {
      return;
    }
    if (entry.action !== null) {
      await undoAction(session, entry.action);
    }
    setRevealed(false);
    setPressed(null);
    animateIn.current = true;
    setSerial((n) => n + 1);
    setCurrent(entry.item);
  };

  const skipWith = (kind: 'known' | 'reset' | 'later' | 'pause') => {
    if (item === null) {
      return;
    }
    setMenu(false);
    deck.again = deck.again.filter((a) => itemKey(a.item) !== itemKey(item));
    const action = newAction(kind, { word_id: item.wordId });
    void session.sync.enqueue(action);
    if (kind === 'later') {
      deck.later.add(item.wordId);
    } else {
      deck.answered.add(itemKey(item));
    }
    deck.history.push({ item, action, outcome: 'menu' });
    advance();
  };

  const remove = async () => {
    if (item === null || category === undefined) {
      return;
    }
    setMenu(false);
    try {
      const res = await vocab.deleteWord(session, item.wordId, category.id);
      deck.answered.add(itemKey(item));
      if (session.copy.state.words.has(item.wordId)) {
        advance();
      }
      toast('Word deleted', { undo: undoOf(session, res.undo_id) });
    } catch (err) {
      toast(errorText(err));
    }
  };

  const tick = useDueTick(state);
  const reviewTotal = useMemo(() => dueCards(state).length, [state, tick]);
  const dueWords = useMemo(() => dueWordCount(state), [state, tick]);
  const learned = useMemo(() => learnedToday(state), [state, tick]);
  const activeKind = item?.kind ?? (current === 'no-review' || (current === null && mode === 'review') ? 'review' : 'new');

  return (
    <div className={st.screen}>
      <div className={st.top}>
        <button type="button" className={ui.round} aria-label="Back" onClick={back} data-testid="study-back">
          <ArrowLeft size={22} />
        </button>
        <div className={st.segments}>
          <button
            type="button"
            className={activeKind === 'new' ? `${st.segment} ${st.segmentOn}` : st.segment}
            onClick={() => mode !== 'learn' && navigate('/study/learn', { replace: true })}
            data-testid="segment-learn"
          >
            Learn new
          </button>
          <button
            type="button"
            className={activeKind === 'review' ? `${st.segment} ${st.segmentOn}` : st.segment}
            onClick={() => mode !== 'review' && navigate('/study/review', { replace: true })}
            data-testid="segment-review"
          >
            Review
            {dueWords > 0 && <span className={st.badge}>{dueWords}</span>}
          </button>
        </div>
      </div>
      {typeof current !== 'string' && (
        <>
          <div className={st.progressRow}>
            <span data-testid="study-count">
              {activeKind === 'new'
                ? `${learned} new ${learned === 1 ? 'word' : 'words'} learned`
                : `${deck.reviewed} ${deck.reviewed === 1 ? 'word' : 'words'} reviewed`}
            </span>
            <div className={st.progressTools}>
              <button
                type="button"
                className={pronounce ? st.undo : `${st.undo} ${st.soundOff}`}
                aria-label="Auto-pronounce words"
                aria-pressed={pronounce}
                disabled={!online}
                onClick={() => void togglePronounce()}
                data-testid="study-pronounce"
              >
                {pronounce ? <SpeakerHigh size={24} /> : <SpeakerSlash size={24} />}
              </button>
              <button
                type="button"
                className={st.undo}
                aria-label="Undo"
                disabled={deck.history.length === 0}
                onClick={() => void undo()}
                data-testid="study-undo"
              >
                <ArrowUUpLeft size={24} />
              </button>
            </div>
          </div>
          {activeKind === 'new' ? (
            <GoalBar learned={learned} target={deck.target(state)} />
          ) : (
            <div className={st.reviewBar}>
              <span style={{ transform: `scaleX(${deck.progress(reviewTotal)})` }} />
            </div>
          )}
        </>
      )}
      <div className={st.stage}>
        {typeof current === 'string' && (
          <Finished
            done={current}
            learned={learned}
            canUndo={deck.history.length > 0}
            onUndo={() => void undo()}
            onAddMore={() => setAddMore(true)}
            onReview={() => advance()}
            onBack={back}
          />
        )}
        {item !== null && word !== undefined && category !== undefined && (
          <CardView
            key={serial}
            nodeRef={cardNode}
            item={item}
            word={word}
            category={category}
            revealed={revealed}
            pressed={pressed}
            onReveal={() => setRevealed(true)}
            onAnswer={press}
            onMenu={() => setMenu(true)}
            step={serial}
          />
        )}
      </div>
      <MenuSheet
        open={menu}
        onClose={() => setMenu(false)}
        title={word?.term ?? ''}
        subtitle={`${word?.translation ?? ''} · in ${word === undefined ? '' : categoryNames(word, state.categories)}`}
        testId="card-menu"
      >
        <Group>
          {word !== undefined && (
            <Row icon={<PencilSimple size={22} weight="light" />} disabled={!online} onClick={() => {
              setMenu(false);
              navigate(`/words/${word.id}/edit`);
            }}>
              Edit
            </Row>
          )}
          <Row icon={<Copy size={22} weight="light" />} disabled={!online} onClick={() => {
            setMenu(false);
            setCopyOf(word?.id ?? null);
          }}>
            Copy to category…
          </Row>
        </Group>
        <Group>
          {item?.kind === 'new' && (
            <Row icon={<ClockCountdown size={22} weight="light" />} onClick={() => skipWith('later')} testId="card-later">
              Show this word later
            </Row>
          )}
          {item?.kind === 'new' && (
            <Row icon={<Prohibit size={22} weight="light" />} onClick={() => skipWith('pause')} testId="card-pause">
              Don't learn this word
            </Row>
          )}
          <Row icon={<ClipboardText size={22} weight="light" />} onClick={() => skipWith('known')} testId="card-known">
            Mark as already known
          </Row>
          {item?.kind === 'review' && (
            <Row icon={<ArrowCounterClockwise size={22} weight="light" />} onClick={() => skipWith('reset')} testId="card-reset">
              Reset word progress
            </Row>
          )}
        </Group>
        {word?.categories.length === 1 && (
          <Group>
            <Row icon={<Trash size={22} weight="light" />} danger disabled={!online} onClick={() => void remove()} testId="card-delete">
              Delete word
            </Row>
          </Group>
        )}
      </MenuSheet>
      <CopySheet wordId={copyOf} onClose={() => setCopyOf(null)} />
      <AddMoreSheet
        open={addMore}
        onClose={() => setAddMore(false)}
        onContinue={(count) => {
          deck.limit = learned + count;
          saveAddedLimit(deck.limit);
          setAddMore(false);
          advance();
        }}
      />
    </div>
  );
}

interface CardViewProps {
  nodeRef: RefObject<HTMLDivElement | null>;
  item: Item;
  word: Word;
  category: Category;
  revealed: boolean;
  pressed: boolean | null;
  onReveal: () => void;
  onAnswer: (good: boolean) => void;
  onMenu: () => void;
  step: number;
}

function CardView({ nodeRef, item, word, category, revealed, pressed, onReveal, onAnswer, onMenu, step }: CardViewProps) {
  const state = useLocal();
  const settings = state.settings;
  const canSpeak = useCanSpeak(category.lang);
  const [exercise, setExercise] = useState<'type' | 'choose' | null>(null);
  const [verdict, setVerdict] = useState<boolean | null>(null);
  const [typed, setTyped] = useState('');
  const verdictTimer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(verdictTimer.current), []);
  const card = state.cards.get(cardKey(word.id, item.direction));
  const reverse = item.direction === 'rev';
  const nativeFirst = item.kind === 'new' && settings.new_side_first === 'native';
  const frontIsTarget = !reverse && !nativeFirst;
  const say = (text: string) => void speech.speak(text, category.lang, settings.speech_rate);

  const spoken = useRef(false);
  useEffect(() => {
    if (!settings.auto_pronounce) {
      spoken.current = false;
      return;
    }
    if (!spoken.current && canSpeak && navigator.userActivation?.hasBeenActive !== false && (frontIsTarget || revealed)) {
      spoken.current = true;
      say(word.term);
    }
  }, [canSpeak, revealed, settings.auto_pronounce]);

  const options = useMemo(() => {
    if (!reverse) {
      return [];
    }
    const same = (state.wordsByCategory.get(category.id) ?? []).filter((id) => id !== word.id);
    let pool = same;
    if (pool.length < 3) {
      pool = [...state.words.values()]
        .filter((w) => w.id !== word.id && w.lang === word.lang)
        .map((w) => w.id);
    }
    const picked = [...pool].sort(() => Math.random() - 0.5).slice(0, 3);
    return [word.id, ...picked].sort(() => Math.random() - 0.5).map((id) => state.words.get(id)).filter((w): w is Word => w !== undefined);
  }, [word.id]);

  const judge = (good: boolean) => {
    setVerdict(good);
    onReveal();
    verdictTimer.current = window.setTimeout(() => onAnswer(good), good ? 600 : 1400);
  };

  const learning = wordStatus(word, state.cards, settings).kind === 'learning';
  const status =
    item.kind === 'new'
      ? learning
        ? { label: 'Learning', color: 'learning' }
        : { label: 'New', color: 'textFaint' }
      : {
          label: `${ordinal((card?.reps ?? 0) + 1)} review`,
          color: 'review',
        };

  const targetBlock = (
    <>
      <div className={st.termRow}>
        <div className={st.term} data-testid="card-term">
          {word.term}
        </div>
        <button type="button" className={ui.speak} aria-label="Listen" disabled={!canSpeak} onClick={() => say(word.term)}>
          <Play size={22} />
        </button>
      </div>
      {settings.show_transcription && word.transcription !== '' && <div className={st.transcription}>{word.transcription}</div>}
    </>
  );
  const nativeBlock = (
    <div className={st.translation} data-testid="card-translation">
      {word.translation}
    </div>
  );

  return (
    <div
      ref={nodeRef}
      className={st.card}
      data-testid="card"
      data-step={step}
      data-kind={item.kind}
      data-direction={item.direction}
    >
      <div className={st.cardTop}>
        <span className={st.status}>
          <span className={ui.dot} style={{ background: `var(--recall-${status.color})` }} />
          <span data-testid="card-status">{status.label}</span>
        </span>
        <button type="button" className={st.more} aria-label="Card actions" onClick={onMenu} data-testid="card-more">
          <DotsThree size={20} weight="bold" />
        </button>
      </div>
      <div className={st.meta}>
        {langName(category.lang)} · {category.name}
      </div>
      <div className={st.front}>{frontIsTarget ? targetBlock : nativeBlock}</div>
      {!revealed && exercise === null && (
        <div className={st.tools}>
          {reverse && (
            <button type="button" className={st.tool} aria-label="Type the answer" onClick={() => setExercise('type')} data-testid="card-type">
              <Keyboard size={28} weight="fill" />
            </button>
          )}
          <button type="button" className={st.tool} aria-label="Show the answer" onClick={onReveal} data-testid="card-reveal">
            <Eye size={28} weight="fill" />
          </button>
          {reverse && (
            <button type="button" className={st.tool} aria-label="Choose the answer" onClick={() => setExercise('choose')} data-testid="card-choose">
              <SquaresFour size={28} weight="fill" />
            </button>
          )}
        </div>
      )}
      {!revealed && exercise === 'type' && (
        <form
          className={st.typeForm}
          onSubmit={(e) => {
            e.preventDefault();
            judge(norm(typed) === norm(word.term));
          }}
        >
          <input className={st.typeInput} autoFocus lang={category.lang} value={typed} onChange={(e) => setTyped(e.target.value)} aria-label="Your answer" data-testid="card-answer" />
          <button type="submit" className={st.check}>
            Check
          </button>
        </form>
      )}
      {!revealed && exercise === 'choose' && (
        <div className={st.choices}>
          {options.map((o) => (
            <button key={o.id} type="button" className={st.choice} onClick={() => judge(o.id === word.id)} data-testid="card-option">
              {o.term}
            </button>
          ))}
        </div>
      )}
      {revealed && (
        <div className={verdict === null ? st.back : verdict ? `${st.back} ${st.right}` : `${st.back} ${st.wrong}`} data-testid="card-back">
          {frontIsTarget ? nativeBlock : targetBlock}
          {word.image_id !== null && <img className={st.image} src={imageURL(word.image_id)} alt="" />}
          <Examples examples={word.examples} lang={category.lang} />
        </div>
      )}
      <div className={st.answers}>
        <button type="button" className={pressed === true ? `${st.answer} ${st.got} ${st.filled}` : `${st.answer} ${st.got}`} onClick={() => onAnswer(true)} data-testid="answer-got">
          <span className={st.answerTitle}>Got it</span>
          {item.kind === 'new' && <span className={st.answerHint}>moves to review</span>}
        </button>
        <span className={st.grip} />
        <button type="button" className={pressed === false ? `${st.answer} ${st.missed} ${st.filled}` : `${st.answer} ${st.missed}`} onClick={() => onAnswer(false)} data-testid="answer-again">
          <span className={st.answerTitle}>{item.kind === 'new' ? 'Show again' : 'Missed it'}</span>
          {item.kind === 'new' && <span className={st.answerHint}>keep learning</span>}
        </button>
      </div>
    </div>
  );
}

interface FinishedProps {
  done: Done;
  learned: number;
  canUndo: boolean;
  onUndo: () => void;
  onAddMore: () => void;
  onReview: () => void;
  onBack: () => void;
}

function Finished({ done, learned, canUndo, onUndo, onAddMore, onReview, onBack }: FinishedProps) {
  const state = useLocal();
  const navigate = useNavigate();
  useDueTick(state);
  const reviews = dueCards(state).length;
  const upcoming = nextReview(state);
  const toTab = (tab: 'learn' | 'review') => navigate(`/study/${tab}`, { replace: true });

  useEffect(() => {
    if (done === 'no-review' && reviews > 0) {
      onReview();
    }
  }, [done, reviews]);

  return (
    <div className={st.finished} data-testid={`done-${done}`}>
      {canUndo && (
        <button type="button" className={`${st.undo} ${st.finishedUndo}`} aria-label="Undo" onClick={onUndo} data-testid="study-undo">
          <ArrowUUpLeft size={24} />
        </button>
      )}
      <img className={st.finishedIcon} src={{ goal: targetIcon, 'no-new': iconUrl('books'), 'no-review': iconUrl('clock') }[done]} alt="" />
      {done === 'goal' && (
        <div className={st.finishedCenter}>
          <h1>Nice job!</h1>
          <p>Today you&apos;ve learned</p>
          <strong>
            {learned} new {learned === 1 ? 'word' : 'words'}
          </strong>
        </div>
      )}
      {done === 'no-new' && (
        <div className={st.finishedText}>
          <h2>No new words left</h2>
          <p>All the words of the chosen categories are in learning. Choose more categories to learn new words.</p>
        </div>
      )}
      {done === 'no-review' && (
        <div className={st.finishedText}>
          <h2>{upcoming === null ? 'No words to review yet' : `Words for review will show up ${whenText(upcoming)}`}</h2>
          <p>Learned words are queued for review. Time intervals between the reviews increase, starting from 30 minutes.</p>
          <p>Words that you remember well appear less often. Difficult words appear more often.</p>
          <p>
            Once you have reviewed a word successfully after a long enough interval, it becomes “Mastered” (see the{' '}
            <em>Interval to become “Mastered”</em> setting).
          </p>
        </div>
      )}
      <div className={st.finishedActions}>
        {done === 'goal' && (
          <button type="button" className={st.primary} onClick={onAddMore} data-testid="add-more">
            Add more new words
          </button>
        )}
        {done === 'no-new' && (
          <button type="button" className={st.primary} onClick={() => navigate('/choose')} data-testid="choose-more">
            Choose categories
          </button>
        )}
        {done === 'no-review' ? (
          <>
            <button type="button" className={st.primary} onClick={() => toTab('learn')} data-testid="learn-more">
              Learn new words
            </button>
            <button type="button" className={st.link} onClick={onBack} data-testid="come-back-later">
              Come back later
            </button>
          </>
        ) : (
          <button type="button" className={st.link} onClick={() => toTab('review')} data-testid="review-more">
            Review words
          </button>
        )}
      </div>
    </div>
  );
}

const addMoreStart = 5;

function AddMoreSheet({ open, onClose, onContinue }: { open: boolean; onClose: () => void; onContinue: (count: number) => void }) {
  const [count, setCount] = useState(addMoreStart);
  return (
    <Sheet open={open} onClose={onClose} testId="add-more-sheet">
      <div className={st.stepperRow}>
        <span>Add more new words</span>
        <span className={st.stepper}>
          <button type="button" aria-label="Fewer" disabled={count <= 1} onClick={() => setCount((n) => n - 1)} data-testid="add-more-minus">
            <Minus size={20} />
          </button>
          <span data-testid="add-more-count">{count}</span>
          <button type="button" aria-label="More" onClick={() => setCount((n) => n + 1)} data-testid="add-more-plus">
            <Plus size={20} />
          </button>
        </span>
      </div>
      <div className={st.sheetActions}>
        <button type="button" className={st.link} onClick={onClose}>
          Cancel
        </button>
        <button type="button" className={st.primary} onClick={() => onContinue(count)} data-testid="add-more-continue">
          Continue
        </button>
      </div>
    </Sheet>
  );
}

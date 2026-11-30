import { ArrowLeft, Check, Copy, FileText, UploadSimple, X } from '@phosphor-icons/react';
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router';

import { ApiError } from '../api/client';
import { applyPlan, formatNote, makePlan, maxImportBytes, type Plan, type PlanRow, type Rule, type Target } from '../api/importing';
import type { Word } from '../api/types';
import { undoOf } from '../api/vocab';
import { IconMark } from '../icons/IconTile';
import { categoryNames } from '../learn/categories';
import { langName } from '../langs';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { norm } from '../search/norm';
import { OfflineNote, Switch } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { go, historyIndex, useBack, useSheetClose } from '../shell/nav';
import { Segmented } from '../shell/Segmented';
import { Sheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import { recall, remember } from '../storage';
import shell from '../shell/shell.module.css';
import ui from '../shell/ui.module.css';

import { CategoryRow, CategorySections, useSortedCategories } from './CategoryList';
import { CategorySheet } from './CategorySheet';
import s from './import.module.css';

type Filter = 'all' | 'new' | 'dup' | 'error';
type Step = 'pick' | 'preview' | 'rules';
type Source = 'file' | 'text';

const pastedName = 'Pasted text';
const lastCategoryKey = 'recall.import.category';
const studyKey = 'recall.import.study';
const learnKey = 'recall.import.learn';
const sources: readonly { value: Source; label: string }[] = [
  { value: 'file', label: 'File' },
  { value: 'text', label: 'Text' },
];

const stepDepth: Record<Step, number> = { pick: 0, preview: 1, rules: 2 };

const rules: readonly { value: Rule; label: string; text: string }[] = [
  { value: 'skip', label: 'Skip', text: 'Keep the existing word as is. The file row is ignored.' },
  { value: 'use', label: 'Use existing', text: 'Put the existing word into this category too, as it is. Its progress is kept.' },
  { value: 'update', label: 'Update', text: 'Replace translation, transcription and examples with the file and put the word into this category. Learning progress is kept.' },
  { value: 'merge', label: 'Merge', text: 'Keep existing fields, fill in empty ones, add new examples from the file and put the word into this category.' },
  { value: 'add', label: 'Add as a separate word', text: 'Import a second copy with its own progress.' },
];

const formats: readonly { title: string; text: string; example: string }[] = [
  {
    title: 'Recall CSV',
    text: 'What export writes: fields in quotes, separated by ;. Word, transcription, translation, then pairs of an example and its translation.',
    example: '"μπορώ";"боро";"мочь"\n"ο πατέρας";"о патэрас";"отец";"Ο πατέρας μου είναι γιατρός.";"Мой отец врач."',
  },
  {
    title: 'Table',
    text: 'Cells copied from Excel, Numbers or Google Sheets, or a table saved from them as .csv or .tsv. Two columns are the word and its translation; a header row sets the order.',
    example: 'word\ttranslation\nσπίτι\tдом',
  },
  {
    title: 'List',
    text: 'Lines from notes or chats: a word and its translation, split by a dash, = or a colon. A transcription may follow the word in [ ].',
    example: 'νερό - вода\napple [ˈæpəl] - яблоко',
  },
  {
    title: 'Anki',
    text: 'A deck exported as “Notes in Plain Text” (.txt). The first two fields are the word and its translation; tags and HTML are dropped.',
    example: '#separator:tab\n#html:true\nσπίτι\tдом\tnouns',
  },
];

const shortRules = rules.map((r) => ({ value: r.value, label: r.value === 'add' ? 'Add' : r.value === 'use' ? 'Use' : r.label }));

function closest(row: PlanRow): Word | undefined {
  return row.existing?.find((w) => norm(w.translation) === norm(row.translation)) ?? row.existing?.[0];
}

function baseName(file: string): string {
  return file.replace(/\.[^.]+$/u, '');
}

function TargetLabel({ icon, name, lang, children }: { icon: string | null; name: string; lang: string; children?: ReactNode }) {
  return (
    <span className={s.target}>
      {children}
      <IconMark icon={icon} name={name} /> {name} · {langName(lang)}
    </span>
  );
}

export function Import() {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const toast = useToast();
  const [query] = useSearchParams();
  const { all } = useSortedCategories();
  const wanted = Number(query.get('category'));
  const [categoryId, setCategoryId] = useState<number | undefined>(() => {
    const starts = [wanted, Number(recall(lastCategoryKey, ''))];
    return starts.find((id) => all.some((c) => c.id === id)) ?? all[0]?.id;
  });
  const [mode, setMode] = useState<'existing' | 'new'>(all.length === 0 ? 'new' : 'existing');
  const [newTarget, setNewTarget] = useState<{ name: string; lang: string; icon: string } | null>(null);
  const [file, setFile] = useState<File | null>(null);
  const [source, setSource] = useState<Source>('file');
  const [text, setText] = useState('');
  const [plan, setPlan] = useState<Plan | null>(null);
  const location = useLocation();
  const entryStep = (location.state as { step?: Step } | null)?.step ?? 'pick';
  const [startIdx] = useState(() => historyIndex() - stepDepth[entryStep]);
  const mounted = useRef(false);
  const rewound = useRef(false);
  const [picker, setPicker] = useState(false);
  const [newSheet, setNewSheet] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [rule, setRule] = useState<Rule>('skip');
  const [overrides, setOverrides] = useState<Record<string, Rule>>({});
  const [selected, setSelected] = useState<Set<number>>(new Set());
  const [filter, setFilter] = useState<Filter>('all');
  const [study, setStudy] = useState(() => recall(studyKey, '1') === '1');
  const [startLearning, setStartLearning] = useState(() => recall(learnKey, '0') === '1');

  const category = categoryId === undefined ? undefined : state.categories.get(categoryId);
  const planTarget = plan?.target.category_id;
  const alreadyStudied = planTarget !== undefined && state.study.has(planTarget);
  const studyOn = alreadyStudied || study;
  const close = useBack('/vocabulary');
  const step: Step = plan === null ? 'pick' : entryStep;
  const stepBack = () => void go(-1);
  const openStep = (next: Step) => {
    if (mounted.current) {
      const at = historyIndex() - startIdx;
      void navigate(location.pathname + location.search, { state: { step: next }, replace: at >= stepDepth[next] });
    }
  };

  useEffect(() => {
    mounted.current = true;
    if (!rewound.current && historyIndex() > startIdx) {
      rewound.current = true;
      void go(startIdx - historyIndex());
    }
    return () => {
      mounted.current = false;
    };
  }, []);

  const leave = async (target: number) => {
    if (!mounted.current) {
      return;
    }
    const depth = historyIndex() - startIdx;
    if (depth > 0) {
      await go(-depth);
    }
    if (startIdx > 0 && target === wanted) {
      await go(-1);
    } else {
      await go(`/vocabulary/${target}`, { replace: true });
    }
  };

  const exit = async () => {
    if (!mounted.current) {
      return;
    }
    const depth = historyIndex() - startIdx;
    if (startIdx > 0) {
      await go(-(depth + 1));
      return;
    }
    if (depth > 0) {
      await go(-depth);
    }
    await go('/vocabulary', { replace: true });
  };
  useSheetClose(() => void exit());

  const buildPlan = async (chosen: File, target: Target) => {
    setBusy(true);
    setError('');
    try {
      const p = await makePlan(chosen, target);
      setPlan(p);
      setSelected(new Set(p.rows.filter((r) => r.status !== 'error' && r.status !== 'in_file_dup').map((r) => r.line)));
      setOverrides({});
      openStep('preview');
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  };

  const choose = (chosen: File | undefined) => {
    if (chosen === undefined) {
      return;
    }
    setFile(chosen);
    if (mode === 'existing' && categoryId !== undefined) {
      void buildPlan(chosen, { categoryId });
    } else if (newTarget !== null) {
      void buildPlan(chosen, newTarget);
    } else {
      setNewSheet(true);
    }
  };

  const previewText = () => {
    setError('');
    if (new Blob([text]).size > maxImportBytes) {
      setError(`The text is too long: up to ${maxImportBytes >> 20} MB.`);
      return;
    }
    choose(new File([text], pastedName, { type: 'text/plain' }));
  };

  const ruleOf = (row: PlanRow): Rule => overrides[String(row.line)] ?? rule;
  const counts = useMemo(() => {
    const rows = plan?.rows ?? [];
    return {
      all: rows.length,
      new: rows.filter((r) => r.status === 'new').length,
      dup: rows.filter((r) => r.status === 'duplicate' || r.status === 'same' || r.status === 'in_file_dup').length,
      error: rows.filter((r) => r.status === 'error').length,
    };
  }, [plan]);
  const selectable = (plan?.rows ?? []).filter((r) => r.status !== 'error');
  const importing = (plan?.rows ?? []).filter(
    (r) => selected.has(r.line) && r.status !== 'error' && !(r.status !== 'new' && r.status !== 'in_file_dup' && ruleOf(r) === 'skip'),
  ).length;
  const shown = (plan?.rows ?? []).filter(
    (r) =>
      filter === 'all' ||
      (filter === 'new' && r.status === 'new') ||
      (filter === 'error' && r.status === 'error') ||
      (filter === 'dup' && (r.status === 'duplicate' || r.status === 'same' || r.status === 'in_file_dup')),
  );
  const duplicates = (plan?.rows ?? []).filter((r) => r.status === 'duplicate' || r.status === 'same');

  const toggle = (line: number) => {
    const next = new Set(selected);
    if (next.has(line)) {
      next.delete(line);
    } else {
      next.add(line);
    }
    setSelected(next);
  };

  const apply = async () => {
    if (plan === null) {
      return;
    }
    setBusy(true);
    setError('');
    try {
      const res = await applyPlan(session, {
        plan_id: plan.plan_id,
        lines: [...selected],
        rule,
        overrides,
        study: studyOn,
        start_learning: studyOn && startLearning,
      });
      const { added, used, updated } = res.summary;
      remember(lastCategoryKey, String(res.summary.category_id));
      if (!alreadyStudied) {
        remember(studyKey, study ? '1' : '0');
      }
      if (studyOn) {
        remember(learnKey, startLearning ? '1' : '0');
      }
      await leave(res.summary.category_id);
      toast(`Imported ${added} new${used > 0 ? `, ${used} existing` : ''}${updated > 0 ? `, updated ${updated}` : ''}`, {
        undo: undoOf(session, res.undo_id),
      });
    } catch (err) {
      if (err instanceof ApiError && err.code === 'plan_expired') {
        setPlan(null);
        stepBack();
        setError('The import has expired. Choose the file again.');
      } else {
        setError(errorText(err));
      }
    } finally {
      setBusy(false);
    }
  };

  const status = (row: PlanRow) => {
    switch (row.status) {
      case 'new':
        return <span className={`${s.chip} ${s.chipNew}`}>new</span>;
      case 'same':
        return <span className={`${s.chip} ${s.chipSkip}`}>exists · {ruleOf(row)}</span>;
      case 'duplicate':
        return <span className={ruleOf(row) === 'skip' ? `${s.chip} ${s.chipSkip}` : `${s.chip} ${s.chipUpdate}`}>exists · {ruleOf(row)}</span>;
      case 'in_file_dup':
        return <span className={`${s.chip} ${s.chipSkip}`}>twice in file</span>;
      case 'error':
        return <span className={`${s.chip} ${s.chipError}`}>{row.error}</span>;
    }
  };

  if (step === 'rules' && plan !== null) {
    return (
      <div className={s.page} data-testid="import-rules">
        <div className={ui.header}>
          <button type="button" className={ui.round} aria-label="Back" onClick={stepBack}>
            <ArrowLeft size={22} />
          </button>
          <div className={ui.headerTitle}>
            <span>Duplicates</span>
          </div>
          <button type="button" className={ui.pill} onClick={stepBack}>
            Done
          </button>
        </div>
        <Group label="If a word already exists">
          {rules.map((r) => (
            <button key={r.value} type="button" className={s.rule} onClick={() => setRule(r.value)} data-testid={`rule-${r.value}`}>
              <span className={rule === r.value ? `${s.radio} ${s.radioOn}` : s.radio} />
              <span className={s.ruleBody}>
                <span className={s.ruleTitle}>{r.label}</span>
                <span className={s.ruleText}>{r.text}</span>
              </span>
            </button>
          ))}
        </Group>
        <p className={ui.hint}>Applies to all duplicates. Words match ignoring accents and case. You can override a single word below.</p>
        <div className={s.label}>Duplicates in this file · {duplicates.length}</div>
        {duplicates.map((row) => {
          const existing = closest(row);
          return (
            <div key={row.line} className={s.dup}>
              <div className={s.compare}>
                <div className={s.side}>
                  <span className={s.sideLabel}>In {existing === undefined ? '' : categoryNames(existing, state.categories)}</span>
                  <span className={s.sideTerm}>{existing?.term}</span>
                  <span>{existing?.translation}</span>
                </div>
                <div className={s.side}>
                  <span className={s.sideLabel}>In file</span>
                  <span className={s.sideTerm}>{row.term}</span>
                  <span className={existing?.translation === row.translation ? undefined : s.changed}>{row.translation}</span>
                </div>
              </div>
              <Segmented value={ruleOf(row)} options={shortRules} onChange={(value) => setOverrides({ ...overrides, [String(row.line)]: value })} />
            </div>
          );
        })}
      </div>
    );
  }

  if (step === 'preview' && plan !== null) {
    const targetId = plan.target.category_id;
    const targetIcon = targetId === undefined ? (newTarget?.icon ?? null) : (state.categories.get(targetId)?.icon ?? null);
    return (
      <div className={s.page} data-testid="import-preview">
        <div className={ui.header}>
          <button type="button" className={ui.round} aria-label="Back" onClick={stepBack}>
            <ArrowLeft size={22} />
          </button>
          <div className={ui.headerTitle}>
            <span>Import words</span>
          </div>
          <span className={ui.spacer} />
        </div>
        {error !== '' && <p className={ui.error}>{error}</p>}
        <Group>
          <Row
            icon={<FileText size={26} className={s.fileIcon} />}
            hint={
              <TargetLabel icon={targetIcon} name={plan.target.name} lang={plan.target.lang}>
                {plan.rows.length} rows →
              </TargetLabel>
            }
            end={<span className={s.change}>Change</span>}
            onClick={stepBack}
            testId="import-summary"
          >
            {plan.file_name}
          </Row>
        </Group>
        {formatNote(plan.format) !== null && (
          <p className={s.readAs} data-testid="import-format">
            {formatNote(plan.format)}
          </p>
        )}
        <div className={s.gap} />
        <Group>
          <Row
            icon={<Copy size={24} className={s.dupIcon} />}
            hint={<span className={s.change}>{rules.find((r) => r.value === rule)?.label} · {duplicates.length} {duplicates.length === 1 ? 'duplicate' : 'duplicates'} found</span>}
            chevron
            onClick={() => openStep('rules')}
            testId="import-rule"
          >
            If a word already exists
          </Row>
        </Group>
        <div className={ui.chips}>
          {(['all', 'new', 'dup', 'error'] as const).map((f) => (
            <button key={f} type="button" className={filter === f ? `${ui.filterChip} ${ui.filterChipActive}` : ui.filterChip} onClick={() => setFilter(f)}>
              {{ all: 'All', new: 'New', dup: 'Duplicates', error: 'Errors' }[f]} {counts[f]}
            </button>
          ))}
        </div>
        <div className={s.selectAll}>
          <button
            type="button"
            className={s.selectButton}
            onClick={() => setSelected(selected.size === selectable.length ? new Set() : new Set(selectable.map((r) => r.line)))}
          >
            <span className={selected.size === selectable.length ? `${ui.box} ${ui.boxOn}` : ui.box}>
              {selected.size === selectable.length && <Check size={16} weight="bold" />}
            </span>
            Select all
          </button>
          <span className={s.count}>
            {selected.size} of {selectable.length} selected
          </span>
        </div>
        <div className={s.rows}>
          {shown.map((row) => {
            const on = selected.has(row.line);
            const disabled = row.status === 'error';
            const existing = closest(row);
            return (
              <button
                key={row.line}
                type="button"
                className={on ? s.row : `${s.row} ${s.rowOff}`}
                onClick={() => toggle(row.line)}
                disabled={disabled}
                data-testid="import-row"
                data-status={row.status}
              >
                <span className={disabled ? `${ui.box} ${s.boxDashed}` : on ? `${ui.box} ${ui.boxOn}` : ui.box}>
                  {on && !disabled && <Check size={16} weight="bold" />}
                </span>
                <span className={`${shell.rowBody} ${s.rowText}`}>
                  <span>
                    <b>{row.term}</b> <span className={s.muted}>{row.transcription}</span>
                  </span>
                  <span>{row.translation === '' ? '-' : row.translation}</span>
                  {row.status === 'duplicate' && ruleOf(row) !== 'skip' && existing !== undefined && (
                    <span className={s.muted}>now: {existing.translation}</span>
                  )}
                  {row.status === 'same' && <span className={s.muted}>same as existing</span>}
                  {row.status === 'error' && <span className={s.muted}>line {row.line} · skipped</span>}
                </span>
                {status(row)}
              </button>
            );
          })}
        </div>
        <Group>
          <div className={s.toggleRow}>
            <span className={s.toggleLabel}>
              Study this category
              {alreadyStudied && <span className={s.toggleHint}>Already in study</span>}
            </span>
            <Switch checked={studyOn} onChange={setStudy} disabled={alreadyStudied} label="Study this category" testId="import-study" />
          </div>
          <div className={s.toggleRow}>
            <span className={s.toggleLabel}>Start learning these words</span>
            <Switch
              checked={studyOn && startLearning}
              onChange={setStartLearning}
              disabled={!studyOn}
              label="Start learning these words"
              testId="import-learn"
            />
          </div>
        </Group>
        <button type="button" className={s.submit} disabled={busy || !online || importing === 0} onClick={() => void apply()} data-testid="import-apply">
          Import {importing} {importing === 1 ? 'word' : 'words'}
        </button>
      </div>
    );
  }

  return (
    <div className={s.page} data-testid="import-pick">
      <div className={ui.header}>
        <button type="button" className={ui.round} aria-label="Close" onClick={close}>
          <X size={20} />
        </button>
        <div className={ui.headerTitle}>
          <span>Import words</span>
        </div>
        <span className={ui.spacer} />
      </div>
      {!online && <OfflineNote text="Import works online." />}
      {error !== '' && <p className={ui.error}>{error}</p>}
      <div className={s.source}>
        <Segmented
          value={source}
          options={sources}
          onChange={(value) => {
            setSource(value);
            setFile(null);
          }}
          testId="import-source"
          pills
        />
      </div>
      {source === 'text' && (
        <>
          <textarea
            className={s.paste}
            value={text}
            onChange={(e) => {
              setText(e.target.value);
              setFile(null);
            }}
            placeholder={'μπορώ;боро;мочь\nσπίτι\tдом\nνερό - вода'}
            aria-label="Words to import"
            autoCapitalize="off"
            autoCorrect="off"
            spellCheck={false}
            disabled={!online || busy}
            data-testid="import-text"
          />
          <button
            type="button"
            className={s.submit}
            disabled={!online || busy || text.trim() === ''}
            onClick={previewText}
            data-testid="import-text-preview"
          >
            {busy ? 'Reading…' : 'Preview'}
          </button>
          <div className={s.gap} />
        </>
      )}
      <label
        hidden={source === 'text'}
        className={s.drop}
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault();
          choose(e.dataTransfer.files[0]);
        }}
      >
        <span className={s.dropIcon}>
          <UploadSimple size={28} />
        </span>
        <span className={s.dropText}>
          <b>{busy ? 'Reading the file…' : file === null ? 'Choose a file' : file.name}</b>
          <span>
            .csv, .tsv or .txt<span className={s.dropHint}>, or drop it here</span>
          </span>
        </span>
        <input
          type="file"
          accept=".csv,.tsv,.txt,text/csv,text/tab-separated-values,text/plain"
          hidden
          disabled={!online || busy}
          onChange={(e) => {
            choose(e.target.files?.[0]);
            e.target.value = '';
          }}
          data-testid="import-file"
        />
      </label>
      <Group label="Save words to">
        <Row
          icon={<span className={mode === 'existing' ? `${s.radio} ${s.radioOn}` : s.radio} />}
          hint={category === undefined ? 'No categories yet' : <TargetLabel icon={category.icon} name={category.name} lang={category.lang} />}
          chevron
          disabled={all.length === 0}
          onClick={() => {
            setMode('existing');
            setPicker(true);
          }}
          testId="import-existing"
        >
          Existing category
        </Row>
        <Row
          icon={<span className={mode === 'new' ? `${s.radio} ${s.radioOn}` : s.radio} />}
          hint={newTarget === null ? (source === 'text' ? 'Name and language of your choice' : 'Named after the file, language of your choice') : <TargetLabel icon={newTarget.icon} name={newTarget.name} lang={newTarget.lang} />}
          onClick={() => {
            setMode('new');
            setNewSheet(true);
          }}
          testId="import-new"
        >
          New category
        </Row>
      </Group>
      <div className={s.label}>What can be imported</div>
      <div className={s.formats} data-testid="import-formats">
        {formats.map((f) => (
          <div key={f.title} className={s.formatItem}>
            <div className={s.formatTitle}>{f.title}</div>
            <div className={s.formatText}>{f.text}</div>
            <pre className={s.code}>{f.example}</pre>
          </div>
        ))}
      </div>
      <p className={s.formatsNote}>
        A file or pasted text in any of these forms; both are read the same way. Encodings: UTF-8, UTF-16, Windows-1251 and
        Windows-1252. A broken line is shown as an error and does not stop the rest.
      </p>
      <Sheet open={picker} onClose={() => setPicker(false)} plain testId="import-picker">
        <CategorySections
          list={all}
          row={(c) => (
            <CategoryRow
              key={c.id}
              category={c}
              onClick={() => {
                setCategoryId(c.id);
                setPicker(false);
                if (file !== null) {
                  void buildPlan(file, { categoryId: c.id });
                }
              }}
              testId="import-category"
            />
          )}
        />
      </Sheet>
      <CategorySheet
        open={newSheet}
        onClose={() => setNewSheet(false)}
        initialName={newTarget?.name ?? (file === null || file.name === pastedName ? '' : baseName(file.name))}
        onPick={(name, lang, icon) => {
          setNewTarget({ name, lang, icon });
          setMode('new');
          if (file !== null) {
            void buildPlan(file, { name, lang, icon });
          }
        }}
      />
    </div>
  );
}

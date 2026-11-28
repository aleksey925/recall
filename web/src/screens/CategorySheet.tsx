import { Check, MagnifyingGlass, Plus } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";

import { vocab } from "../api/vocab";
import type { Category } from "../api/types";
import { IconTile } from "../icons/IconTile";
import {
  type CategoryIcon,
  defaultIcon,
  iconGroups,
  searchIcons,
  suggestIcons,
} from "../icons/icons";
import { recall, remember } from "../learn/categories";
import { langName, languages } from "../langs";
import { useOnline, useSession } from "../offline/hooks";
import { LangChip, SheetHeader } from "../shell/Bits";
import { errorText } from "../shell/errors";
import { Group, Row } from "../shell/List";
import { Sheet } from "../shell/Sheet";
import ui from "../shell/ui.module.css";

import c from "./categorySheet.module.css";

const lastLangKey = "recall.category.lang";

interface Props {
  open: boolean;
  onClose: () => void;
  onSaved?: (id: number) => void;
  category?: Category;
  hasWords?: boolean;
  initialName?: string;
  defaultLang?: string;
  onPick?: (name: string, lang: string, icon: string) => void;
}

function IconGrid({
  list,
  selected,
  onSelect,
}: {
  list: readonly CategoryIcon[];
  selected: string;
  onSelect: (id: string) => void;
}) {
  return (
    <div className={c.grid}>
      {list.map((icon) => (
        <button
          key={icon.id}
          type="button"
          className={
            icon.id === selected ? `${c.cell} ${c.cellSelected}` : c.cell
          }
          aria-label={icon.id}
          aria-pressed={icon.id === selected}
          onClick={() => onSelect(icon.id)}
          data-testid={`icon-${icon.id}`}
        >
          <img src={icon.url} alt="" />
        </button>
      ))}
    </div>
  );
}

export function CategorySheet({
  open,
  onClose,
  onSaved,
  category,
  hasWords = false,
  initialName = "",
  defaultLang = "",
  onPick,
}: Props) {
  const session = useSession();
  const online = useOnline();
  const [name, setName] = useState("");
  const [lang, setLang] = useState("el");
  const [icon, setIcon] = useState("");
  const [query, setQuery] = useState("");
  const [langSheet, setLangSheet] = useState(false);
  const [other, setOther] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const picker = useRef<HTMLDivElement>(null);
  const otherInput = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (open) {
      const startLang =
        category?.lang ??
        (defaultLang !== "" ? defaultLang : recall(lastLangKey, "el"));
      setName(category?.name ?? initialName);
      setLang(startLang);
      setIcon(category === undefined ? defaultIcon : (category.icon ?? ""));
      setQuery("");
      setOther(!languages.some((l) => l.code === startLang));
      setError("");
    }
  }, [open, category, initialName, defaultLang]);

  const save = async () => {
    remember(lastLangKey, lang.trim());
    if (onPick !== undefined) {
      onPick(name.trim(), lang.trim(), icon);
      onClose();
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (category === undefined) {
        const res = await vocab.createCategory(session, name, lang, icon);
        onClose();
        if (res.id !== undefined) {
          onSaved?.(res.id);
        }
      } else {
        await vocab.updateCategory(session, category.id, {
          name,
          icon,
          ...(lang === category.lang ? {} : { lang }),
        });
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
  const matching = searchIcons(query);
  const suggested = query === "" ? suggestIcons(name) : [];
  const groups = iconGroups
    .map((group) => ({
      ...group,
      list: matching.filter((entry) => entry.group === group.key),
    }))
    .filter((group) => group.list.length > 0);

  return (
    <Sheet open={open} onClose={onClose} plain testId="category-sheet">
      <SheetHeader
        title={category === undefined ? "New category" : "Edit category"}
        onClose={onClose}
        action="Save"
        onAction={() => void save()}
        actionDisabled={
          busy || !online || name.trim() === "" || lang.trim() === ""
        }
        actionTestId="category-save"
      />
      <div className={c.top}>
        <button
          type="button"
          className={c.preview}
          aria-label="Choose an icon"
          onClick={() =>
            picker.current?.scrollIntoView({
              behavior: "smooth",
              block: "start",
            })
          }
          data-testid="category-icon"
        >
          <IconTile icon={icon} name={name} large />
        </button>
        <div className={`${ui.inputs} ${c.titleBox}`}>
          <input
            className={ui.input}
            value={name}
            maxLength={100}
            placeholder="Category title"
            aria-label="Category title"
            onChange={(e) => setName(e.target.value)}
            data-testid="category-name"
          />
        </div>
      </div>
      {error !== "" && <p className={ui.error}>{error}</p>}
      <Group>
        <Row
          hint={<span className={ui.value}>{langName(lang)}</span>}
          onClick={() => setLangSheet(true)}
          disabled={langLocked}
          testId="category-lang"
        >
          Language
        </Row>
      </Group>
      {langLocked && (
        <p className={ui.hint}>A category with words keeps its language.</p>
      )}
      <div ref={picker} className={c.pickerAnchor}>
        <Group label="Icon">
          <div className={c.picker}>
            <label className={c.search}>
              <MagnifyingGlass size={18} />
              <input
                value={query}
                placeholder="Search icons"
                aria-label="Search icons"
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
                enterKeyHint="search"
                onChange={(e) => setQuery(e.target.value)}
                data-testid="icon-search"
              />
            </label>
            {suggested.length > 0 && (
              <>
                <div className={c.groupLabel}>Suggested</div>
                <IconGrid list={suggested} selected={icon} onSelect={setIcon} />
              </>
            )}
            {groups.map((group) => (
              <div key={group.key}>
                <div className={c.groupLabel}>{group.label}</div>
                <IconGrid
                  list={group.list}
                  selected={icon}
                  onSelect={setIcon}
                />
              </div>
            ))}
            {groups.length === 0 && <p className={c.none}>No icons found</p>}
          </div>
        </Group>
      </div>
      <Sheet open={langSheet} onClose={() => setLangSheet(false)}>
        <Group>
          {languages.map((l) => (
            <Row
              key={l.code}
              icon={<LangChip lang={l.code} neutral={l.code !== lang} />}
              onClick={() => {
                setLang(l.code);
                setOther(false);
                setLangSheet(false);
              }}
              end={
                !other && lang === l.code ? (
                  <Check size={20} className={ui.check} />
                ) : undefined
              }
              testId={`lang-${l.code}`}
            >
              {l.name}
            </Row>
          ))}
        </Group>
        <Group>
          {other ? (
            <input
              ref={otherInput}
              className={ui.input}
              value={lang}
              placeholder="Language code, like pt-BR"
              aria-label="Language code"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              onChange={(e) => setLang(e.target.value)}
              data-testid="lang-other-input"
            />
          ) : (
            <Row
              icon={<Plus size={24} className={ui.check} />}
              onClick={() => {
                flushSync(() => setOther(true));
                otherInput.current?.focus();
              }}
              testId="lang-other"
            >
              Other language…
            </Row>
          )}
        </Group>
        <p className={ui.hint}>
          The language sets pronunciation and field labels. Translations are
          always in your native language.
        </p>
      </Sheet>
    </Sheet>
  );
}

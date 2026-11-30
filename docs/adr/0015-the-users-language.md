# 15. The user's language picks the built-in categories

Status: accepted.

## Context

Recall knew only the language of a word, set on its category. The language of
the translations was known to nobody: the built-in categories were Greek with
Russian translations and went to everyone, and the AI guessed the translation
language from the user's words, so the Greek rules in Russian letters
([ADR 13](0013-greek-transcription.md)) worked only when the model guessed
right. An earlier "native language" setting changed only the label of a field
and was dropped.

## Decision

- Each user has one language, `native_lang` in the settings, shown as "I
  speak". All translations are in it. The language of a word stays on its
  category, so one user can learn several languages through theirs.
- A built-in category is a pair:
  `data/<word language>/<translation language>/<name>.csv`, and the same in
  `LIBRARY_DIR`. A template keeps its translation language in
  `categories.translation_lang`.
- A user gets the templates whose translation language is theirs, plus the
  templates they were given before (`library_given`), so an old copy still gets
  new words after a change of language. The copies are made at start and right
  when the language is saved. A user with no language gets none.
- A new user picks the language on a screen before the app, with the browser
  language chosen. Migration 0003 gave Russian to the users who were there, as
  their categories were Greek-Russian.
- The AI gets the language as `translation_language`, and the rules of a pair
  are `rules/<word language>/<translation language>.md`, so the Greek rules are
  `rules/el/ru.md` and a Greek word with an English translation gets the usual
  transcription.
- A language is any BCP 47 code. The app keeps the ISO 639-1 codes only; the
  names come from the browser (`Intl.DisplayNames`), and any other code can be
  typed.

## Rejected options

- A translation language on each category (Greek through Russian, Spanish
  through English): two languages on every category, pairs instead of languages
  in Vocabulary and Choose categories, duplicates searched by pair. It can be
  added later on top of this one, with the user's language as the default.
- Keep guessing the language from the user's words (tried): the Greek rules
  worked only when the model guessed right, the library cannot be picked by
  pair, and the pair rules of the AI depend on a guess.
- The same built-in categories for everyone (tried): they were Greek with
  Russian translations and went to people of any language.
- Our own list of language names: hundreds of names to keep, or a short list
  that leaves people out.
- Rules files named `el-ru.md`: a code such as `pt-BR` has a hyphen of its own.
- The first-start question as a sheet that can be swiped away: the app would
  open with no language and no built-in categories.

## Consequences

- A change of language adds categories and never removes any: the old copies
  stay, as a deleted file's copies stay ([ADR 9](0009-built-in-categories.md)).
- `LIBRARY_DIR` files at the old depth (`<language>/<name>.csv`) are skipped.
- A user who speaks a language with no built-in pairs starts with an empty
  vocabulary.

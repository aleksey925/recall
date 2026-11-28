# 6. Import reads many shapes of a word list, export writes one

Status: accepted.

## Context

Import took only the ReWord format: UTF-8, `;`, fields in quotes. Lists come
from spreadsheets (tabs when copied), other apps (Anki, Quizlet), notes written
by hand ("word - translation") and old Windows tools (cp1251). Each had to be
reworked by hand before import, and one broken quote failed the whole file.

## Decision

- `csvio.Read` decodes the text, finds the separator, a header and an Anki
  export by themselves, and cleans every field. The rules are in
  [vocabulary](../ui/vocabulary.md#import-20-21-23).
- Each line is parsed on its own, so a broken line becomes an error row and the
  rest is imported. Whether rows have two columns (word, translation) or three
  and more (word, transcription, translation, examples) is decided once for the
  whole file, by most of its rows.
- The preview shows how the text was read, so a wrong guess is seen before
  import.
- `csvio.Write` stays strict: export always writes the base format.

## Options turned down

- Only the strict format: every other list must be reworked by hand.
- A choice of separator and columns in the interface: more steps for the case
  that a guess and the preview already cover.
- Guessing the order of the languages from the letters: a wrong guess silently
  swaps columns; a header row covers the other order.

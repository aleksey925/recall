# Search

Search runs only on the device, over the local copy (`web/src/search/`). There
is no search on the server. The search screen is in
[vocabulary](../ui/vocabulary.md#search-16-17).

## Index

- `SearchIndex` keeps, for every word of the user's categories, three fields:
  term, translation and transcription. Each field keeps its lowercase text and
  its words (split by spaces, commas and semicolons), and its `Norm` and the
  words of it (split by spaces).
- The index is updated after every change of the copy; only words whose
  `updated_at`, `rev` or categories changed are normalized again.

## Norm

`Norm` (`internal/search/norm.go`, `web/src/search/norm.ts`, both checked with
`testdata/norm.json`) builds `term_norm` and is used for duplicates, the import
and search:

- lowercase, spaces collapsed, punctuation removed without a space ("e-mail" ->
  "email");
- combining marks are removed (tonos, dialytika, Latin diacritics), "ё" -> "е",
  "ς" -> "σ". "й" is kept: without it "мой" and "мои" would become duplicates;
- a leading article is dropped: "the", "a", "an", "ο", "η", "το", "οι", "τα".

## Ranks

A query is split into words; every query word must match inside one field, and
the field's rank is the worst rank of the query words.

| Rank | Match                                                |
| ---- | ---------------------------------------------------- |
| 1    | exact, case ignored, accents kept                    |
| 2    | exact after `Norm`                                   |
| 3    | a word of the field starts with the query word       |
| 4    | the field contains the query word                    |
| 5    | Damerau-Levenshtein 1 (from 4 letters) or 2 (from 8) |

The record takes its best field. Order: rank, then term before translation
before transcription, then shorter terms, then alphabetical. At most 50
results. On 5,000 synthetic words a query takes less than 30 ms in the unit
test.

# Search

Search runs only on the device, over the local copy (`web/src/search/`). There
is no search on the server.

## Index

- `SearchIndex` keeps, for every word of a readable category, three fields:
  term, translation and transcription. Each field keeps its lowercase text, its
  `Norm` and the words of both (split by spaces, commas and semicolons).
- The index is updated after every change of the copy; only words whose
  `updated_at`, `rev`, category or owner changed are normalized again.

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

| Rank | Match                                                | Chip            |
| ---- | ---------------------------------------------------- | --------------- |
| 1    | exact, case ignored, accents kept                    | -               |
| 2    | exact after `Norm`                                   | accents ignored |
| 3    | a word of the field starts with the query word       | starts with     |
| 4    | the field contains the query word                    | contains        |
| 5    | Damerau-Levenshtein 1 (from 4 letters) or 2 (from 8) | N letters off   |

The record takes its best field. Order: rank, then term before translation
before transcription, then own categories, then shorter terms, then
alphabetical. At most 50 results.

## Screen

- The query waits 150 ms after the last key and is kept in the address (`?q=`).
- "Best match" shows ranks 1-2, "Close matches" ranks 3-5.
- Nothing found: "Add ... as a word" opens the word form with the term filled
  in; it needs a connection.
- On 5,000 synthetic words a query takes less than 30 ms in the unit test.

# Vocabulary

Screens 02, 08-11, 14-17, 20, 21, 23, 28, 30-32 from [screens](screens.md).

## Vocabulary (08, 30)

- The language filter is a pill at the right of the row under the search; its
  choice is remembered in `localStorage` (`recall.vocabulary.lang`). The list
  of languages starts with "All languages", which brings back every language. A
  remembered language that no category has any more counts as All languages.
- Add category is one row in its own card under the language filter. Below it
  two sections: "My categories" (made by hand or imported) first, then
  "Built-in" (the copies of the library; the server marks them with `library`
  in the category). A section title is 20px, weight 600, in `text`; a section
  with no categories is not shown. Inside a section the categories stand in one
  card per language, with the language name and "N categories" above it, also
  when there is one language.
- A person sees only own categories; categories are not shared between people
  ([ADR 10](../adr/0010-sharing-categories.md)). The categories of the library
  (README, Built-in categories) are own ones: each person has a copy of them,
  the same as any category made by hand
  ([ADR 9](../adr/0009-built-in-categories.md)).
- Categories inside a card are in alphabetical order (the same as on screen
  02).
- A row, 57px high: the category icon, the 22px mark in the 24px column of row
  icons, so the name starts where "Add category" does, or the first 1-2
  characters of the first word of the name in a 24px `iconTile` when there is
  no icon, as large to the eye as an emoji; "N words"; the progress on the
  right for every category, `textFaint` at 0%, `accentText` at 100%. The
  progress is the share of words taken into learning (Learning, Review,
  Mastered, Known), not only of the learned ones.
- Choose categories (02) shows the same sections, language cards and rows
  (`web/src/screens/CategoryList.tsx`) and the same language pill at the right,
  its choice kept apart (`recall.choose.lang`). In place of "N categories" a
  card has Select all, or Deselect all when all its categories are chosen; it
  covers only that card. A checkbox stands after the progress.
- A long press on a category opens its actions (31); a tap opens it.
- The list ends 96px lower, so "+ Word" covers no row.
- Without a network Import, Add category and "+ Word" are inactive, and there
  is a "Needs connection" banner above the list.

## Category sheet (11)

- The same sheet creates and edits a category, and picks a new one for import.
  On top the icon in a 52px tile and the name; a tap on the tile scrolls to the
  icons.
- Language is a row with the language under it, 16px in the accent color, as a
  value in Settings; it opens the language sheet. A new category takes the
  language of the Vocabulary filter when one is chosen, otherwise the last
  saved one (`recall.category.lang`). A category with words keeps its language,
  and only then a line under the row says so.
- Icons: a search by keyword, "Suggested" by the words of the name while it is
  typed (a word of 4 letters or more also matches the start of a keyword), and
  the icons in groups, 6 in a row. A new category starts with `notebook`.
- The icons are Twemoji (CC-BY 4.0, `web/src/icons/LICENSE`; the credit is in
  Menu > About), the files in `web/src/icons/svg/`. They replaced Fluent Emoji
  Flat, as simpler and flatter. A yellow notebook, a bandage, a student and a
  running shoe stand in place of icons that did not read on the dark tile. The
  list with groups and keywords is `internal/icons/icons.json`, read by Go and
  the frontend. The server checks that an icon is known, and gives a category
  of the library the icon whose keyword matches the earliest word of its name
  (Animals - elephant), or none.

## Language sheet

- One sheet picks every language: of a category (11), "I speak" in Settings
  (13), and Other language… of the first start (33).
- On top a search over the English name, the language's own name and the code;
  an equal code comes first, then names that start with the text, then names
  that have it.
- With no search text: Suggested (the chosen language, the browser languages,
  the user's language and the languages of the categories, up to 5), then All
  languages without those.
- A row: the language chip, the English name, under it the language's own name
  when it differs, and a check on the chosen one.
- The list is the ISO 639-1 codes in `web/src/langs.ts`; the names come from
  the browser (`Intl.DisplayNames`), so the app keeps no list of names. A code
  the browser has no name for is left out, and two codes with one name show
  once. The own name shows only for a language the browser has data for.
- Other code: a field for any BCP 47 code (`pt-BR`, `sr-Latn`). A code the
  browser accepts shows a row with its name, and a tap picks it.

## Category (09)

- The top of the screen: the category icon, the same 22px mark as on the main
  screen, the name, and on the right ••• that opens the category actions (31).
  The language is the first part of the line above the words, by its name:
  "Greek · Words · 20".
- The screen holds only the words; every action on the category is in 31.
- "+ Word" at the bottom, as on Vocabulary, opens the word form with this
  category already chosen. Without a network "+ Word" is inactive, and the
  screen shows "Changing the category works online. Learning works offline."
  under the top.
- Word order switches in a cycle: Newest first → Alphabetical → By status and
  is remembered (`recall.category.order`). By status: New, Paused, Learning,
  Review, Mastered, Known.
- The status of a word is its strip and the line above it: New and Paused in
  `textFaint`, Learning in `learning`, "Review in 3 days" in `review`, Mastered
  and Known in `mastered`. Learning is a word that is in learning and not yet
  learned (see [the study screen](screens.md#study-03-07-25-26)); Reset word
  progress makes it New again. Paused is a new word that Learn new does not
  show (Don't learn this word).
- A tap on a word opens its form (28). A long press opens the word actions
  (32). ▶ only plays the sound. Search (16) does the same.
- A category holds words and the progress on them; what to learn is chosen only
  in Choose categories (02). So the screen of a category (09) has no switch to
  learn it.

## Category actions (31)

- Opened by ••• on the category screen, and by a long press on a category on
  Vocabulary (08). On top: the icon, the name, and "Greek · 20 words".
- In groups: Edit category, Make a copy, Import words, Export to CSV; Reset
  progress, Clear category; Delete category.
- Make a copy makes a category named "Animals (2)" when the name is taken, and
  opens it. The copy holds the same words, not copies of them: an edit and the
  progress show in both, and the copy is not chosen in Choose categories.
- All of them need a network. A tap on an item closes the sheet first.
- Reset progress and Clear category ask for confirmation with the number of
  words, then a toast with Undo. Reset also resets the words of the category
  that are in other categories too; Clear and Delete category take the words
  out of this category, and delete only those that are in no other one. Delete
  category happens at once, with a toast with Undo.

## Word (10, 14, 15, 28)

- A word can be in several categories of one language. It is one word in all of
  them: an edit shows everywhere, and it has one progress.
- The category row shows the icon of the first chosen category (the 22px mark,
  so the row is as high as the other rows of the form) and the names of all
  categories of the word. It opens a sheet with the sections and rows of Choose
  categories (02), the checkbox on each chosen one; a tap adds or takes away a
  category, the last one stays. On a new word a category of another language
  takes the place of the chosen ones; on an existing word the list has only its
  language.
- Default category of a new word: from the address (`?category=`), otherwise
  the last used one (`recall.lastCategory`), otherwise the first one in the
  order of Vocabulary, so the first of My categories when there are any. With
  no categories at all the line "Create a category first" opens sheet 11.
- Duplicates are searched 300 ms after typing, by `Norm(term)` among the words
  of the same language, under the title "This word already exists" in the text
  color; each word is a separate chip 36px high: the icon of its first category
  (the 22px mark), the translation and the names of its categories. A tap on a
  chip opens sheet 15: Edit existing word, and Add to "Animals" (the first
  chosen category), which puts that word into the category instead of making a
  new one. Add is not offered when the word is already there.
- A word is taken out of one category at a time, never out of all of them at
  once. Unchecking a category in the list takes the word out of it; the last
  category cannot be unchecked. A word that leaves its last category (Remove,
  Clear, Delete category) is deleted, so Delete word is in the form only for a
  word in one category, and it sends that category to the server.
- An image is uploaded right after it is chosen, already compressed (WebP,
  otherwise JPEG; up to 1024 px and 512 KB). The picture box is half the width
  of the form and 116px high.
- A new word has the "Start learning this word" switch: on, the word is created
  as Learning; off, it is New. It is off at first and keeps its last place
  (`recall.startLearning`). The edit screen has no learning switch: the word
  actions (32) start or pause a word.
- The question mark next to the switch opens a help sheet: the name of the
  switch as a 24px bold title and the text in a card of `fill` with an 8px
  radius (`HelpSheet` in `web/src/shell/Sheet.tsx`, for any help of this kind).
- The translation field reads "Translation (Russian)" with the user's language,
  and the translation fields have its `lang`, so the phone offers its keyboard.
- The word field has no clear button.
- An example has only the minus that deletes it; a deleted example shows a
  toast with Undo.

## AI fill-in in the word form (10, 28)

The buttons show only when the server has an AI service (`assist` in
`/api/me`), on a new word and on an edit. The browser asks the server, and the
server asks the model ([ADR 14](../adr/0014-ai-fill-in.md)). Each is a 30px
circle in `langChip` with a `langChipText` icon, in a 44px tap area. Without a
network they are inactive.

- The main button, `CursorText`, sits at the right of the word field and is
  always there; it is inactive while both the word and the translation are
  empty. It puts the word in its dictionary form and fills in only the empty
  fields: the transcription, the translation, and the examples when the word
  has none with text; empty example rows give way to the new ones. When the
  transcription, the translation and an example are all filled, the circle
  turns `chip` with a `textFaint` icon; it still works and then only fixes the
  word.
- With an empty word and a typed translation, the main button finds the word
  for the translation, in the meaning the categories suggest, and fills in the
  transcription and the examples; the translation stays as typed.
- There is no button to write one field again: clear the field and press the
  main button.
- A `Quotes` button, a 47px square of `card`, stands at the right of New
  example and adds one whole example, which takes the place of an empty row or
  goes last. New example still adds an empty row. Both are inactive at 10
  examples, and the Quotes button also with an empty word field.
- After the main button the line "Word changed · Update card" shows under the
  word once the word differs from the one the AI wrote. Update card writes the
  whole card again for the new word, the examples too. An edit opened without a
  fill shows no such line, so a card filled by hand is never rewritten by
  surprise.
- One action at a time: while it runs a ring in the four `assistGlow` colors
  turns around its circle, and a band of these colors sweeps over the text or
  the placeholder of the fields it fills. Add an example sweeps the empty row
  the example will take, or a row shown below the last one. The other AI
  buttons and Save are inactive. When the answer comes, each field it changed
  comes in from a light blur. With reduced motion the ring stands still, the
  fields show their text in `textFaint`, and nothing comes in from a blur. The
  fields stay editable; a field typed into meanwhile counts as filled when the
  answer comes.
- Each action shows a toast with Undo, which brings back the whole card as it
  was before it: "έπινα → πίνω" or "Fields filled", "дом → το σπίτι" for a word
  found by its translation, "Card updated", "Example added". An answer that
  changes nothing shows "Nothing to change". An error shows a toast "Couldn't
  fill in: …" and changes nothing.
- The server sends the card, the category names and up to 10 of the user's
  words to the AI service; the rules it gives the model are in
  `internal/assist/prompt.md` and, for a Greek word with a Russian translation,
  `internal/assist/rules/el/ru.md`; files in `AI_PROMPT_DIR` replace them
  ([ADR 13](../adr/0013-greek-transcription.md)).

## Word actions (32)

- Opened by a long press on a word. On top: the word and "translation · in
  Animals, Pets" with all its categories.
- Items, in groups: Edit, Copy to category…, Show in category (away from the
  screen of that category); Start learning (New or Paused word), Don't learn
  this word (New or Learning word), Mark as already known (word without
  progress), Reset word progress (word with cards); Remove from Animals or
  Delete word. Edit, Copy, Remove and Delete need a network.
- Copy to category… lists the categories of the word's language that do not
  hold it yet, with the sections and rows of Vocabulary; a tap copies at once,
  the word goes there as the same word
  ([ADR 8](../adr/0008-words-and-categories.md)).
- For a word in several categories the last item is Remove from that category,
  and only on the screen of a category: the word stays in its other categories.
  From Search such a word has neither item. A word in one category has Delete
  word. Both show a toast with Undo.
- Start learning, Don't learn this word, Mark as already known and Reset word
  progress are queue actions and work without a network; Known and Reset show a
  toast with Undo, Start learning and Don't learn this word only change the
  status, to Learning or Paused.

## Search (16, 17)

- Search runs over the words on the device, so it works without a network. How
  a word is found and ranked is in [search](../design/search.md).
- The query waits 150 ms after the last key and is kept in the address (`?q=`).
- "Best match" shows ranks 1-2, "Close matches · ranked by similarity" ranks
  3-5.
- Nothing found (17): "Add … as a word" opens the word form with the term
  filled in; it needs a connection.

## Import (20, 21, 23)

- Save words to: Existing category and New category, each with the chosen
  category under it as its icon (the 22px mark), name and language in the hint
  color, such as "Animals · Greek": the words go into that language. The
  preview shows "N rows →" with the same line. The existing category at the
  start is the one from the address (`?category=`), otherwise the one of the
  last import (`recall.import.category` in `localStorage`), otherwise the first
  one in the order of Vocabulary. Existing category opens a sheet with the
  sections and rows of Choose categories (02), without checkboxes; a tap picks
  a category and closes the sheet.
- A word already among the words of the language (by `Norm(term)`) is a
  duplicate; the rule for duplicates is Skip by default. Use existing puts the
  existing word into this category as it is; Update and Merge change its fields
  and also put it into this category; Add makes a separate word. The existing
  word shown is the one with the same translation, otherwise the first. Rows
  the same as an existing word are chosen too and follow the rule.
- The source is a file or text, picked by File / Text at the top (tabs that
  look like Learn new / Review on the study screen). Text is pasted into a
  field and Preview sends it the same way as a file named "Pasted text"; a new
  category for it gets no name from the file.
- The file is a .csv, .tsv or .txt. Under the form a card "What can be
  imported" lists Recall CSV, Table, List and Anki, each with where such text
  comes from and an example, then a line that a file and pasted text are read
  the same way, and the encodings.
- The base format is the one export writes: UTF-8, `;`, every field in quotes,
  no header; 1 word, 2 transcription, 3 translation, then pairs of an example
  and its translation. When most rows have two filled columns, the two are the
  word and its translation; a row with more is an "extra columns" error, but in
  a comma list the extra parts join the translation, as an unquoted comma.
- Word lists come from spreadsheets (tabs when copied), other apps (Anki,
  Quizlet), notes written by hand ("word - translation") and old Windows tools
  (cp1251). Import first took only the base format: each such list had to be
  reworked by hand before import, and one broken quote failed the whole file.
- Reading takes more than that (`internal/csvio`):
  - UTF-8 with or without a BOM, UTF-16, Windows-1251 and Windows-1252 (picked
    by whether the letters above ASCII stand inside Latin words);
  - LF, CRLF and CR line ends, no line end at the end;
  - the separator found in the first 50 lines: `;`, tab, `|`, a dash, an en or
    em dash, or `=` with spaces around, `,`, a colon with a space after. The
    one that splits the most lines wins; on a tie, the one standing first in
    more lines, so a tab beats `;` inside a translation; a separator inside a
    field in straight quotes does not split it, so `"1960 - ο ΟΗΕ";"..."` is
    read by `;`; `sep=X` from Excel in the first line wins over all;
  - a line break inside quotes, up to 20 lines;
  - fields with or without quotes, curly quotes around every field of a line,
    Excel's `="..."`;
  - a header row with at least the word and the translation among known names
    (word, translation, слово, перевод, ...), which also sets the order of the
    columns; unknown names in it are skipped, and columns after it are pairs of
    examples;
  - a Markdown table: the outer `|` and the `|---|` line are dropped;
  - an Anki export, known by its `#separator:`, `#html:`, `#... column:` lines:
    its own columns are dropped, the first two fields are the word and the
    translation, HTML is stripped;
  - a transcription in `[...]` or `/.../` after the word, when the list has no
    transcription column;
  - spaces trimmed and joined, no-break spaces, invisible characters and split
    accents (NFC).
- A broken line is an error row of its own ("broken quotes", "no translation");
  the other rows are still imported. A text with no line of two fields is
  refused.
- The preview says how the text was read when it is not the base format, for
  example "Read as: separated by tabs · header row skipped", so a wrong guess
  is seen before import. There is no choice of separator and columns: more
  steps for the case that a guess and the preview already cover. The order of
  the languages is not guessed from the letters: a wrong guess silently swaps
  columns, and a header row covers the other order.
- Under the preview are two switches. Study this category adds the category to
  Choose categories (02); it is on and inactive, with "Already in study" under
  its name, when the category is chosen there already. Start learning these
  words makes the words Learning, like Start learning in the word actions: the
  new words and the duplicates put into the category, but not a word that is
  already Learning or has reviews. It is inactive while Study this category is
  off. Study this category is on at first and Start learning these words off;
  each keeps its last place after an import where it could be changed
  (`recall.import.study`, `recall.import.learn`). Undo of the import puts the
  cards back as they were. Neither switch looks at the daily goal.

# Vocabulary

Screens 02, 08-11, 14, 15, 20, 21, 23, 27, 28, 30-32 from
[screens](screens.md).

## Vocabulary (08, 30)

- The filters All / Mine / Shared and the language are remembered in
  `localStorage` (`recall.vocabulary.filter`, `recall.vocabulary.lang`). The
  language is a pill at the right of the same row; when the row is too narrow
  its name is cut, the chips never are. The list of languages starts with "All
  languages", which brings back every language. A remembered language that no
  category has any more counts as All languages.
- Add category is one row in its own card under the filters. Below it the
  categories stand in one card per language, with the language name and "N
  categories" above it, also when there is one language.
- A person sees only own categories and the shared categories of other people.
  The categories of the library (README, Built-in categories) are own ones:
  each person has a copy of them, the same as any category made by hand.
- Category order inside a language: own, then someone else's shared,
  alphabetically (the same as on screen 02).
- A row: the category icon in a 36px tile (`iconTile`), or the first 1-3
  characters of the first word of the name when there is no icon; "N words",
  and " · Mine" or " · Shared" for own and shared categories; the progress on
  the right for every category, `textFaint` at 0%, `accentText` at 100%.
- Choose categories (02) shows the same language cards and rows
  (`web/src/screens/CategoryList.tsx`) and the same language pill, its choice
  kept apart (`recall.choose.lang`). In place of "N categories" a language has
  Select all, or Deselect all when all its categories are chosen; a checkbox
  stands after the progress.
- A long press on a category opens its actions (31); a tap opens it.
- The list ends 96px lower, so "+ Word" covers no row.
- Without a network Import, Add category and "+ Word" are inactive, and there
  is a "Needs connection" banner above the list.

## Category sheet (11)

- The same sheet creates and edits a category, and picks a new one for import.
  On top the icon in a 52px tile and the name; a tap on the tile scrolls to the
  icons.
- Language is a row with the language under it, 16px in the accent color, as a
  value in Settings; it opens the list of languages with "Other language…". A
  new category takes the language of the Vocabulary filter when one is chosen,
  otherwise the last saved one (`recall.category.lang`). A category with words
  keeps its language, and only then a line under the row says so.
- Icons: a search by keyword, "Suggested" by the words of the name while it is
  typed (a word of 4 letters or more also matches the start of a keyword), and
  the icons in groups, 6 in a row. A new category starts with `notebook`.
- The icons are Twemoji (CC-BY 4.0, `web/src/icons/LICENSE`; the credit is in
  Menu > About), the files in `web/src/icons/svg/`. The list with groups and
  keywords is `internal/icons/icons.json`, read by Go and the frontend. The
  server checks that an icon is known, and gives a category of the library the
  icon whose keyword matches the earliest word of its name (Animals -
  elephant), or none.

## Category (09, 27)

- The top of the screen, own or not: the category icon, the same 22px mark as
  on the main screen, the name, and on the right ••• that opens the category
  actions (31). The language is the first part of the line above the words, by
  its name: "Greek · Words · 20", and for a category that is not own also " ·
  45% learned" once it is started.
- The screen holds only the words; every action on the category is in 31. A
  category that is not own has a line under the top: "Shared by bob ·
  read-only".
- An own category has "+ Word" at the bottom, as on Vocabulary: the word form
  with this category already chosen. A category that is not own has none.
  Without a network "+ Word" is inactive, and an own category shows "Changing
  the category works online. Learning works offline." under the top.
- Word order switches in a cycle: Newest first → Alphabetical → By status and
  is remembered (`recall.category.order`). By status: New, Paused, Learning,
  Review, Mastered, Known.
- The status of a word is its strip and the line above it: New and Paused in
  `textFaint`, Learning in `learning`, "Review in 3 days" in `review`, Mastered
  and Known in `mastered`. Learning is a word started by hand (Start learning
  in 32, or taken off pause on its form) and not yet learned in Learn new;
  Reset word progress makes it New again.
- A tap on a word opens its form (28), read-only for a word of a category that
  is not own. A long press opens the word actions (32). ▶ only plays the sound.
  Search (16) does the same.
- A category holds words and the progress on them; what to learn is chosen only
  in Choose categories (02). So the screen of a category, own or someone else's
  (09, 27), has no switch to learn it.

## Category actions (31)

- Opened by ••• on the category screen, and by a long press on a category on
  Vocabulary (08). On top: the icon, the name, and "Greek · 20 words · Mine"
  (Shared, Shared by bob). A shared own category adds the number of learners
  (`learners` from the snapshot): "Shared · 2 people learning".
- An own category, in groups: Edit category, Make a copy, the "Share with
  everyone" switch, Import words, Export to CSV; Reset progress, Clear
  category; Delete category.
- A category that is not own: Make a copy, Export to CSV; Reset my progress.
- Make a copy makes an own category named "Animals (2)" when the name is taken,
  and opens it. A copy of an own category holds the same words, not copies of
  them: an edit and the progress show in both, and the copy is not chosen in
  Choose categories. A copy of a category that is not own gets own copies of
  its words and takes the progress and the place in Choose categories with it.
- All of them need a network. A tap on an item closes the sheet first, except
  the switch.
- Reset progress and Clear category ask for confirmation with the number of
  words, then a toast with Undo. Reset also resets the words of the category
  that are in other categories too; Clear and Delete category take the words
  out of this category, and delete only those that are in no other one. Delete
  of an own unshared category happens at once, with a toast with Undo; of a
  shared one - with a dialog about the number of learners.

## Word (10, 14, 15, 28)

- A word can be in several own categories of one language. It is one word in
  all of them: an edit shows everywhere, and it has one progress.
- The category row shows all categories of the word and opens a list of own
  categories with a check mark on each chosen one; a tap adds or takes away a
  category, the last one stays. On a new word a category of another language
  takes the place of the chosen ones; on an existing word the list has only its
  language.
- Default category of a new word: from the address (`?category=`), otherwise
  the last used one (`recall.lastCategory`), otherwise the first own one. If
  there are no own ones, the line "Create a category first" opens sheet 11.
- Duplicates are searched 300 ms after typing, by `Norm(term)` among own words
  of the same language; each word is a separate chip with its categories. A tap
  on a chip opens sheet 15: Edit existing word, and Add to "Animals" (the first
  chosen category), which puts that word into the category instead of making a
  new one. Add is not offered when the word is already there.
- A word is taken out of one category at a time, never out of all of them at
  once. Unchecking a category in the list takes the word out of it; the last
  category cannot be unchecked. A word that leaves its last category (Remove,
  Clear, Delete category) is deleted, so Delete word is in the form only for a
  word in one category, and it sends that category to the server.
- An image is uploaded right after it is chosen, already compressed (WebP,
  otherwise JPEG; up to 1024 px and 512 KB).
- On the edit screen the "Learning paused" switch puts a `pause` or `start`
  action into the queue after saving. It is inactive for a word that already
  has progress: `start` and `pause` only work on words without it.
- A word of a category that is not own opens in the same form, titled "Word":
  the fields cannot be changed, and there is no Save, no Delete, no New example
  and no learning switch. Its progress actions are in 32.
- The question mark next to the learning switch opens a help sheet, as in the
  reference app: the name of the switch as a 24px bold title and the text in a
  card of `fill` with an 8px radius (`HelpSheet` in `web/src/shell/Sheet.tsx`,
  for any help of this kind).

## Word actions (32)

- Opened by a long press on a word. On top: the word and "translation · in
  Animals, Pets" with all its categories.
- Items, in groups: Edit (own word), Copy to category…, Show in category (away
  from the screen of that category); Start learning (New or Paused word), Mark
  as already known (word without progress), Reset word progress (word with
  cards); Remove from Animals or Delete word (own word). Edit, Copy, Remove and
  Delete need a network.
- Copy to category… lists own categories of the word's language that do not
  hold it yet. An own word goes there as the same word; a word of someone
  else's category becomes an own copy and takes the progress with it.
- For a word in several categories the last item is Remove from that category,
  and only on the screen of a category: the word stays in its other categories.
  From Search such a word has neither item. A word in one category has Delete
  word. Both show a toast with Undo.
- Start learning, Mark as already known and Reset word progress are queue
  actions and work without a network; Known and Reset show a toast with Undo,
  Start learning only changes the status to Learning.

## Import (20, 21, 23)

- A word already among own words of the language (by `Norm(term)`) is a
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
- Reading takes more than that (`internal/csvio`):
  - UTF-8 with or without a BOM, UTF-16, Windows-1251 and Windows-1252 (picked
    by whether the letters above ASCII stand inside Latin words);
  - LF, CRLF and CR line ends, no line end at the end;
  - the separator found in the first 50 lines: `;`, tab, `|`, a dash, an en or
    em dash, or `=` with spaces around, `,`, a colon with a space after. The
    one that splits the most lines wins; on a tie, the one standing first in
    more lines, so a tab beats `;` inside a translation; `sep=X` from Excel in
    the first line wins over all;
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
  example "Read as: separated by tabs · header row skipped".

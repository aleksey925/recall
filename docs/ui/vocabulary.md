# Vocabulary

Screens 02, 08-11, 14, 15, 18, 19, 28, 30 from [screens](screens.md).

## Vocabulary (08, 30)

- The filters All / Mine / Shared / Built-in and the language are remembered in
  `localStorage` (`recall.vocabulary.filter`, `recall.vocabulary.lang`).
- Category order: by language, inside it - own, built-in, someone else's
  shared, alphabetically (the same as on screen 02).
- The language label is colored for the first language group of the list, and
  neutral for the others.
- Without a network Import, Add category and "+ Word" are inactive, and there
  is a "Needs connection" banner above the list.

## Category (09)

- The "Share with everyone" switch with a caption about the number of learners
  (`learners` from the snapshot).
- Reset progress and Clear category ask for confirmation with the number of
  words, then a toast with Undo. Delete of an own unshared category happens at
  once, with a toast with Undo; of a shared one - with a dialog about the
  number of learners.
- Word order switches in a cycle: Newest first → Alphabetical → By status and
  is remembered (`recall.category.order`). By status: New, Paused, Review,
  Mastered, Known.
- A tap on a word opens the word sheet, ▶ only plays the sound.

## Word (10, 14, 15, 28)

- Default category: from the address (`?category=`), otherwise the last used
  one (`recall.lastCategory`), otherwise the first own one. If there are no own
  ones, the line "Create a category first" opens sheet 11.
- Duplicates are searched 300 ms after typing, by `Norm(term)` among own
  categories of the same language; each one is a separate chip. A tap on a chip
  opens sheet 15.
- An image is uploaded right after it is chosen, already compressed (WebP,
  otherwise JPEG; up to 1024 px and 512 KB).
- On the edit screen the "Learning paused" switch puts a `pause` or `start`
  action into the queue after saving. It is inactive for a word that already
  has progress: `start` and `pause` only work on words without it.

## Word sheet (18, 19)

- Items, in this order: Edit (own word), Copy to category…, Start learning and
  Mark as already known (word without progress), Reset word progress (word with
  cards), Show in category, Delete (own word). Edit, Copy and Delete need a
  network.
- Start learning, Mark as already known and Reset word progress are queue
  actions and work without a network; Known and Reset show a toast with Undo.

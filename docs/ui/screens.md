# Screens

The screens of the app and their routes. The other docs in `docs/ui/` refer to
screens by these numbers.

| No. | Screen                                    | Route                             |
| --- | ----------------------------------------- | --------------------------------- |
| 01  | Main                                      | `/`                               |
| 02  | Choose categories                         | `/choose`                         |
| 03  | New word - front                          | `/study/learn`                    |
| 04  | New word - revealed                       | `/study/learn`                    |
| 05  | Review - reverse direction                | `/study/review`                   |
| 06  | Review - revealed                         | `/study/review`                   |
| 07  | Card actions                              | sheet over 03-06                  |
| 08  | Vocabulary                                | `/vocabulary`                     |
| 09  | Category                                  | `/vocabulary/:id`                 |
| 10  | New word (form)                           | `/words/new`                      |
| 11  | New category                              | sheet                             |
| 12  | Menu                                      | `/menu`                           |
| 13  | Settings                                  | `/settings`                       |
| 14  | New word - already exists                 | `/words/new`                      |
| 15  | Duplicate - actions                       | sheet over 14                     |
| 16  | Search                                    | `/search`                         |
| 17  | Search - empty                            | `/search`                         |
| 18  | Word sheet - new                          | sheet                             |
| 19  | Word sheet - mastered                     | sheet                             |
| 20  | Import - pick a file                      | `/import`                         |
| 21  | Import - preview                          | `/import`                         |
| 22  | Category export to CSV                    | sheet over 09, 27                 |
| 23  | Import - duplicates and merge             | `/import`                         |
| 24  | Login                                     | `/login` (rendered by the server) |
| 25  | Daily goal reached                        | `/study/*`                        |
| 26  | Nothing to review                         | `/study/review`                   |
| 27  | Built-in / someone else's shared category | `/vocabulary/:id`                 |
| 28  | Edit word                                 | `/words/:id/edit`                 |
| 29  | Main - offline                            | `/`                               |
| 30  | Vocabulary - offline                      | `/vocabulary`                     |

## Look

- Choose categories (02), the word form (10, 14, 28) and import (20, 21, 23)
  are sheets over the screen they were opened from, with their own address
  ([touch](touch.md#screens-that-are-sheets)).

- The content of a screen starts at `safe-area-inset-top + 4px` (`.content` and
  `.full` in `web/src/shell/shell.module.css`), and a screen adds no top margin
  of its own. The back button bar of a pushed screen is 44px high from there,
  as the navigation bar of iOS, with 22px under it; the large title of a tab
  stands 12px lower.
- A solid strip of the background color is fixed over the status bar and 4px
  below it, over the sheets too: iOS paints the status bar in the color of what
  stands at the top edge of the safe area, and the card of the word sheet
  turned it gray. The content starts below the strip. In an app from the home
  screen the safe area on top is 0, and WebKit skips a fixed box 10px high or
  less when it picks that color, so the strip box is 8px taller with that part
  unpainted (`background-clip: content-box`) and lets taps through. Checked on
  an iPhone.
- The tab bar is 49px high plus the bottom safe area, as in iOS.
- Sizes follow the screenshots of the reference app, measured at 3 px per
  point: a screen with tabs keeps 20px at the sides, a row is at least 47px
  high with 17px text and its icon in the accent color, a value under a row
  (Newest first, a setting) is 17px in the accent color, other text under a row
  is 15px, a section label is 15px.
- A list of words (a category, search) is one group: a row per word with a 4px
  strip of the status color 8px from the left, the status in 15px, the word in
  17px bold and the translation in 17px.
- Icons are Phosphor, mostly the `light` weight.

## Study (03-07, 25, 26)

- Learn new and Review at the top are tabs of one screen: a tap replaces the
  address, moves nothing, and back leaves the study screen. Each mode keeps its
  session (the Show again queue, the Undo history) while the study screen is
  open.
- Daily goal reached, No new words left and Nothing to review (25, 26) stand in
  place of the card, under the tabs, the counter and Undo, so the last answer
  can still be undone.
- No new words left looks again when the local data change, so the words of
  categories chosen in Choose categories come at once.
- The card actions (07) are an action sheet: Edit (own word), Copy to
  category…, Show this word later (new word), Mark as already known, Reset word
  progress (review card), Delete (own word), and Cancel apart.
- Show this word later is the queue action `later`, so it works offline: the
  forward card becomes `queued` with minus the time as its priority. Such words
  come after all other new words, the earliest first, from any category, as
  words started by hand do. In the session the word also comes after the Show
  again words and leaves their queue; Undo shows the word again, but does not
  put it back in that queue.

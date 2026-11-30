# Screens

The screens of the app and their routes. The other docs in `docs/ui/` refer to
screens by these numbers.

| No. | Screen                        | Route                             |
| --- | ----------------------------- | --------------------------------- |
| 01  | Main                          | `/`                               |
| 02  | Choose categories             | `/choose`                         |
| 03  | New word - front              | `/study/learn`                    |
| 04  | New word - revealed           | `/study/learn`                    |
| 05  | Review - reverse direction    | `/study/review`                   |
| 06  | Review - revealed             | `/study/review`                   |
| -   | Mixed mode - cards of 03-06   | `/study/mixed`                    |
| 07  | Card actions                  | sheet over 03-06                  |
| 08  | Vocabulary                    | `/vocabulary`                     |
| 09  | Category                      | `/vocabulary/:id`                 |
| 10  | New word (form)               | `/words/new`                      |
| 11  | New category                  | sheet                             |
| 12  | Menu                          | `/menu`                           |
| 13  | Settings                      | `/settings`                       |
| 14  | New word - already exists     | `/words/new`                      |
| 15  | Duplicate - actions           | sheet over 14                     |
| 16  | Search                        | `/search`                         |
| 17  | Search - empty                | `/search`                         |
| 20  | Import - pick a file          | `/import`                         |
| 21  | Import - preview              | `/import`                         |
| 22  | Category export to CSV        | item in 31, no screen of its own  |
| 23  | Import - duplicates and merge | `/import`                         |
| 24  | Login                         | `/login` (rendered by the server) |
| 25  | Daily goal reached            | `/study/*`                        |
| 26  | Nothing to review             | `/study/review`                   |
| 28  | Edit word                     | `/words/:id/edit`                 |
| 29  | Main - offline                | `/`                               |
| 30  | Vocabulary - offline          | `/vocabulary`                     |
| 31  | Category actions              | sheet over 08, 09                 |
| 32  | Word actions                  | sheet over 09, 16                 |
| 33  | Your language                 | any, before the app               |

## Look

- Choose categories (02), the word form (10, 14, 28) and import (20, 21, 23)
  are sheets over the screen they were opened from, with their own address
  ([touch](touch.md#screens-that-are-sheets)).
- The sign-in screen (24) is black in both themes, as the app icon. Its colors
  are the `login*` tokens, the same in the light and the dark theme. The four
  lines of "Recall" on top are text in Inter 800 from the app font files, not a
  picture; only the last line is read by a screen reader. A field filled in by
  the browser or a password manager keeps `loginField` and `loginText`, not the
  browser's own autofill color.
- Offline, the main screen shows "Offline", with "· N answers will sync later"
  when answers wait. Online it shows nothing about the answers being sent: a
  "Syncing…" line after each answer moved the whole screen down for a second.
- The main screen has a logo instead of a large title: the bars mark 20px and
  "Recall" in Inter 800 22px, 9px apart, in the middle of the tab header. The
  colors are the tokens `logo` and `logoBar1` to `logoBar3`. The logo is not a
  button. The label "Spaced repetition" is 12px above the card.
- The row "N categories chosen" keeps its text on one line and fills the rest
  with the icons of the chosen categories, in the order of Choose categories,
  as many as fit (up to 12). When they do not all fit, the end of the strip
  fades out. A category without an icon shows its first letters in a small
  tile.

- The content of a screen starts at `safe-area-inset-top + 4px` (`.content` and
  `.full` in `web/src/shell/shell.module.css`), and a screen adds no top margin
  of its own. The back button bar of a pushed screen is 44px high from there,
  as the navigation bar of iOS, with 22px under it. A tab screen starts with
  the same header (`Header` in `web/src/shell/List.tsx`): 58px high, the logo
  or the large title and its action centered in it, and 16px from it to the
  first block. So the title and the content do not jump when the tab changes.
- A solid strip of the background color is fixed over the status bar and 4px
  below it, over the sheets too: iOS paints the status bar in the color of what
  stands at the top edge of the safe area, and a sheet that reaches the top
  turned it gray. The content starts below the strip. In an app from the home
  screen the safe area on top is 0, and WebKit skips a fixed box 10px high or
  less when it picks that color ([quirks](../quirks.md#ios-and-safari)), so the
  strip box is 8px taller with that part unpainted
  (`background-clip: content-box`) and lets taps through.
- The tab bar is 55px high plus the bottom safe area (at least 6px, so the
  labels are not cut where there is no safe area; `--tab-bar` in
  `web/src/global.css`, also used by the toast, the floating button and the
  bottom padding of a screen), the background `tabBar`, the tabs 90px wide
  spread evenly, Phosphor `fill` icons with the drawing 22px high 14px from the
  top (Cards 31, Book 27, Gear 27), the label 14px 5px under the icon box,
  `tabIdle` for a tab not chosen.
- Sizes: a screen with tabs keeps 20px at the sides, a row is at least 47px
  high with 16px text and its icon in the accent color, a value under a row
  (Newest first, a setting) is 16px in the accent color, other text under a row
  is 14px, a section label is 14px. A row with one line is 47px, with two lines
  of 16px 68px, with 3px between the lines. A sheet that is a screen keeps 20px
  at the sides, and the blocks of a form stand 16px apart.
- The rows of the main screen stand looser: one line 51px, two lines 72px, the
  text 18px from the icon, the separators 20px from both sides of the card
  (variables `--row-*` in `web/src/screens/main.module.css`).
- Text is weight 500 (`body` in `web/src/global.css`). Text in lists and rows
  is 16px and 14px; titles, buttons, fields and the study card keep their own
  sizes. The line height is that of iOS, the size plus 5px (`*` in
  `web/src/global.css`; 21px for 16px, 19px for 14px). The large title has
  41px. Mantine gives 1.55, and with it every row and block of text stood
  taller and looser.
- A list of words (a category, search) is one group, `Group` with `flush` and
  `WordRow` in `web/src/shell/List.tsx`, so both screens draw it the same: a
  row per word with a 4px strip of the status color 8px from the left, the
  status in 14px, the word in 16px bold and the translation in 16px, with 3px
  between the lines, 81px high in a category; in search the first line holds
  the icon of the word's first category and the names of all its categories
  instead of the status, 84px.
- The dark theme colors: background `#0A0A0A`, card `#19191A`, separator
  `#323232`, secondary text `#8E9296`.
- A confirm dialog (`confirm` and `confirmTyping` in
  `web/src/shell/confirm.tsx`) is a card 320px wide in the middle of the screen
  with a 32px radius, the title in 17px semibold and the text in 16px under it,
  then the action and Cancel one under the other as pills 48px high, the action
  in `danger` when it loses something (delete, reset, clear, discard, sign out
  with unsynced answers). `confirmTyping` adds a field under the text, and the
  action stays inactive until the word (RESET) is typed. There is no close
  button: Cancel, a tap outside the card or Escape closes it as Cancel. Focus
  starts on Cancel, or on the field in `confirmTyping`, never on the action.
- Icons are Phosphor, mostly the `light` weight, `fill` in the tab bar. The
  category icons are Twemoji ([vocabulary](vocabulary.md#category-sheet-11)).

## Your language (13, 33)

- A user with no language set sees screen 33 instead of the app, on any
  address, while online: "What language do you speak?", a line on what it is
  for, rows of the browser languages (the first one chosen) and English, "Other
  language…" that opens the language sheet
  ([vocabulary](vocabulary.md#language-sheet)), and Continue. It cannot be
  closed; offline the app opens as usual and asks when the network is back.
- Continue saves the language; the server gives the built-in categories of the
  pairs whose translation language it is, and the app opens.
- Settings (13) has the row "I speak" in the group Languages on top; it opens
  the same language sheet. A new language adds the built-in categories of its
  pairs; the categories of the old one stay.
- Users who existed before the setting got Russian
  ([ADR 15](../adr/0015-the-users-language.md)).

## Settings (13)

- Settings of the device change at once, also without a network, and reach the
  server later: Show new words first in, Daily goal, Show transcription, Speech
  rate and the speaker on the study screen
  ([ADR 3](../adr/0003-offline-mode.md)). I speak, Review mode and Interval to
  become "Mastered" change how the server works, so they need a network
  (turning Review mode to both directions adds at once the reverse cards of the
  words already in review,
  [ADR 12](../adr/0012-turning-on-both-directions.md)): without one they are
  inactive, and the screen shows "I speak, Review mode and Interval to become
  “Mastered” need a network." The theme stays on the device only.

## Study (03-07, 25, 26)

- Learn new and Review at the top are tabs of one screen: a tap replaces the
  address, moves nothing, and back leaves the study screen. Each mode keeps its
  session (the Show again queue, the Undo history) while the study screen is
  open.
- Mixed mode (`/study/mixed`, from Main) shows reviews and new words in one
  session: a new word after every 3 reviews, or when no review is left, and new
  words stop at the daily goal. The lit tab follows the kind of the card on
  screen. A tap on either tab leaves Mixed mode for that tab.
- A reverse card has two more tools next to Show the answer: Type the answer (a
  field and Check, compared after normalization, as in search) and Choose the
  answer (the word and 3 others of its category, or of its language when the
  category has fewer, in random order). The back then opens in green or red,
  and the card is answered by itself: Got it 600 ms after a right answer,
  Missed it 1400 ms after a wrong one. A tap on Got it or Missed it in that
  time answers at once.
- Export to CSV (22) in the category actions (31) opens the system share sheet
  on a touch device and downloads the file elsewhere.
- Show again (Learn new) and Missed it (Review) put the word into the session's
  pile: it comes back after 4 other cards, or at once when no other card is
  left, until it gets Got it. Missed it on a review card sends one `missed`
  answer, which sets its next review; its repeats in the pile send nothing. No
  new words left and Nothing to review wait until the pile is empty. Daily goal
  reached does not: the words of the pile stay Learning and come first next
  time. "N words reviewed" counts the cards whose last answer since 4:00 was
  Got it, from the local data, so it stays after leaving the screen and works
  without a network. Got it on a word of the pile sends nothing, so such a word
  is not counted until its next review. The review bar is these cards out of
  them plus the due cards and the missed words of the pile, which stay in the
  rest of the bar until they are got.
- Learning is the set of words being learned. A new word gets in by Show again
  (the queue action `start`, sent only when the word is not Learning yet), by
  Start learning in the word actions, by the switch on a new word, or by Start
  learning these words on import. It stays Learning between sessions until Got
  it, which makes it learned. Got it on a New word learns it at once.
- Learn new shows the Learning words first, then New words while the words
  learned today and the Learning words are fewer than the daily goal (with the
  added words) plus 5. The 5 extra words keep other cards between the repeats
  of a Show again word. New words come by the categories in the order they were
  added to Choose categories, and inside a category in the order the words were
  added.
- Review shows the cards of the most overdue day first, and inside a day in a
  random order that stays for the session. Two cards of one word do not follow
  each other while another card is left. A reverse card is in Review only while
  Review mode is both directions.
- The top line of a card shows its status. A new word is New in `textFaint`, or
  Learning in `learning`. A review card shows "2nd review" in `review`, with no
  languages.
- The word and its translation on a card are both 34px, in both directions.
- Left of Undo, a speaker button turns the automatic pronunciation on and off
  for all study sessions: `SpeakerHigh` in `accent` when on, `SpeakerSlash` in
  `textFaint` when off. When on, a word is spoken once per card, when its side
  in the word's language first shows: at once on a card that starts with it,
  after the reveal on a card that starts with your language. Turning it on
  speaks the word on screen, if its side shows. Settings have no such switch.
  The button is a setting of the device, so it works without a network too.
  Speech wakes up on the first `click` on the page, which iOS counts as a
  gesture ([quirks](../quirks.md#ios-and-safari)).
- The right side keeps one line: the centers of Undo and the card actions
  button are 24px from the right edge of the card, and the right edge of Listen
  is on the right edge of the card actions button.
- Daily goal reached, No new words left and Nothing to review (25, 26) are each
  a card right under the tabs, with no counter and no bar; Undo stands in its
  top right corner, where the card actions button is, only while there is
  something to undo. On top a Twemoji icon, at the bottom a pill button and a
  text button under it.
- Daily goal reached: 🎯, "Nice job!", "Today you've learned N new words"; Add
  more new words and Review words. Add more new words opens a sheet with a
  stepper (5 at the start, at least 1), Cancel and Continue. Continue lets that
  many more new words in, in Learn new and in Mixed mode, until the day ends at
  4:00; the device keeps the raised goal (`recall.study.added`), so it stays
  after the app is closed. The bar over the card then has a step for each of
  them too: 10 learned plus 4 added is 14 steps, 10 of them filled.
- The bar of new words has one step per word of the goal and the added words. A
  step is a dash while a word gets at least 9px of the bar, a 4px dot while it
  gets at least 6px, and below that the steps turn into one line filled by
  learned / total. A limit of 20 steps made the filled steps fewer than the
  words learned.
- No new words left: 📚; Choose categories and Review words.
- Nothing to review: ⏰ (the `clock` category icon), "Words for review will
  show up in 26 minutes" (or "No words to review yet"), and how reviews work;
  Learn new words and Come back later, which leaves the study screen. When a
  review comes due on this screen, its card shows by itself.
- No new words left looks again when the local data change, so the words of
  categories chosen in Choose categories come at once.
- The Review tab shows the number of words due in a blue badge after its name,
  inside the tab: a badge over the top edge of the tab went under the strip
  over the status bar. A word due both ways counts once; so does "Words to
  review" on Main. The review bar still counts cards.
- The card actions (07) are a menu sheet with the word and "translation · in
  Animals" (all its categories) on top, in groups: Edit, Copy to category…;
  Show this word later and Don't learn this word (new word), Mark as already
  known, Reset word progress (review card); Delete word (word in one category).
- Show this word later is the queue action `later`, so it works offline: the
  forward card becomes `queued` with minus the time as its priority. Such words
  come after all other new words, the earliest first. Learning words come
  before all others. Like all new words and reviews, both come only from the
  categories chosen in Choose categories. In the session the word also comes
  after the Show again words and leaves their queue; Undo shows the word again,
  but does not put it back in that queue.
- Don't learn this word is the queue action `pause`: the word becomes Paused,
  and Learn new does not show it until Start learning in the word actions or
  Start learning these words on import.

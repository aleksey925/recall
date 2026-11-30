# Touch

Gestures, sheets, screen moves, the tabs and history, toasts, the pressed state
and the keyboard. The code is in `web/src/shell/`.

## Sheets

- Every sheet (`Sheet`, the menu sheets, the screens below) is one
  `SheetFrame`. It rises from the bottom in 300 ms and goes down in 250 ms when
  it closes; only after that it leaves the page. While it goes down it takes no
  taps and is `inert`: a test or a quick finger could type into a form that was
  closing.
- A sheet is the color of a card. A sheet that holds groups of cards (the
  category sheet 11, and every list of categories: the word form, Copy to
  category, the import) is `plain`, the color of the screen, so the groups
  stand out as on a screen.
- A finger drags a sheet down by any part of it. Let go past a quarter of its
  height or with a flick (over 0.5 px/ms in the last 100 ms), it closes;
  otherwise it settles back. A drag that starts in a list scrolled away from
  its top scrolls the list, a move up or more across than down drags nothing, a
  second finger puts the sheet back.
- A sheet let go to close goes down at the speed of the finger. Until it closes
  it stays where the finger left it, and settles back only if it is still open
  after 300 ms (the word form asks first): a page sheet closes by going back in
  history, which the browser can do a few frames later. Where the browser can
  vibrate (Android), a short tick marks the moment a pull passes the close
  line.
- Escape closes only the sheet on top, and nothing while a confirm dialog is
  open. The focus goes into the sheet and back to what opened it.
- Android's back closes the sheet or the confirm dialog on top, as Escape does,
  through a `CloseWatcher` where the browser has one (Chrome), which then takes
  Escape too. A sheet whose close asks first, such as the word form, keeps
  listening after the question.
- A swipe up on a sheet with nothing to scroll does not scroll the screen under
  it.
- Each sheet is a layer of its own in `body`, so the one opened last is on top,
  whatever it is.
- Every menu of actions is a menu sheet (`MenuSheet`: the card actions 07, the
  duplicate actions 15, the category actions 31, the word actions 32), a sheet
  with a handle. On top: an icon when there is one, the name in 17px semibold,
  a gray 14px line under it, and a round 44px ✕. Then the actions in groups of
  `fill`, rows 50px high in 17px, light 22px icons in the text color, the line
  between rows starting under the icon, no captions, Delete in red as a group
  of its own.

## Screens that are sheets

- Choose categories (02), the word form (10, 14, 28) and import (20, 21, 23)
  are sheets over the screen they were opened from
  ([ADR 5](../adr/0005-form-screens.md)). They keep their own address. The
  screen under them stays mounted with its state and scroll: Study keeps its
  deck while a word is edited. Opened by its address, such a sheet lies over
  `/` (Choose) or `/vocabulary` (the rest).
- Closing it (✕, a pull down, Escape, the browser back) slides it down, and the
  screen under it is already there.
- A pull down or Escape calls the screen's own close: the word form asks
  "Discard changes?" when something was changed, import leaves all its steps.

## Screen moves

- On a touch screen a screen opened slides in from the right and fades in, and
  one gone back to slides in from the left, 300 ms. Tabs, a replaced address
  and a sheet opening or closing move nothing. A back the browser takes moves
  nothing outside an app from the home screen: Safari draws its own swipe
  ([quirks](../quirks.md#ios-and-safari)).
- A pushed screen starts at the top; a screen gone back to gets its scroll
  back.
- The kind of a move comes from the router (`router.state.historyAction`), not
  from `useNavigationType`, which always says POP inside a `<Routes>` given a
  location, as the screens are ([quirks](../quirks.md#react-router)): every
  move in an app from the home screen went back.

## Swipe back

- Only in an app opened from an iPhone's home screen: Safari in a tab and
  Android have their own back gesture ([quirks](../quirks.md#ios-and-safari)),
  and both would go back.
- A finger from the left 24 px drags the screen. The direction is decided in
  the first 6 px: up or down is the page scroll. Let go past 35% of the width
  or with a flick, it goes back; otherwise it slides back into place.
- The swipe does what the screen's back button does (`useSwipeAction`). A
  screen with no back button, such as a tab screen, has no swipe. It never
  starts over a sheet or a dialog.
- The screen leaves as a copy of itself. A phone's own back moves both screens
  at once: the one on top slides off while the one under it slides in from the
  left. The router puts the screen gone back to into the same `main`, so the
  screen that was dragged is gone the moment the address changes.
- A swipe let go makes a copy of `main`, lays it on a layer as large as the
  screen with the page's ground, above the page and under the tab bar, and
  slides the layer off. The copy takes no touch and carries no test id.
- One frame later the app goes back. The screen gone back to starts where it
  would stand under the copy and moves on the copy's clock and curve, so both
  end together.
- The real `main` is hidden until the next screen enters, three seconds at
  most.
- Not View Transitions: the pictures are drawn above every fixed bar, so the
  tab bar would slide off with the page, and not every browser has them. Not
  sliding the dragged screen off first and going back after: the screen is
  empty while the next one is drawn, and then it snaps in. Not keeping the
  previous screen mounted under every screen: twice the work on every screen
  for one gesture.

## Tabs and history

- A tab tap goes back to the first entry of the history and puts the tab in its
  place, so a tab screen is always first: a browser's or Android's back from it
  has nowhere to go inside the app. A tap on the current tab scrolls it to the
  top.
- Inside a nested `<Routes>` `useNavigate` does not wait for the history to
  move, so two quick `navigate(-1)` lost one in WebKit
  ([quirks](../quirks.md#react-router)). Steps through the history that must
  follow each other use `go` from `shell/nav.ts`, which waits.

## Study card

- The card has no swipe: an answer is a tap on Got it or Missed it / Show
  again, or the end of an exercise on a reverse card
  ([screens](screens.md#study-03-07-25-26)).
- A button fills green (Got it) or red (Missed it / Show again) as soon as it
  is touched. The fill goes out 120 ms after the finger lifts: iOS drops
  `:active` before the tap arrives ([quirks](../quirks.md#ios-and-safari)), and
  the answer keeps the fill on from the tap, so the button does not blink. From
  an answer until the next card has grown in, a touched button does not fill,
  as the tap is ignored then. 80 ms after the tap the card flies toward the
  side of the button (Got it left, Missed it right), speeding up and turning
  12° around its bottom center, in 160 ms. When it is gone, the next card grows
  from 0.83 around its center and fades in, in 370 ms. The answer is recorded
  and the counter changes when the next card appears; leaving the screen during
  the flight still records it.
- Undo takes the current card away at once, and the previous one comes in as a
  next card does.
- The flying card is a copy of the card (`web/src/screens/cardMotion.ts`), as a
  swiped screen is ([swipe back](#swipe-back)), so the next card can take its
  place while it flies. Answers and Undo are ignored while a card moves.
- The review bar grows to its new length in 300 ms. With reduced motion every
  move of the card is a 150 ms cross-fade.

## Toasts

- A toast lives 2.5 seconds, 6 with Undo, and goes away at a tap on it or a
  flick down. It stands over the tab bar where there is one, and over the
  bottom of the screen elsewhere.

## Pressed state

- A pressed row fills with `pressed` across the whole row, and a tab or a
  button dims. The press shows 60 ms after the finger lands, so a finger that
  only starts a scroll leaves no flash. iOS draws `:active` only with a
  `touchstart` listener ([quirks](../quirks.md#ios-and-safari)), so `main.tsx`
  adds an empty one.
- A long press on a link or a button shows no Safari menu and selects no text;
  the text of words and examples can still be selected. A word row selects no
  text either. Neither a double tap nor a pinch zooms
  (`touch-action: pan-x pan-y`), as in a native app. The page does not bounce
  at its ends (`overscroll-behavior-y: none` on `html` and `body`); the scroll
  inside a sheet still does.
- A long press on a category or word row opens its actions (`useLongPress` in
  `web/src/shell/`): 500 ms, a finger that moves 10 px first starts no press,
  and the tap that ends a press opens nothing. Where the browser can vibrate, a
  short tick marks it. A right click with a mouse does the same.
- A small round button keeps a 44 px tap area around it, as the card actions
  button does.

## Keyboard

- The word and its transcription take no capital letter and no autocorrect, the
  translation no capital letter. A field in the language of the category
  carries it in `lang`; an example keeps the capital letter of a sentence.
  Search fields show a Search key, and a language code takes no capital letter.
- A tap that opens a field to type in leaves the focus in it, with the keyboard
  open. iOS opens the keyboard only for a focus made inside the tap, and drops
  it when the field leaves the page; a hidden field focused from the tap does
  not help ([quirks](../quirks.md#ios-and-safari)). So Vocabulary and Search
  share one search field (`VocabularyLayout`): a tap on it opens the keyboard,
  then the screen under it turns into the search with no screen move, and the
  field keeps the focus. Typing into it opens the search too; the close button
  goes back with no screen move either, empties the field and takes the focus
  away.
- A sheet stands on the on-screen keyboard instead of under it.
  `shell/keyboard.ts` follows `visualViewport` and sets `--keyboard`, the
  height the keyboard covers, and `--keyboard-top`, how far the browser
  scrolled to show the field; both are zero while the page is zoomed in.

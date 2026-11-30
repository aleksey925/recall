# 5. Form screens are sheets over the screen they were opened from

Status: accepted.

## Context

Choose categories, the word form and import are iOS sheets: a card 14px below
the top with a grabber, over the screen it was opened from. This looks clean
and in harmony with the rest of the app. A full screen in its own layout
replaces the screen under it: it cannot be pulled down, and Study loses its
deck when a word is edited from a card.

## Decision

- The router has one route, `*`. It renders the screens with a `<Routes>` of
  their own, given the last address that is not a sheet, and the sheet's
  `<Routes>` over them in a `PageSheet`.
- A sheet keeps its address and its history entries, so the browser back closes
  it, and the screen under it stays mounted with its state and scroll.
- Opened by its address, a sheet lies over a default screen: `/` for Choose,
  `/vocabulary` for the rest.

## Rejected options

- Full screens in their own layout (tried): they replaced the screen under
  them, so they could not be pulled down, and Study lost its deck when a word
  was edited from a card. Sliding them up would not help: the screen under is
  gone, so a pull down shows nothing under the sheet.
- A sheet as a state of the screen that opens it, with no address: the browser
  back would leave the screen instead of closing the sheet, and a sheet opened
  from two places would be built twice.
- The `background` location in the history state, the router's own pattern:
  every link to a sheet must carry it, and a missed one opens a full screen.

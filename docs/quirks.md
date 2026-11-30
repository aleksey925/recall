# Quirks

Facts about the systems Recall runs on that no spec says and that were found by
hitting them. A rule cites a fact in a few words; the fact itself is written
here.

## iOS and Safari

- iOS paints the status bar in the color of what stands at the top edge of the
  safe area, and a sheet that reaches the top turned it gray. In an app from
  the home screen the safe area on top is 0, and WebKit skips a fixed box 10px
  high or less when it picks that color. Checked on an iPhone.
  [Screens](ui/screens.md#look)
- Safari in a tab and Android have their own back gesture, and Safari draws its
  own swipe for a back the browser takes. [Touch](ui/touch.md#swipe-back)
- iOS drops `:active` before the tap arrives. [Touch](ui/touch.md#study-card)
- iOS draws `:active` only when the document has a `touchstart` listener.
  [Touch](ui/touch.md#pressed-state)
- iOS starts speech only inside a gesture, and counts a `click` as one.
  [Screens](ui/screens.md#study-03-07-25-26)
- iOS opens the keyboard only for a focus made inside the tap, and drops it
  when the focused field leaves the page; a hidden field focused from the tap
  did not open it in the app from the home screen either.
  [Touch](ui/touch.md#keyboard)

## React Router

- Inside a `<Routes>` given a location, as the screens are, `useNavigationType`
  always says POP. [Touch](ui/touch.md#screen-moves)
- Inside a nested `<Routes>` `useNavigate` returns once the URL is set, not
  when the history has moved, so two quick `navigate(-1)` lost one in WebKit.
  [Touch](ui/touch.md#tabs-and-history)

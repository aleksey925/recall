# 4. A swiped screen leaves as a copy of itself

Status: accepted.

## Context

In an app from an iPhone's home screen a swipe from the left edge goes back.
The router puts the screen gone back to into the same `main`, so the screen
that was dragged is gone the moment the address changes. A phone's own back
moves both screens at once: the one on top slides off while the one under it
slides in from the left.

## Decision

- A swipe let go makes a copy of `main`, lays it on a layer as large as the
  screen with the page's ground, above the page and under the tab bar, and
  slides the layer off. The copy takes no touch and carries no test id.
- One frame later the app goes back. The screen gone back to starts where it
  would stand under the copy and moves on the copy's clock and curve, so both
  end together.
- The real `main` is hidden until the next screen enters, three seconds at
  most.

## Options turned down

- View Transitions: the pictures are drawn above every fixed bar, so the tab
  bar would slide off with the page, and not every browser has them.
- Slide the dragged screen off first and go back after: the screen is empty
  while the next one is drawn, and then it snaps in.
- Keep the previous screen mounted under every screen: twice the work on every
  screen for one gesture.

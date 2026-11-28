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

- The content of a screen starts at `safe-area-inset-top + 16px` (`.content` in
  `web/src/shell/shell.module.css`), and a screen adds no top margin of its
  own: the safe area already makes room for the status bar.
- The three tabs share a large title at the same height, so it does not jump
  when the tab changes: "recall" on Main, "Vocabulary" with the Import button
  on the same row, "Menu".
- Icons are Phosphor, mostly the `light` weight.

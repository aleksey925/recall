# Recall - starter pack for the implementation

Unpack the contents of this folder into the root of an empty `recall`
repository, make the first commit and open the repository in Claude Code. The
first message to the agent is in `PROMPT.md`.

```
CLAUDE.md                   rules for the agent (read automatically)
PROMPT.md                   the opening prompt and prompts for the next stages
docs/spec.md                technical specification
docs/plan.md                implementation plan: stages 0-10, check-lists, criteria, tests, risks
docs/decisions.md           the agent writes its technical decisions here
docs/design/screens/        39 screen mockups (HTML), index.html - all on one page
docs/design/screens/png/    the same screens as images, @2x
testdata/csv/sample_el.csv  sample ReWord file; put your real exports next to it
```

Before the start, put a couple of real CSV files from ReWord into
`testdata/csv/` - the import is checked on them at stage 7.

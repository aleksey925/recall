# Opening prompt for Claude Code

## First message (stage 0)

```
This is the new Recall project. Read CLAUDE.md, docs/spec.md and docs/plan.md in full,
look at docs/design/screens/README.md and a few PNG files from docs/design/screens/png/
to understand how the app looks. Clone https://github.com/aleksey925/scrawl into a temporary
folder outside the repository and study its layout, Makefile, linters and style - we make
Recall the same way.

Then do stage 0 from docs/plan.md. Do not go on to stage 1.

At the end, write briefly:
1) what was done and how it was checked;
2) the result of the FSRS spike: did go-fsrs and ts-fsrs match on the shared fixture,
   or do we use our own implementation in both languages;
3) what you wrote to docs/decisions.md;
4) questions for me, if any.
```

## Next stages

```
Do stage N from docs/plan.md. The rules are in CLAUDE.md.
At the end - the same short report, and stop.
```

## If the agent went off track

```
Check against docs/spec.md and the check-list of stage N in docs/plan.md.
Remove everything that is not there, and bring the stage to "Done when".
```

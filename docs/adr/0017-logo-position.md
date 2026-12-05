# ADR 0017: Where the logo sits

Status: proposed, 2026-12-05

## Decision

- Per form: automatic (default), above the greeting, or beside it.
- Automatic puts it beside the text where the widget is at least 420 px wide and the logo is compact
  (width at most 1.6 times its height), otherwise above. The length of the text does not matter, so
  the layout does not jump when someone changes a word or the language.
- Height: 64 px above, 56 px beside, 44 px in narrow widgets. This replaces the 64 px of ADR 0004.

To be accepted after it was seen on a real page.

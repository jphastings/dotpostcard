---
# dotpostcard-xgei
title: Make the flipping web postcard accessible
status: completed
type: bug
created_at: 2026-12-02T01:04:10Z
updated_at: 2026-12-02T01:04:10Z
---

For a card that turns over, `postcards.css` hid the `<img>`, the only place its alt text lived, so screen readers got nothing. The back's description and transcription never reached the page at all. The flip checkbox was `display:none`, so the keyboard couldn't reach it, and there was no focus indicator.

Found by the web tile spike, which embeds this markup and CSS in a sandboxed, script-free tile, so the fix stays HTML and CSS only.

## Todo
- [x] The checkbox is hidden from sight but focusable, labelled "Turn the postcard over", with a focus ring on the card
- [x] Each side's description and transcription are read out as that side's image (the front's `<img>` alt, and a `role="img"` span for the back); only the side that's showing is exposed
- [x] One-sided cards are a plain `<div>` with no checkbox
- [x] Cards without descriptions get fallback alt text
- [x] Pages with the old markup look and flip as before; the docs say how to upgrade them

## Elsewhere
- shutup.jp has its own copy of the CSS and template, with the same problems (its checkbox is `visibility: hidden`, its img `display: none`)
- dotpostcards.org's `Postcard.svelte` already has a focusable checkbox and a focus ring, but describes only the front

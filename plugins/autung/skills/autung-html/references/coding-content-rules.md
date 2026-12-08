# Coding Content Rules

When code appears:

- Always wrap it using the `code-block` component (`assets/components/code-block.html`): a dark background (`#02383b`) with yellow text (`#ffdf40`) on the same element, with the monospace font. Never place a bare `<pre>` tag with only `margin`/`font-size` styling — text color without a matching dark background is unreadable.
- Never set `color:white` (or any light text color) unless the same element or an ancestor also sets a dark `background`. If code is pasted from another editor, strip any inherited light-on-light styling before inserting it into the lesson.
- Explain every line in Spanish.
- Highlight editable portions.
- Focus on intent before syntax.

Students should understand:
- What the code does.
- Why it matters.
- Which part they can change.

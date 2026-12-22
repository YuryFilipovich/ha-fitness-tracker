/** A start for people's own CSS. Every name in it is described in docs/custom-css.md. */
export const example = `/* Colours for both the dark and the light look. */
:root {
  --accent: #7c5cff;
  --on-accent: #ffffff;
  --steps: #7c5cff;
  --radius: 10px;
}

/* Colours for the dark look only. */
@media (prefers-color-scheme: dark) {
  :root {
    --bg: #10101a;
    --surface: #1a1a28;
    --surface-2: #26263a;
  }
}

/* One part of the app. */
[data-part='streaks'] {
  border: 1px solid var(--line);
}
`

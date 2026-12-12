# llmw website

Source of the llmw website, served by GitHub Pages from the `docs/` folder of this `gh-pages` branch.
This branch has no shared history with `main`; the llmw code lives there.

Built with React and Vite. Every menu item is a real page (`index.html`, `features.html`, `start.html`, `translate.html`, `server.html`), each with its own entry in `src/entries/`.

```sh
npm install
npm run dev      # local preview with reload
npm run build    # writes the site to docs/ — commit docs/ with your change
```

- `src/pages/` — one component per page
- `src/Layout.jsx` — header, server notice and footer shared by every page
- `src/i18n.jsx` — languages (`LANGS`); write text as `<T en="..." ko="..." />`. A new language is a new entry in `LANGS` plus a prop on each `<T>`; missing ones fall back to English
- `src/samples.jsx`, terminal blocks in pages — real output from the `example/` wiki in `main`
- `public/shots/` — viewer screenshots of the `example/` and `example-ko/` wikis
- `src/style.css` — all styles

Only describe features that exist in `main`'s README. Never put personal project names or private repository names on the site.

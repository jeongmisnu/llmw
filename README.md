# llmw website

The llmw website. GitHub Pages serves the root of this `gh-pages` branch, which holds the built site; the source is in `site/`.
This branch has no shared history with `main`; the llmw code lives there.

Built with React and Vite. Every menu item is a real page (`index.html`, `features.html`, `start.html`, `translate.html`, `server.html`), each with its own entry in `src/entries/`.

```sh
cd site
npm install
npm run dev      # local preview with reload
npm run build    # builds and copies the site to the branch root — commit it with your change
```

- `site/src/pages/` — one component per page
- `site/src/Layout.jsx` — header, server notice and footer shared by every page
- `site/src/i18n.jsx` — languages (`LANGS`); write text as `<T en="..." ko="..." />`. A new language is a new entry in `LANGS` plus a prop on each `<T>`; missing ones fall back to English
- `site/src/samples.jsx`, terminal blocks in pages — real output from the `example/` wiki in `main`
- `site/public/shots/` — viewer screenshots of the `example/` and `example-ko/` wikis
- `site/src/style.css` — all styles

Only describe features that exist in `main`'s README. Never put personal project names or private repository names on the site.

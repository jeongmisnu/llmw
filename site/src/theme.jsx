import { useState } from 'react';
import { useLang } from './i18n.jsx';

/** Light or dark screen. The choice is kept in localStorage; until the user picks, the system setting is used.
 *  Each page's <head> sets data-theme before the first paint so the page doesn't flash. */
const KEY = 'llmw-theme';

function current() {
  const t = document.documentElement.dataset.theme;
  if (t === 'light' || t === 'dark') return t;
  return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function Sun() {
  return (
    <svg viewBox="0 0 20 20" width="17" height="17" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round">
      <circle cx="10" cy="10" r="3.6" />
      <path d="M10 1.8v2M10 16.2v2M1.8 10h2M16.2 10h2M4.2 4.2l1.4 1.4M14.4 14.4l1.4 1.4M4.2 15.8l1.4-1.4M14.4 5.6l1.4-1.4" />
    </svg>
  );
}

function Moon() {
  return (
    <svg viewBox="0 0 20 20" width="17" height="17" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round">
      <path d="M16.6 12.4A7 7 0 0 1 7.6 3.4a7 7 0 1 0 9 9z" />
    </svg>
  );
}

const LABELS = {
  en: { group: 'Screen', light: 'Light', dark: 'Dark' },
  ko: { group: '화면', light: '라이트', dark: '다크' },
};

export function ThemeSwitch() {
  const { lang } = useLang();
  const l = LABELS[lang] ?? LABELS.en;
  const [theme, setTheme] = useState(current);
  const pick = (t) => {
    setTheme(t);
    document.documentElement.dataset.theme = t;
    try { localStorage.setItem(KEY, t); } catch { /* storage may be blocked */ }
  };
  return (
    <div className="lang theme" role="group" aria-label={l.group}>
      {['light', 'dark'].map((t) => (
        <button key={t} type="button" aria-pressed={theme === t} title={l[t]} aria-label={l[t]} onClick={() => pick(t)}>
          {t === 'light' ? <Sun /> : <Moon />}
        </button>
      ))}
    </div>
  );
}

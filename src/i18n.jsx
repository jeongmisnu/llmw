import { createContext, useContext, useEffect, useState } from 'react';

/** Languages of the site. To add one, add it here and give <T> a prop with its code. */
export const LANGS = [
  { code: 'en', label: 'EN' },
  { code: 'ko', label: '한국어' },
];
const CODES = LANGS.map((l) => l.code);

const LangContext = createContext({ lang: 'en', setLang: () => {} });
const KEY = 'llmw-lang';

function initialLang() {
  const q = new URLSearchParams(location.search).get('lang');
  let saved = null;
  try { saved = localStorage.getItem(KEY); } catch { /* storage may be blocked */ }
  const nav = (navigator.language || '').toLowerCase().slice(0, 2);
  return [q, saved, nav].find((l) => CODES.includes(l)) || 'en';
}

export function LangProvider({ title, children }) {
  const [lang, setLangState] = useState(initialLang);
  const setLang = (l) => {
    setLangState(l);
    try { localStorage.setItem(KEY, l); } catch { /* ignore */ }
  };
  useEffect(() => {
    document.documentElement.lang = lang;
    document.title = title[lang] ?? title.en;
  }, [lang, title]);
  return <LangContext.Provider value={{ lang, setLang }}>{children}</LangContext.Provider>;
}

export const useLang = () => useContext(LangContext);

/** Shows a piece of content in the current language: <T en="..." ko="..." />. Missing languages fall back to English. */
export function T(props) {
  const { lang } = useLang();
  return <>{props[lang] ?? props.en}</>;
}

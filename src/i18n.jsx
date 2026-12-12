import { createContext, useContext, useEffect, useState } from 'react';

const LangContext = createContext({ lang: 'en', setLang: () => {} });
const KEY = 'llmw-lang';

function initialLang() {
  const q = new URLSearchParams(location.search).get('lang');
  let saved = null;
  try { saved = localStorage.getItem(KEY); } catch { /* storage may be blocked */ }
  const nav = (navigator.language || '').toLowerCase().startsWith('ko') ? 'ko' : 'en';
  return (q || saved || nav) === 'ko' ? 'ko' : 'en';
}

export function LangProvider({ title, children }) {
  const [lang, setLangState] = useState(initialLang);
  const setLang = (l) => {
    setLangState(l);
    try { localStorage.setItem(KEY, l); } catch { /* ignore */ }
  };
  useEffect(() => {
    document.documentElement.lang = lang;
    document.title = title[lang];
  }, [lang, title]);
  return <LangContext.Provider value={{ lang, setLang }}>{children}</LangContext.Provider>;
}

export const useLang = () => useContext(LangContext);

/** Shows the English or Korean version of a piece of content. */
export function T({ en, ko }) {
  const { lang } = useLang();
  return <>{lang === 'ko' ? ko : en}</>;
}

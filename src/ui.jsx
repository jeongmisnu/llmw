import { useRef, useState } from 'react';
import { T, useLang } from './i18n.jsx';

/** Dark terminal block. Children are the lines, with <C>, <H>, <G>, <R>, <Y> for colours. */
export function Term({ children, refEl }) {
  return <pre className="term" ref={refEl}>{children}</pre>;
}
export const C = ({ children }) => <span className="c">{children}</span>;
export const H = ({ children }) => <span className="h">{children}</span>;
export const G = ({ children }) => <span className="g">{children}</span>;
export const R = ({ children }) => <span className="r">{children}</span>;
export const Y = ({ children }) => <span className="y">{children}</span>;

export function CopyButton({ text, className, label }) {
  const { lang } = useLang();
  const [done, setDone] = useState(false);
  const copy = () => {
    if (!navigator.clipboard) return;
    navigator.clipboard.writeText(typeof text === 'function' ? text() : text).then(() => {
      setDone(true);
      setTimeout(() => setDone(false), 1200);
    }, () => {});
  };
  return (
    <button type="button" className={className} onClick={copy}>
      {done ? (lang === 'ko' ? '복사됨' : 'Copied') : label}
    </button>
  );
}

/** A terminal block with a copy button under it that copies its text. */
export function CopyTerm({ children, label }) {
  const ref = useRef(null);
  return (
    <>
      <Term refEl={ref}>{children}</Term>
      <p><CopyButton className="btn" text={() => ref.current?.textContent ?? ''} label={label} /></p>
    </>
  );
}

export const INSTALL = 'go install github.com/jeongmisnu/llmw/cmd/llmw@latest';

export function Install() {
  return (
    <div className="install">
      <span className="c">$</span>
      <span id="cmd">{INSTALL}</span>
      <CopyButton text={INSTALL} label={<T en="Copy" ko="복사" />} />
    </div>
  );
}

const SHOT_LANGS = ['en', 'ko'];

/** Viewer screenshot in a browser frame, in the current language. */
export function Shot({ name, alt, lazy }) {
  const { lang } = useLang();
  return (
    <div className="shot">
      <div className="top"><i /><i /><i /></div>
      <img src={`shots/${SHOT_LANGS.includes(lang) ? lang : 'en'}-${name}.png`} alt={alt[lang] ?? alt.en} width="1280" height="800" loading={lazy ? 'lazy' : undefined} />
    </div>
  );
}

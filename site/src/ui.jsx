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

/** One-line installers from the llmw repository: they pick the right release file, check it with SHA256SUMS
 *  and install it for this user only. Running the same line again updates llmw. */
export const INSTALL_UNIX = 'curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh';
export const INSTALL_WIN = 'irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex';
export const INSTALL_GO = 'go install github.com/jeongmisnu/llmw/cmd/llmw@latest';

export const OS = [
  { id: 'unix', label: 'macOS · Linux', cmd: INSTALL_UNIX },
  { id: 'win', label: 'Windows', cmd: INSTALL_WIN },
];

const guessOS = () => (/Windows/i.test(navigator.userAgent) ? 'win' : 'unix');

/** Hook for the install line of the visitor's system, with a switch for the other one. */
export function useOS() {
  const [os, setOS] = useState(guessOS);
  return [OS.find((o) => o.id === os), setOS];
}

export function OSSwitch({ os, setOS }) {
  return (
    <div className="lang os" role="group" aria-label="System">
      {OS.map((o) => (
        <button key={o.id} type="button" aria-pressed={o.id === os.id} onClick={() => setOS(o.id)}>{o.label}</button>
      ))}
    </div>
  );
}

export function Install() {
  const [os, setOS] = useOS();
  return (
    <>
      <div className="os-row">
        <span className="small mute"><T en="Install on" ko="설치할 시스템" /></span>
        <OSSwitch os={os} setOS={setOS} />
      </div>
      <div className="install">
        <span className="c">{os.id === 'win' ? '>' : '$'}</span>
        <span id="cmd">{os.cmd}</span>
        <CopyButton text={os.cmd} label={<T en="Copy" ko="복사" />} />
      </div>
      <p className="small mute" style={{ marginTop: 8 }}>{os.id === 'win'
        ? <T en="Paste it into PowerShell." ko="PowerShell에 붙여 넣으세요." />
        : <T en="Paste it into the Terminal app." ko="터미널 앱에 붙여 넣으세요." />}</p>
    </>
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

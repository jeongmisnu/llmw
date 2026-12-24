import { LANGS, T, useLang } from './i18n.jsx';
import { ThemeSwitch } from './theme.jsx';
import { LATEST } from './updates.jsx';

export const REPO = 'https://github.com/jeongmisnu/llmw';

const MENU = [
  { page: 'features', en: 'Features', ko: '기능' },
  { page: 'start', en: 'Get started', ko: '시작하기' },
  { page: 'translate', en: 'Translate', ko: '번역 참여' },
  { page: 'server', en: 'Server', ko: '서버 버전' },
  { page: 'qa', en: 'Q&A', ko: 'Q&A' },
  { page: 'experiments', en: 'Experiments', ko: '실험' },
  { page: 'updates', en: 'Updates', ko: '업데이트 소식' },
];

function LangSwitch() {
  const { lang, setLang } = useLang();
  return (
    <div className="lang" role="group" aria-label="Language">
      {LANGS.map(({ code, label }) => (
        <button key={code} type="button" aria-pressed={lang === code} onClick={() => setLang(code)}>{label}</button>
      ))}
    </div>
  );
}

/** The bar at the top of every page: news about the latest version. */
function Notice() {
  const v = LATEST.version;
  const href = `updates.html#v${v}`;
  return (
    <div className="notice">
      {LATEST.date ? (
        <T
          en={<>llmw {v} is out. <a href={href}>See what's new</a></>}
          ko={<>llmw {v} 버전이 나왔습니다. <a href={href}>바뀐 점 보기</a></>}
        />
      ) : (
        <T
          en={<>llmw {v} is coming soon. <a href={href}>See what's new</a></>}
          ko={<>llmw {v} 버전이 곧 나옵니다. <a href={href}>바뀐 점 보기</a></>}
        />
      )}
    </div>
  );
}

function Mark() {
  return (
    <svg className="mark" viewBox="0 0 32 32" width="26" height="26" aria-hidden="true">
      <rect x="4" y="3" width="24" height="26" rx="3" fill="none" stroke="currentColor" strokeWidth="2.4" />
      <g fill="currentColor">
        <rect x="4" y="15" width="24" height="2.4" />
        <rect x="8" y="7" width="3.4" height="8" />
        <rect x="17.2" y="6.4" width="3.4" height="8.6" />
        <rect x="8" y="24" width="12" height="2.4" />
        <rect x="9.4" y="20.6" width="10" height="2.4" />
      </g>
      <g fill="var(--mark)">
        <rect x="12.6" y="9" width="3.4" height="6" />
        <rect x="21.6" y="19.4" width="3.4" height="7" />
      </g>
    </svg>
  );
}

export default function Layout({ page, children }) {
  return (
    <>
      {page !== 'updates' && <Notice />}
      <header className="bar">
        <div className="in">
          <a className="brand" href="index.html"><Mark />llmw</a>
          <nav className="menu" aria-label="Main">
            {MENU.map((m) => (
              <a key={m.page} href={`${m.page}.html`} aria-current={m.page === page ? 'page' : undefined}>
                <T en={m.en} ko={m.ko} />
              </a>
            ))}
          </nav>
          <div className="right">
            <a className="gh" href={REPO}>GitHub</a>
            <LangSwitch />
            <ThemeSwitch />
          </div>
        </div>
      </header>
      <main>{children}</main>
      <footer>
        <div className="in">
          <div>
            <a className="brand" href="index.html"><Mark />llmw</a>
            <div><T en="Free and open source under the MIT License." ko="무료이며 MIT 라이선스의 오픈소스입니다." /></div>
          </div>
          <div>
            <b><T en="Product" ko="제품" /></b>
            {MENU.map((m) => (
              <a key={m.page} href={`${m.page}.html`}>
                {m.page === 'server' ? <T en="Server (coming soon)" ko="서버 버전 (공개 예정)" /> : <T en={m.en} ko={m.ko} />}
              </a>
            ))}
          </div>
          <div>
            <b><T en="Project" ko="프로젝트" /></b>
            <a href={REPO}>GitHub</a>
            <a href={`${REPO}/blob/main/LICENSE`}><T en="MIT License" ko="MIT 라이선스" /></a>
            <a href={`${REPO}/issues`}><T en="Issues" ko="이슈" /></a>
          </div>
        </div>
      </footer>
    </>
  );
}

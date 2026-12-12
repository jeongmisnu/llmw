import { LANGS, T, useLang } from './i18n.jsx';

export const REPO = 'https://github.com/jeongmisnu/llmw';

const MENU = [
  { page: 'features', en: 'Features', ko: '기능' },
  { page: 'start', en: 'Get started', ko: '시작하기' },
  { page: 'translate', en: 'Translate', ko: '번역 참여' },
  { page: 'server', en: 'Server', ko: '서버 버전' },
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

function Notice() {
  return (
    <div className="notice">
      <T
        en={<>llmw Server, a self-hosted edition for individuals and companies, is coming soon. <a href="server.html">Learn more</a></>}
        ko={<>개인과 기업이 자기 서버에 설치해 쓰는 llmw 서버 버전이 곧 공개됩니다. <a href="server.html">자세히 보기</a></>}
      />
    </div>
  );
}

export default function Layout({ page, children }) {
  return (
    <>
      {page !== 'server' && <Notice />}
      <header className="bar">
        <div className="in">
          <a className="brand" href="index.html">llmw</a>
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
          </div>
        </div>
      </header>
      <main>{children}</main>
      <footer>
        <div className="in">
          <div>
            <a className="brand" href="index.html">llmw</a>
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

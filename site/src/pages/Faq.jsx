import { useState } from 'react';
import { T, useLang } from '../i18n.jsx';
import { FAQ_GROUPS } from '../faq.jsx';
import { REPO } from '../Layout.jsx';

/** Copies the link to one answer, so it can be pasted as a reply. */
function LinkButton({ id }) {
  const { lang } = useLang();
  const [done, setDone] = useState(false);
  const copy = () => {
    const url = `${location.origin}${location.pathname}#${id}`;
    navigator.clipboard?.writeText(url).then(() => {
      setDone(true);
      setTimeout(() => setDone(false), 1200);
    }, () => {});
  };
  return (
    <button type="button" className="qlink" onClick={copy} title={lang === 'ko' ? '이 답의 링크 복사' : 'Copy a link to this answer'}>
      {done ? (lang === 'ko' ? '복사됨' : 'Copied') : (lang === 'ko' ? '링크 복사' : 'Copy link')}
    </button>
  );
}

export default function Faq() {
  return (
    <>
      <div className="phead"><div className="in">
        <h1><T en="Questions and answers" ko="자주 묻는 질문" /></h1>
        <p className="lead"><T
          en="Short answers to what people ask most about llmw. Each answer has its own link you can share."
          ko="llmw에 대해 가장 많이 묻는 것에 짧게 답합니다. 답마다 따로 링크가 있어서 그대로 공유할 수 있습니다." /></p>
      </div></div>

      <div className="in docs">
        <nav className="side" aria-label="On this page">
          <b><T en="On this page" ko="이 페이지" /></b>
          {FAQ_GROUPS.map((g) => <a key={g.id} href={`#${g.id}`}><T en={g.en} ko={g.ko} /></a>)}
        </nav>

        <article className="doc faq">
          {FAQ_GROUPS.map((g) => (
            <section key={g.id}>
              <h2 id={g.id}><T en={g.en} ko={g.ko} /></h2>
              {g.items.map(([id, qen, qko, aen, ako]) => (
                <div className="qa" key={id} id={id}>
                  <h3><a href={`#${id}`}><T en={qen} ko={qko} /></a><LinkButton id={id} /></h3>
                  <p><T en={aen} ko={ako} /></p>
                </div>
              ))}
            </section>
          ))}
          <p className="mute"><T
            en={<>Didn't find your question? Ask on <a href={`${REPO}/issues`}>GitHub issues</a>. Please don't paste your wiki or plans there: issues are public.</>}
            ko={<>찾는 질문이 없다면 <a href={`${REPO}/issues`}>GitHub 이슈</a>로 물어봐 주세요. 이슈는 공개되니 위키나 기획 내용은 붙여 넣지 마세요.</>} /></p>
        </article>
      </div>
    </>
  );
}

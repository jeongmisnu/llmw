import { useEffect, useState } from 'react';
import { T, useLang } from '../i18n.jsx';
import { FAQ_GROUPS } from '../faq.jsx';
import { REPO } from '../Layout.jsx';

const ALL_IDS = FAQ_GROUPS.flatMap((g) => g.items.map((i) => i.id));
const hashId = () => decodeURIComponent(location.hash.slice(1));

/** Copies the link to one answer, so it can be pasted as a reply. */
function LinkButton({ id }) {
  const { lang } = useLang();
  const [done, setDone] = useState(false);
  const copy = () => {
    navigator.clipboard?.writeText(`${location.origin}${location.pathname}#${id}`).then(() => {
      setDone(true);
      setTimeout(() => setDone(false), 1200);
    }, () => {});
  };
  return (
    <button type="button" className="qlink" onClick={copy}>
      {done ? (lang === 'ko' ? '링크를 복사했습니다' : 'Link copied') : (lang === 'ko' ? '이 답의 링크 복사' : 'Copy a link to this answer')}
    </button>
  );
}

export default function Faq() {
  const { lang } = useLang();
  const [open, setOpen] = useState(() => new Set(ALL_IDS.includes(hashId()) ? [hashId()] : []));

  // A link to one answer opens it and scrolls to it.
  useEffect(() => {
    const go = () => {
      const id = hashId();
      if (!ALL_IDS.includes(id)) return;
      setOpen((s) => new Set(s).add(id));
      requestAnimationFrame(() => document.getElementById(id)?.scrollIntoView({ block: 'start' }));
    };
    go();
    addEventListener('hashchange', go);
    return () => removeEventListener('hashchange', go);
  }, []);

  const toggle = (id, isOpen) => setOpen((s) => {
    const n = new Set(s);
    if (isOpen) n.add(id); else n.delete(id);
    return n;
  });
  const allOpen = open.size === ALL_IDS.length;
  const pick = (pair) => (lang === 'ko' ? pair[1] : pair[0]) ?? pair[0];

  return (
    <>
      <div className="phead"><div className="in">
        <h1>Q&amp;A</h1>
        <p className="lead"><T
          en="Short answers to what people ask most about llmw. Click a question to see its answer."
          ko="llmw에 대해 가장 많이 묻는 것에 답합니다. 질문을 누르면 답이 펼쳐집니다." /></p>
      </div></div>

      <div className="in qa-wrap">
        <div className="qa-tools">
          <button type="button" className="btn" onClick={() => setOpen(allOpen ? new Set() : new Set(ALL_IDS))}>
            {allOpen ? <T en="Collapse all" ko="모두 접기" /> : <T en="Expand all" ko="모두 펼치기" />}
          </button>
        </div>

        {FAQ_GROUPS.map((g) => (
          <section className="qa-group" key={g.id} id={g.id}>
            <h2><T en={g.en} ko={g.ko} /></h2>
            <div className="qa-list">
              {g.items.map((item) => (
                <details key={item.id} id={item.id} open={open.has(item.id)}
                  onToggle={(e) => toggle(item.id, e.currentTarget.open)}>
                  <summary>{pick(item.q)}</summary>
                  <div className="qa-body">
                    <p className="qa-lead">{pick(item.a)}</p>
                    {item.more.length > 0 && <ul>{item.more.map((m, i) => <li key={i}>{pick(m)}</li>)}</ul>}
                    <LinkButton id={item.id} />
                  </div>
                </details>
              ))}
            </div>
          </section>
        ))}

        <p className="mute qa-foot"><T
          en={<>Didn't find your question? Ask on <a href={`${REPO}/issues`}>GitHub issues</a>. Please don't paste your wiki or plans there: issues are public.</>}
          ko={<>찾는 질문이 없다면 <a href={`${REPO}/issues`}>GitHub 이슈</a>로 물어봐 주세요. 이슈는 공개되니 위키나 기획 내용은 붙여 넣지 마세요.</>} /></p>
      </div>
    </>
  );
}

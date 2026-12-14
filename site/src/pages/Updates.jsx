import { T, useLang } from '../i18n.jsx';
import { UPDATES } from '../updates.jsx';
import { REPO } from '../Layout.jsx';

function When({ date }) {
  const { lang } = useLang();
  if (!date) return <span className="soon"><T en="Coming soon" ko="곧 공개" /></span>;
  const d = new Date(`${date}T00:00:00`);
  const text = lang === 'ko'
    ? `${d.getFullYear()}년 ${d.getMonth() + 1}월 ${d.getDate()}일`
    : d.toLocaleDateString('en', { year: 'numeric', month: 'long', day: 'numeric' });
  return <time dateTime={date}>{text}</time>;
}

function List({ title, items }) {
  if (!items?.length) return null;
  return (
    <>
      <h3>{title}</h3>
      <ul>{items.map(([en, ko], i) => <li key={i}><T en={en} ko={ko} /></li>)}</ul>
    </>
  );
}

export default function Updates() {
  return (
    <>
      <div className="phead"><div className="in">
        <h1><T en="Updates" ko="업데이트 소식" /></h1>
        <p className="lead"><T
          en="What's new in each version of llmw, and what to do after you update."
          ko="llmw 버전마다 무엇이 바뀌었는지, 업데이트한 뒤 무엇을 하면 되는지 알려 드립니다." /></p>
      </div></div>

      <div className="in">
        {UPDATES.map((u) => (
          <section className="rel" key={u.version} id={`v${u.version}`}>
            <div className="rel-head">
              <h2>{u.version}</h2>
              <div className="mute"><When date={u.date} /></div>
            </div>
            <div className="rel-body">
              <p className="lead"><T en={u.summary.en} ko={u.summary.ko} /></p>
              <List title={<T en="New" ko="새로 든 것" />} items={u.added} />
              <List title={<T en="Fixed" ko="고친 것" />} items={u.fixed} />
              {u.steps && (
                <>
                  <h3><T en="After you update" ko="업데이트한 뒤에" /></h3>
                  <ol>{u.steps.map(([en, ko], i) => <li key={i}><T en={en} ko={ko} /></li>)}</ol>
                </>
              )}
              {u.date && (
                <p className="small mute"><a href={`${REPO}/releases/tag/v${u.version}`}><T en="Download files for this version" ko="이 버전 파일 받기" /></a></p>
              )}
            </div>
          </section>
        ))}
        <p className="mute" style={{ padding: '8px 0 72px' }}><T
          en={<>How to install or update: <a href="start.html#install">Get started</a>.</>}
          ko={<>설치하거나 업데이트하는 방법은 <a href="start.html#install">시작하기</a>에 있습니다.</>} /></p>
      </div>
    </>
  );
}

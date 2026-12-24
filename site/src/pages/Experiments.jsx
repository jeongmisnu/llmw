import { T, useLang } from '../i18n.jsx';
import { EXPERIMENTS, STATUS } from '../experiments.jsx';

/** Turns `code` spans inside a plain string into <code>. */
function Text({ s }) {
  return s.split(/(`[^`]+`)/).map((p, i) => (p.startsWith('`') ? <code key={i}>{p.slice(1, -1)}</code> : p));
}

/** A [en, ko] pair (or one string for both) in the current language. */
function L({ v }) {
  const { lang } = useLang();
  const s = Array.isArray(v) ? (lang === 'ko' ? v[1] : v[0]) : v;
  return <Text s={s} />;
}

function When({ date }) {
  const { lang } = useLang();
  const d = new Date(`${date}T00:00:00`);
  const text = lang === 'ko'
    ? `${d.getFullYear()}년 ${d.getMonth() + 1}월 ${d.getDate()}일`
    : d.toLocaleDateString('en', { year: 'numeric', month: 'long', day: 'numeric' });
  return <time dateTime={date}>{text}</time>;
}

function Table({ t }) {
  return (
    <>
      {t.caption && <p className="cap exp-cap"><L v={t.caption} /></p>}
      <div className="tbl">
        <table>
          <thead><tr>{t.head.map((h, i) => <th key={i}><L v={h} /></th>)}</tr></thead>
          <tbody>
            {t.rows.map((r, i) => (
              <tr key={i}>{r.map((c, j) => <td key={j}><L v={c} /></td>)}</tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}

function List({ title, items }) {
  if (!items?.length) return null;
  return (
    <>
      <h3>{title}</h3>
      <ul>{items.map((it, i) => <li key={i}><L v={it} /></li>)}</ul>
    </>
  );
}

export default function Experiments() {
  return (
    <>
      <div className="phead"><div className="in">
        <h1><T en="Experiments" ko="실험" /></h1>
        <p className="lead"><T
          en="Every test we ran while building llmw, newest first. What worked is here, and so is what did not, what surprised us, and the limits of each test."
          ko="llmw를 만들며 한 시험을 최근 것부터 모두 적습니다. 잘 된 것만이 아니라 안 된 것, 기대와 달랐던 것, 시험마다의 한계도 함께 적습니다." /></p>
      </div></div>

      <div className="in">
        <section className="rel exp-how">
          <div className="rel-head"><h2 className="exp-h"><T en="How we test" ko="시험하는 방법" /></h2></div>
          <div className="rel-body">
            <ul>
              <li><T
                en="Since December 14, 2026 we measure only on invented example data, such as a wiki for an imaginary company's messenger, scheduler and approval tool. Users' real plans are never used."
                ko="2026년 12월 14일부터는 직접 만든 예시 데이터로만 잽니다. 가상 회사의 메신저·스케줄·결재 도구 위키 같은 것입니다. 사용자의 실제 기획은 쓰지 않습니다." /></li>
              <li><T
                en="A few early tests ran on the developer's own documents. Only their numbers are shown here, never their contents."
                ko="초기 시험 몇 개는 개발자의 실제 문서로 했습니다. 여기에는 숫자만 적고 내용은 싣지 않습니다." /></li>
              <li><T
                en="Right answers are fixed before a test runs. Most example data and answers were written by an AI (Claude), so they are tidier than real writing and may favour what we built."
                ko="정답은 시험을 돌리기 전에 정합니다. 예시 데이터와 정답은 대부분 AI(Claude)가 썼습니다. 실제 글보다 깔끔하고, 만든 쪽에 유리할 수 있습니다." /></li>
              <li><T
                en="Model tests ran on the developer's Mac (Apple M2 Pro, 32 GB of memory). Samples are small, so a difference of a few can be chance."
                ko="모델 시험은 개발자의 Mac(Apple M2 Pro, 메모리 32GB)에서 돌렸습니다. 표본이 작아 몇 개 차이는 우연일 수 있습니다." /></li>
              <li><T
                en="Each test says where it stands: in a released version, waiting for the next version, under review, or only an experiment."
                ko="시험마다 지금 어디까지 왔는지 적습니다: 릴리스된 버전에 들어 있음, 다음 버전에 들어감, 검토 중, 실험만." /></li>
            </ul>
          </div>
        </section>

        {EXPERIMENTS.map((e) => (
          <section className="rel exp" key={e.id} id={e.id}>
            <div className="rel-head">
              <div className="mute"><When date={e.date} /></div>
              <p className="exp-state"><L v={STATUS[e.status]} /></p>
            </div>
            <div className="rel-body">
              <h2 className="exp-h"><L v={e.title} /></h2>
              <p className="lead"><L v={e.question} /></p>
              <List title={<T en="How we measured" ko="어떻게 쟀나" />} items={e.how} />
              <h3><T en="Results" ko="결과" /></h3>
              <Table t={e.table} />
              <List title={<T en="What we learned" ko="알게 된 것" />} items={e.learned} />
              <List title={<T en="Limits" ko="한계" />} items={e.limits} />
              {e.note && <p className="exp-note"><L v={e.note} /></p>}
            </div>
          </section>
        ))}
        <p className="mute" style={{ padding: '8px 0 72px' }}><T
          en={<>What each released version changed: <a href="updates.html">Updates</a>.</>}
          ko={<>릴리스마다 바뀐 점은 <a href="updates.html">업데이트 소식</a>에 있습니다.</>} /></p>
      </div>
    </>
  );
}

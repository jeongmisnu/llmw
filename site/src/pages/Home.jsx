import { T } from '../i18n.jsx';
import { Install, Shot } from '../ui.jsx';
import { ContextSample } from '../samples.jsx';
import { SAFETY } from '../safety.jsx';

const IDEAS = [
  {
    en: ['Your plans stay on your computer', 'llmw does not use git and never uploads your wiki. It keeps its own save history, so you can see what changed and bring any document back.'],
    ko: ['기획은 내 컴퓨터에만 남습니다', 'llmw는 git을 쓰지 않고 위키를 어디에도 올리지 않습니다. 자체 저장 이력이 있어서 무엇이 바뀌었는지 보고 어떤 문서든 되돌릴 수 있습니다.'],
  },
  {
    en: ['Every plan, big or small', 'Decisions and their details, from specs and numbers to plans and open questions, all go in the wiki. A wiki that holds only decisions leaves the AI to rediscover the rest.'],
    ko: ['큰 것부터 세세한 것까지', '결정과 그 상세, 설계와 수치부터 계획과 열린 질문까지 모두 위키에 씁니다. 결정만 있는 위키는 나머지를 AI가 매번 다시 찾게 만듭니다.'],
  },
  {
    en: ['Reasons over rules', 'Each decision records why it was made, what was rejected and why, and when to revisit it. The AI reasons from that instead of following a rigid harness.'],
    ko: ['규칙보다 이유', '결정마다 왜 정했는지, 무엇을 왜 버렸는지, 언제 다시 볼지 남깁니다. AI는 엄격한 하네스 대신 그 이유로 판단합니다.'],
  },
  {
    en: ['Plans go in the wiki, not AI memory', 'AI tools keep their own memory files. llmw reminds the AI to put plans in the wiki instead, where every AI tool and every later session can find them.'],
    ko: ['기획은 AI 메모리가 아니라 위키에', 'AI 도구는 자기 메모리 파일을 따로 둡니다. llmw는 AI가 기획을 그곳 대신 위키에 쓰도록 알려 줘서, 어떤 AI 도구든 다음 세션이든 찾을 수 있게 합니다.'],
  },
  {
    en: ["You approve what's finished", 'The AI cannot change the meaning of a confirmed document without your approval. Every edit is kept in a history you can review and undo.'],
    ko: ['끝맺은 문서는 사용자 허락으로만', '확정된 문서의 내용은 사용자 허락 없이 바꿀 수 없습니다. 모든 수정은 이력으로 남아 확인하고 되돌릴 수 있습니다.'],
  },
];

const TOOLS = [
  { name: 'Claude Code', en: 'Reads the summary at the start of every session.', ko: '세션마다 시작할 때 요약을 읽습니다.' },
  { name: 'Codex (GPT)', en: 'Same, after you trust the hook once in Codex.', ko: 'Codex에서 훅을 한 번 신뢰해 주면 똑같이 동작합니다.' },
  { name: 'Gemini CLI', en: "Same, through Gemini's own session start hook.", ko: 'Gemini 자체 세션 시작 훅으로 똑같이 동작합니다.' },
  { name: 'Cursor, VS Code, Grok Build', en: 'Use the wiki through the llmw skill, and the MCP server if you choose it.', ko: 'llmw 스킬로, 원하면 MCP 서버로도 위키를 씁니다.' },
];

export default function Home() {
  return (
    <>
      <div className="in hero">
        <div>
          <h1><T en={<>Your AI forgets.<br />Your wiki doesn't.</>} ko={<>AI는 잊어도<br />위키는 기억합니다.</>} /></h1>
          <p className="lead">
            <T
              en={<><b>Users plan and decide; AI implements and records.</b> llmw keeps every plan, from big decisions down to the smallest details, in a Markdown wiki on your computer, and gives your AI a short summary of it at the start of every session.</>}
              ko={<><b>사용자는 기획하고 판단하고, AI는 구현하고 기록합니다.</b> llmw는 큰 결정부터 세세한 상세까지 모든 기획을 내 컴퓨터의 마크다운 위키에 남기고, 세션을 시작할 때마다 그 요약을 AI에게 넘겨 줍니다.</>}
            />
          </p>
          <Install />
          <p className="free">
            <T en="Free and open source under the MIT License. For macOS, Linux and Windows." ko="무료이며 MIT 라이선스의 오픈소스입니다. macOS·Linux·Windows에서 동작합니다." />
          </p>
          <div className="btns">
            <a className="btn main" href="start.html"><T en="Get started" ko="시작하기" /></a>
            <a className="btn" href="features.html"><T en="See what it does" ko="기능 살펴보기" /></a>
          </div>
        </div>
        <Shot
          name="doc"
          alt={{
            en: 'The llmw viewer showing a confirmed decision with its reasons, rejected alternatives and when to revisit it',
            ko: '확정된 결정을 이유, 버린 대안, 다시 볼 조건과 함께 보여 주는 llmw 뷰어',
          }}
        />
      </div>

      <section className="band">
        <div className="in">
          <h2><T en="What llmw does and doesn't do" ko="llmw가 하는 일과 하지 않는 일" /></h2>
          <div className="rows">
            {SAFETY.map(([qen, qko, aen, ako]) => (
              <div key={qen}>
                <h3><T en={qen} ko={qko} /></h3>
                <p><T en={aen} ko={ako} /></p>
              </div>
            ))}
          </div>
        </div>
      </section>

      <section className="band alt">
        <div className="in two">
          <div>
            <h2><T en={<>AI is good at building.<br />What it lacks is memory.</>} ko={<>AI는 잘 만듭니다.<br />부족한 건 기억입니다.</>} /></h2>
          </div>
          <div>
            <p className="lead"><T
              en="Every new session starts from scratch. The AI asks again about things you already settled, redesigns what was decided, and you end up explaining the same plan over and over."
              ko="새 세션은 늘 처음부터 시작합니다. AI는 이미 정한 것을 다시 묻고, 결정된 것을 다시 설계하고, 사용자는 같은 기획을 몇 번이고 다시 설명하게 됩니다." /></p>
            <p className="lead"><T
              en="llmw writes the plan down once, in a form AI reads with few tokens, and puts it in front of the AI every time a session starts."
              ko="llmw는 기획을 AI가 적은 토큰으로 읽을 수 있는 형태로 한 번 적어 두고, 세션이 시작될 때마다 AI 앞에 놓아 줍니다." /></p>
          </div>
        </div>
      </section>

      <section className="band">
        <div className="in two mid">
          <div>
            <p className="small mute" style={{ marginBottom: 8 }}><T en="What your AI sees when a session starts" ko="세션이 시작될 때 AI가 보는 것" /></p>
            <h2><T en="Every session starts where the last one left off" ko="세션은 지난번이 끝난 곳에서 시작합니다" /></h2>
            <p className="mute"><T
              en={<>A session start hook runs <code>llmw context</code>. Instead of reading whole folders, the AI gets confirmed decisions, rejected options and open questions within a token budget of 1,500 by default.</>}
              ko={<>세션 시작 훅이 <code>llmw context</code>를 실행합니다. AI는 폴더를 통째로 읽는 대신, 확정 결정과 버린 대안과 열린 질문을 기본 1,500토큰 예산 안에서 받습니다.</>} /></p>
            <div className="figs">
              <div><b>3,250 → 1,540</b><span><T en="tokens to start a session" ko="세션 시작에 드는 토큰" /></span></div>
              <div><b>20k → 1.8k</b><span><T en="tokens to understand a design" ko="설계를 파악하는 데 드는 토큰" /></span></div>
            </div>
            <p className="small mute"><T en="Rough numbers measured on the author's own projects." ko="만든 사용자의 프로젝트에서 잰 대략의 수치입니다." /></p>
          </div>
          <ContextSample />
        </div>
      </section>

      <section className="band alt">
        <div className="in">
          <h2><T en="Built around a few ideas" ko="몇 가지 생각에서 출발했습니다" /></h2>
          <div className="rows">
            {IDEAS.map((i) => (
              <div key={i.en[0]}>
                <h3><T en={i.en[0]} ko={i.ko[0]} /></h3>
                <p><T en={i.en[1]} ko={i.ko[1]} /></p>
              </div>
            ))}
          </div>
          <a className="more" href="features.html"><T en="All features →" ko="기능 전체 보기 →" /></a>
        </div>
      </section>

      <section className="band">
        <div className="in two mid">
          <div>
            <h2><T en="Works with the AI tools you already use" ko="지금 쓰는 AI 도구 그대로" /></h2>
            <p className="mute"><T
              en={<>Connect a project folder once with <code>llmw init</code>. From then on, your AI tool reads the summary by itself whenever a session starts. You never have to say "read the wiki first".</>}
              ko={<>프로젝트 폴더를 <code>llmw init</code>으로 한 번 연결하면, 그다음부터는 세션이 시작될 때마다 AI 도구가 알아서 요약을 읽습니다. "위키부터 읽어"라고 말할 필요가 없습니다.</>} /></p>
            <a className="more" href="start.html"><T en="Set it up step by step →" ko="차근차근 설치하기 →" /></a>
          </div>
          <div className="rows">
            {TOOLS.map((t) => (
              <div key={t.name}><h3>{t.name}</h3><p><T en={t.en} ko={t.ko} /></p></div>
            ))}
          </div>
        </div>
      </section>
    </>
  );
}

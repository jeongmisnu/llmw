import { T } from '../i18n.jsx';
import { Install, Shot } from '../ui.jsx';
import { ContextSample } from '../samples.jsx';
import { SAFETY } from '../safety.jsx';

const IDEAS = [
  {
    en: ['The wiki is stored on your computer', 'llmw keeps the wiki in a folder on your computer and never uploads it: no git, no GitHub, no server. Your AI tool reads what it needs, like any other file you work on. llmw keeps its own save history, so you can see what changed and bring any document back.'],
    ko: ['위키는 내 컴퓨터에 저장됩니다', 'llmw는 위키를 내 컴퓨터의 폴더에 두고 어디에도 올리지 않습니다. git도, GitHub도, 서버도 쓰지 않습니다. AI 도구는 다른 작업 파일처럼 필요한 부분을 읽습니다. 자체 저장 이력이 있어서 무엇이 바뀌었는지 보고 어떤 문서든 되돌릴 수 있습니다.'],
  },
  {
    en: ['Every plan, big or small', 'Not only decisions but their details, from specs and numbers to plans and open questions, are meant to go in the wiki. A wiki that holds only decisions leaves the AI to rediscover the rest. The wiki holds what gets recorded: you ask, or the AI records as you work.'],
    ko: ['큰 것부터 세세한 것까지', '결정만이 아니라 그 상세, 설계와 수치부터 계획과 열린 질문까지 위키에 쓰도록 합니다. 결정만 있는 위키는 나머지를 AI가 매번 다시 찾게 만듭니다. 위키에는 기록한 것만 남습니다. 사용자가 부탁하거나, 작업하면서 AI가 기록합니다.'],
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
    en: ["You approve what's finished", 'llmw refuses to change the meaning or status of a confirmed document without your approval. The files are plain Markdown, so an AI could still edit one directly; llmw check finds such edits and llmw save stops until they are sorted out. Every edit through llmw is kept in a history you can review and undo.'],
    ko: ['끝맺은 문서는 사용자 허락으로만', '확정된 문서의 내용이나 상태를 사용자 허락 없이 바꾸려 하면 llmw가 거부합니다. 파일은 평범한 마크다운이라 AI가 직접 고칠 수는 있지만, llmw check가 그런 수정을 찾아내고 llmw save는 정리될 때까지 멈춥니다. llmw로 한 수정은 모두 이력으로 남아 확인하고 되돌릴 수 있습니다.'],
  },
];

const TOOLS = [
  { name: 'Claude Code', en: 'A session start hook hands it the summary every time.', ko: '세션 시작 훅이 매번 요약을 넘깁니다.' },
  { name: 'Codex (GPT)', en: 'Same, after you trust the hook once in Codex.', ko: 'Codex에서 훅을 한 번 신뢰해 주면 똑같이 동작합니다.' },
  { name: 'Gemini CLI', en: "Same, through Gemini's own session start hook.", ko: 'Gemini 자체 세션 시작 훅으로 똑같이 동작합니다.' },
  { name: 'Cursor, VS Code, Grok Build', en: 'No session start hook. They use the wiki through the llmw skill, and the MCP server if you choose it, when the task calls for it.', ko: '세션 시작 훅은 없습니다. 일이 필요로 할 때 llmw 스킬로, 고르면 MCP 서버로도 위키를 씁니다.' },
];

export default function Home() {
  return (
    <>
      <div className="in hero">
        <div>
          <h1><T en={<>Your AI forgets.<br />Your wiki doesn't.</>} ko={<>AI는 잊어도<br />위키는 기억합니다.</>} /></h1>
          <p className="lead">
            <T
              en={<><b>Users plan and decide; AI implements and records.</b> Your AI records your plans, from big decisions down to small details, with llmw in a Markdown wiki on your computer. At the start of every session, llmw hands the AI a short summary of them.</>}
              ko={<><b>사용자는 기획하고 판단하고, AI는 구현하고 기록합니다.</b> AI가 큰 결정부터 세세한 상세까지 기획을 llmw로 내 컴퓨터의 마크다운 위키에 기록합니다. 세션을 시작할 때마다 llmw가 그 요약을 AI에게 넘겨 줍니다.</>}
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
            {SAFETY.map((item) => (
              <div key={item.id}>
                <h3><T en={item.q[0]} ko={item.q[1]} /></h3>
                <p><T en={item.a[0]} ko={item.a[1]} /> <a href={`qa.html#${item.id}`}><T en="More" ko="자세히" /></a></p>
              </div>
            ))}
          </div>
          <a className="more" href="qa.html"><T en="All Q&amp;A →" ko="Q&amp;A 전체 보기 →" /></a>
        </div>
      </section>

      <section className="band alt">
        <div className="in two">
          <div>
            <h2><T en={<>AI is good at building.<br />It forgets your plans.</>} ko={<>AI는 잘 만듭니다.<br />기획을 잊을 뿐입니다.</>} /></h2>
          </div>
          <div>
            <p className="lead"><T
              en="Every new session starts from scratch. The AI asks again about things you already settled, redesigns what was decided, and you end up explaining the same plan over and over."
              ko="새 세션은 늘 처음부터 시작합니다. AI는 이미 정한 것을 다시 묻고, 결정된 것을 다시 설계하고, 사용자는 같은 기획을 몇 번이고 다시 설명하게 됩니다." /></p>
            <p className="lead"><T
              en="With llmw, your AI writes the plan down once, as short documents with fixed sections and a one-line summary each, so it reads only what it needs. llmw puts a summary of them in front of the AI every time a session starts."
              ko="llmw를 쓰면 AI가 기획을 한 번 적어 둡니다. 문서마다 정해진 항목과 한 줄 요약이 있는 짧은 문서라서, AI는 필요한 것만 읽습니다. 세션이 시작될 때마다 llmw가 그 요약을 AI 앞에 놓아 줍니다." /></p>
          </div>
        </div>
      </section>

      <section className="band">
        <div className="in two mid">
          <div>
            <p className="small mute" style={{ marginBottom: 8 }}><T en="What your AI sees when a session starts" ko="세션이 시작될 때 AI가 보는 것" /></p>
            <h2><T en="Every session starts knowing what was decided" ko="세션은 정해진 것을 알고 시작합니다" /></h2>
            <p className="mute"><T
              en={<>A session start hook runs <code>llmw context</code>. Instead of reading whole folders, the AI gets confirmed decisions, rejected options, open questions and next steps, kept to about 1,500 tokens by default. It is a summary of what was recorded, not a replay of the last session.</>}
              ko={<>세션 시작 훅이 <code>llmw context</code>를 실행합니다. AI는 폴더를 통째로 읽는 대신, 확정 결정, 버린 대안, 열린 질문, 다음 할 일을 기본 1,500토큰 안팎으로 받습니다. 기록된 것의 요약이지, 지난 세션을 그대로 되살리는 것은 아닙니다.</>} /></p>
            <div className="figs">
              <div><b>3,250 → 1,540</b><span><T en="tokens read at session start, before and after llmw" ko="세션 시작에 읽는 토큰, llmw 전과 후" /></span></div>
              <div><b>20k → 1.8k</b><span><T en="tokens to understand a design: narrative docs vs. the wiki" ko="설계 파악에 드는 토큰: 서술형 문서 대 위키" /></span></div>
            </div>
            <p className="small mute"><T en="Rough numbers from the author's own projects, not a guarantee. The first compares what the AI read at session start before llmw with the llmw summary, whose default budget is about 1,500 tokens. The second compares reading a design from narrative documents with reading the same design from the wiki. Run llmw savings to estimate it on your own wiki." ko="만든 사용자의 프로젝트에서 잰 대략의 수치이며, 보장하는 값은 아닙니다. 첫째는 llmw 전에 세션 시작 때 읽던 양과 llmw 요약(기본 예산 1,500토큰 안팎)을 비교한 것입니다. 둘째는 같은 설계를 서술형 문서로 읽을 때와 위키로 읽을 때를 비교한 것입니다. llmw savings로 내 위키에서 어림해 볼 수 있습니다." /></p>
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
            <h2><T en="Works with popular AI coding tools" ko="많이 쓰는 AI 코딩 도구에서 동작" /></h2>
            <p className="mute"><T
              en={<>Connect a project folder once with <code>llmw init</code>. In Claude Code, Codex and Gemini CLI, a session start hook then hands over the summary by itself, so you don't have to say "read the wiki first". Other tools use the wiki through the llmw skill or MCP.</>}
              ko={<>프로젝트 폴더를 <code>llmw init</code>으로 한 번 연결합니다. Claude Code, Codex, Gemini CLI에서는 세션 시작 훅이 알아서 요약을 넘기므로 "위키부터 읽어"라고 말할 필요가 없습니다. 다른 도구는 llmw 스킬이나 MCP로 위키를 씁니다.</>} /></p>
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

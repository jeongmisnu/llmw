import { T } from '../i18n.jsx';
import { Shot, Term, C, G, R, Y } from '../ui.jsx';
import { ContextSample } from '../samples.jsx';

const JUMP = [
  ['local', 'Stays on your computer', '내 컴퓨터에만 저장'],
  ['context', 'Session start summary', '세션 시작 요약'],
  ['memory', 'Out of AI memory', 'AI 메모리와 분리'],
  ['safe', 'Finished documents', '끝맺은 문서 안전장치'],
  ['viewer', 'Viewer', '뷰어'],
  ['tools', 'AI tools', 'AI 도구'],
  ['skills', 'Skills per document', '문서별 스킬'],
  ['upgrade', 'Updating', '업데이트'],
  ['next', 'New in beta.2', 'beta.2 새 기능'],
  ['lang', 'Languages', '언어'],
];

function Feat({ id, children, last }) {
  return <section className="feat" id={id} style={last ? { borderBottom: 0 } : undefined}>{children}</section>;
}

const NEXT = [
  ['Set up in one step', '한 번에 설정',
    <>Run <code>llmw init</code> in your project folder and that is all: it makes the wiki too (in <code>~/llm-wiki</code>), and Enter takes the default at each question.</>,
    <>프로젝트 폴더에서 <code>llmw init</code> 하나면 끝납니다. 위키도 함께 만들고(<code>~/llm-wiki</code>), 질문마다 Enter만 누르면 기본값으로 갑니다.</>],
  ['Cursor, VS Code and Grok Build', 'Cursor, VS Code, Grok Build',
    'Pick Cursor, VS Code or Grok Build in llmw init, along with Claude Code, Codex and Gemini CLI. Each gets the llmw skill, and the MCP server if you choose.',
    'llmw init에서 Claude Code, Codex, Gemini CLI와 함께 Cursor, VS Code, Grok Build도 고를 수 있습니다. 도구마다 llmw 스킬을, 원하면 MCP 서버도 설정합니다.'],
  ['Chat apps and local models (MCP)', '채팅 앱과 로컬 모델 (MCP)',
    <>Apps that cannot run commands, such as LM Studio, Goose or Continue, can use the wiki through <code>llmw mcp</code>, with the same safety rules. With a model on your own computer or company server, your plans never leave it.</>,
    <>LM Studio, Goose, Continue처럼 명령을 실행하지 못하는 앱도 <code>llmw mcp</code>로 위키를 쓸 수 있고, 안전장치도 똑같습니다. 내 컴퓨터나 회사 서버의 모델과 함께 쓰면 기획이 밖으로 나가지 않습니다.</>],
  ['Several AI tools at once', '여러 AI를 동시에',
    'Several AI tools or sessions can write to the same wiki at the same time. They take turns, so numbers never clash and no change is lost.',
    '여러 AI 도구나 세션이 같은 위키에 동시에 써도 됩니다. 차례를 지켜 쓰기 때문에 번호가 겹치거나 변경이 사라지지 않습니다.'],
  ['Start from the docs you have', '지금 있는 문서에서 시작',
    <><code>llmw import</code> turns an existing docs folder, or a Notion export, into wiki documents. It shows the plan first, keeps every line of the originals and only reads them.</>,
    <><code>llmw import</code>로 지금 있는 문서 폴더나 Notion 내보내기 파일을 위키 문서로 옮깁니다. 먼저 계획을 보여 주고, 원본의 모든 줄을 그대로 옮기며, 원본은 읽기만 합니다.</>],
  ['See what llmw saves you', '얼마나 아끼는지 보기',
    <><code>llmw savings</code> estimates, on your own wiki, how many tokens your AI saves by using llmw instead of searching and reading files. It uses no AI.</>,
    <><code>llmw savings</code>는 내 위키에서 AI가 파일을 뒤지고 읽는 대신 llmw를 쓸 때 토큰을 얼마나 아끼는지 추정합니다. AI는 쓰지 않습니다.</>],
];

export default function Features() {
  return (
    <>
      <div className="phead"><div className="in">
        <h1><T en="Features" ko="기능" /></h1>
        <p className="lead"><T
          en="You talk with your AI as usual. llmw makes sure what you decided is written down, kept safe on your computer, and remembered next time."
          ko="AI와는 평소처럼 대화하면 됩니다. llmw는 정한 내용이 기록되고, 내 컴퓨터에 안전하게 남고, 다음에도 기억되도록 합니다." /></p>
        <nav className="jump" aria-label="On this page">
          {JUMP.map(([id, en, ko]) => <a key={id} href={`#${id}`}><T en={en} ko={ko} /></a>)}
        </nav>
      </div></div>

      <Feat id="local"><div className="in two">
        <div>
          <h2><T en="The wiki is stored on your computer" ko="위키는 내 컴퓨터에 저장됩니다" /></h2>
          <p><T
            en="Nobody wants their plans uploaded somewhere by accident. llmw does not use git and never sends your wiki to GitHub or any other server. It keeps its own history instead, like git but entirely local. Your AI tool still reads the parts it needs, like any other file in your project, and those go to the AI service you use."
            ko="내 기획이 모르는 사이에 어딘가로 올라가길 바라는 사용자는 없습니다. llmw는 git을 쓰지 않고, 위키를 GitHub나 다른 어떤 서버에도 보내지 않습니다. 대신 git처럼 이력을 직접 관리하되, 전부 내 컴퓨터 안에서 합니다. 다만 AI 도구는 프로젝트의 다른 파일처럼 필요한 부분을 읽고, 그 내용은 사용하는 AI 서비스로 갑니다." /></p>
          <ul>
            <li><T en={<><code>llmw save</code> checks the wiki and records the changes as one save.</>} ko={<><code>llmw save</code>는 위키를 검사하고 바뀐 내용을 저장 한 번으로 기록합니다.</>} /></li>
            <li><T en={<><code>llmw diff</code> shows the changed lines; <code>llmw log --saves</code> lists past saves.</>} ko={<><code>llmw diff</code>는 바뀐 줄을, <code>llmw log --saves</code>는 지난 저장 목록을 보여 줍니다.</>} /></li>
            <li><T en={<><code>llmw restore</code> brings a document back as it was in any save.</>} ko={<><code>llmw restore</code>는 어떤 저장 시점의 문서로든 되돌립니다.</>} /></li>
            <li><T en={<>Kept your wiki in git before? <code>llmw import-git</code> copies its history into saves once, and only reads git.</>} ko={<>전에 위키를 git으로 관리했다면 <code>llmw import-git</code>이 그 이력을 한 번 저장 기록으로 옮깁니다. git은 읽기만 합니다.</>} /></li>
          </ul>
          <p className="mute small"><T en="Your AI runs these for you. You can also run them yourself." ko="이 명령은 AI가 대신 실행합니다. 직접 실행해도 됩니다." /></p>
        </div>
        <Term>
          <C>$</C> llmw save -m "wording fix"{'\n'}
          save 2: wording fix (2 file(s)){'\n\n'}
          <C>$</C> llmw log --saves{'\n'}
          save 2 · 2026-12-11 21:53 · AI · wording fix (2 file(s)){'\n'}
          save 1 · 2026-12-11 21:53 · AI · first save (16 file(s)){'\n\n'}
          <C>$</C> llmw diff ADR-0001 --save 2{'\n'}
          save 2 · 2026-12-11 21:53 · AI · wording fix{'\n'}
          M projects/myapp/decisions/ADR-0001.md{'\n'}
          ...{'\n'}
          {' '}## Decision{'\n'}
          <R>-Users log in with an email magic link, without a password.</R>{'\n'}
          <G>+Users log in with an email magic link, with no password.</G>
        </Term>
      </div></Feat>

      <Feat id="context"><div className="in two">
        <div>
          <h2><T en="A short summary at every session start" ko="세션마다 짧은 요약으로 시작" /></h2>
          <p><T
            en={<>When a session starts, <code>llmw context</code> hands the AI what matters right now: decisions already made, options already rejected and why, questions still open, and what comes next.</>}
            ko={<>세션이 시작되면 <code>llmw context</code>가 지금 중요한 것만 AI에게 넘깁니다. 이미 정한 결정, 이미 버린 대안과 그 이유, 아직 열린 질문, 다음 할 일입니다.</>} /></p>
          <p><T
            en="It is kept to a token budget (about 1,500 by default), so the AI starts informed without reading whole folders. Rejected options are listed so the AI doesn't propose them again. It summarizes what was recorded in the wiki; it does not replay the last session."
            ko="토큰 예산(기본 1,500 안팎)에 맞춰 주기 때문에, AI는 폴더를 통째로 읽지 않고도 맥락을 알고 시작합니다. 버린 대안도 함께 넘겨서 같은 제안을 다시 하지 않게 합니다. 위키에 기록된 것의 요약이지, 지난 세션을 그대로 되살리는 것은 아닙니다." /></p>
        </div>
        <ContextSample />
      </div></Feat>

      <Feat id="memory"><div className="in two">
        <div>
          <h2><T en="Plans go in the wiki, not in AI memory" ko="기획은 AI 메모리가 아니라 위키에" /></h2>
          <p><T
            en={<>AI tools keep their own memory files, such as <code>CLAUDE.md</code> or <code>GEMINI.md</code>. Left alone, an AI writes plans there out of habit, where other AI tools and later sessions never see them. llmw keeps the two apart without you having to point it out.</>}
            ko={<>AI 도구는 <code>CLAUDE.md</code>, <code>GEMINI.md</code> 같은 자기 메모리 파일을 따로 둡니다. 그냥 두면 AI는 습관처럼 기획을 그곳에 적고, 다른 AI 도구나 다음 세션은 그 기록을 보지 못합니다. llmw는 사용자가 매번 짚어 주지 않아도 둘을 나눠 둡니다.</>} /></p>
          <ul>
            <li><T en="A boundary rule: plans, decisions, questions and to-dos go in the wiki; memory keeps only how to work and wiki IDs." ko="경계 규칙: 기획, 결정, 질문, 할 일은 위키에 쓰고, 메모리에는 일하는 방법과 위키 ID만 남깁니다." /></li>
            <li><T en="A reminder hook: when an AI is about to write a memory file, it gets one line saying that a plan belongs in the wiki. It never blocks the write." ko="알림 훅: AI가 메모리 파일을 쓰려고 할 때 “기획이라면 위키에 쓰라”는 한 줄을 넣어 줍니다. 쓰기를 막지는 않습니다." /></li>
            <li><T en={<><code>llmw note</code> makes recording a decision as quick as writing memory.</>} ko={<><code>llmw note</code>로 결정을 메모리에 적는 것만큼 빠르게 기록합니다.</>} /></li>
          </ul>
          <p className="mute small"><T en="Memory kept in the cloud, such as ChatGPT memory, is out of the hook's reach; there only the rule helps." ko="ChatGPT 메모리처럼 클라우드에 있는 메모리는 훅이 닿지 않아서, 그곳에서는 규칙만 도움이 됩니다." /></p>
        </div>
        <Term>
          <C>$</C> llmw note "Use SQLite for local storage" "One file, no server."{'\n'}
          + myapp:ADR-0002 projects/myapp/decisions/ADR-0002.md{'\n'}
          {'  '}draft: fill the other sections later (llmw guide adr).{'\n'}
          {'  '}Only the user confirms it (llmw set). Then llmw save{'\n\n'}
          <C>$</C> llmw memory{'\n'}
          AI memory files (the hook reminds when an AI tool writes one):{'\n'}
          {'  '}CLAUDE.md, CLAUDE.local.md, GEMINI.md, AGENTS.md,{'\n'}
          {'  '}AGENTS.override.md, MEMORY.md{'\n'}
          ...{'\n'}
          Plans, decisions, questions and to-dos go in the wiki, not in AI{'\n'}
          memory. Memory keeps only how to work (build, commands, code{'\n'}
          rules) and wiki IDs.
        </Term>
      </div></Feat>

      <Feat id="safe"><div className="in two">
        <div>
          <h2><T en="Finished documents need your approval" ko="끝맺은 문서는 사용자 허락이 먼저" /></h2>
          <p><T
            en="This is the one rule llmw enforces. Once a document is finished (confirmed, done, answered or superseded), llmw refuses to change its meaning or status unless the AI passes your exact words of approval."
            ko="llmw가 강제하는 단 하나의 규칙입니다. 문서가 끝맺어지면(confirmed, done, answered, superseded) AI가 사용자가 허락한 말을 그대로 넘기지 않는 한, llmw는 그 내용이나 상태를 바꾸지 않고 거부합니다." /></p>
          <ul>
            <li><T en="Typos and broken links can be fixed right away, and the AI tells you afterwards." ko="오타나 깨진 링크는 바로 고치고, AI가 고친 뒤 알려 줍니다." /></li>
            <li><T en="Every change made through llmw is kept in an edit history you can review and undo." ko="llmw로 한 수정은 모두 이력으로 남아서 확인하고 되돌릴 수 있습니다." /></li>
            <li><T en={<>The files are plain Markdown, so an AI could still edit one directly. <code>llmw check</code> finds such edits, and <code>llmw save</code> stops until they are sorted out.</>} ko={<>파일은 평범한 마크다운이라 AI가 직접 고칠 수는 있습니다. <code>llmw check</code>가 그런 수정을 찾아내고, <code>llmw save</code>는 정리될 때까지 멈춥니다.</>} /></li>
          </ul>
        </div>
        <Term>
          <C>$</C> llmw set ADR-0001 superseded{'\n'}
          <R>refused: ADR-0001 is confirmed (a finished document).{'\n'}A status change needs the user's approval first.</R>{'\n'}
          Ask the user, then run again with their words in{'\n'}
          --approved "...". For a wording fix that keeps the{'\n'}
          meaning, use llmw fix.{'\n\n'}
          <C>$</C> llmw history ADR-0001{'\n'}
          1 2026-12-10 finish AI (status proposed→confirmed){'\n'}
          2 2026-12-11 wording AI [pending] — wording
        </Term>
      </div></Feat>

      <Feat id="viewer"><div className="in">
        <div className="two">
          <h2><T en="Read everything in your browser" ko="브라우저에서 한눈에 읽기" /></h2>
          <div>
            <p><T
              en={<><code>llmw serve --open</code> opens a viewer on your own computer. The first screen shows what is waiting for your judgment. Documents open with working links, a table of contents and the documents connected to them, and you can search or see how everything links together.</>}
              ko={<><code>llmw serve --open</code>을 실행하면 내 컴퓨터에서 뷰어가 열립니다. 첫 화면에는 사용자의 판단을 기다리는 것이 나옵니다. 문서는 링크, 목차, 연결된 문서와 함께 열리고, 검색하거나 전체 연결을 그래프로 볼 수 있습니다.</>} /></p>
            <p className="mute"><T
              en="The viewer is read-only on purpose. Writing goes through the AI and llmw, so indexes and history stay correct."
              ko="뷰어는 일부러 읽기 전용입니다. 쓰기는 AI와 llmw를 거쳐야 목록과 이력이 정확하게 유지됩니다." /></p>
            <p><T
              en={<>Documents can include screenshots and diagrams kept in the wiki folder (<code>llmw attach</code>), each with a short description for AI that cannot see images. Images from the internet are never loaded.</>}
              ko={<>문서에는 위키 폴더에 둔 스크린샷과 그림을 넣을 수 있습니다(<code>llmw attach</code>). 그림마다 짧은 설명을 붙여서, 그림을 못 보는 AI도 내용을 압니다. 인터넷 이미지는 불러오지 않습니다.</>} /></p>
            <p><T
              en={<>Make it look the way you like: pick a preset, light or dark, text size and spacing with the viewer's theme button, or with <code>llmw theme</code>.</>}
              ko={<>보기 좋게 바꿀 수도 있습니다. 뷰어의 테마 버튼이나 <code>llmw theme</code>으로 미리 만든 스타일, 라이트·다크, 글자 크기, 간격을 고릅니다.</>} /></p>
          </div>
        </div>
        <div className="pics">
          <figure style={{ margin: 0 }}>
            <Shot lazy name="home" alt={{ en: 'Viewer home: open questions, projects and recently changed documents', ko: '뷰어 첫 화면: 열린 질문, 프로젝트, 최근 바뀐 문서' }} />
            <figcaption className="cap"><T en="Home: what needs your judgment" ko="첫 화면: 판단할 것" /></figcaption>
          </figure>
          <figure style={{ margin: 0 }}>
            <Shot lazy name="doc" alt={{ en: 'A decision with reasons, rejected alternatives and when to revisit it', ko: '이유, 버린 대안, 다시 볼 조건이 있는 결정 문서' }} />
            <figcaption className="cap"><T en="A decision, with its reasons and rejected options" ko="이유와 버린 대안이 함께 있는 결정 문서" /></figcaption>
          </figure>
        </div>
      </div></Feat>

      <Feat id="tools"><div className="in two">
        <div>
          <h2><T en="Works with the AI tools you use" ko="쓰던 AI 도구에서 그대로" /></h2>
          <p><T
            en={<>Connect a project folder once with <code>llmw init</code>. It asks which AI tools you use and sets up the files each one needs. In Claude Code, Codex and Gemini CLI a session start hook hands over the summary every time; the other tools use the llmw skill or MCP. <code>llmw unlink</code> removes them again, and existing content in those files is left alone. The hooks work on macOS, Linux and Windows.</>}
            ko={<>프로젝트 폴더를 <code>llmw init</code>으로 한 번 연결합니다. 어떤 AI 도구를 쓰는지 물어본 뒤 도구마다 필요한 파일을 만듭니다. Claude Code, Codex, Gemini CLI에서는 세션 시작 훅이 매번 요약을 넘기고, 다른 도구는 llmw 스킬이나 MCP를 씁니다. <code>llmw unlink</code>로 다시 지울 수 있고, 파일에 원래 있던 내용은 건드리지 않습니다. 훅은 macOS, Linux, Windows에서 모두 동작합니다.</>} /></p>
        </div>
        <div className="tbl"><table>
          <thead><tr><th><T en="AI tool" ko="AI 도구" /></th><th><T en="How it gets the summary" ko="요약을 받는 방법" /></th></tr></thead>
          <tbody>
            <tr><td>Claude Code</td><td><T en="Session start hook, works right away" ko="세션 시작 훅, 바로 동작" /></td></tr>
            <tr><td>Codex (GPT)</td><td><T en={<>Session start hook. Trust it once in Codex with <code>/hooks</code></>} ko={<>세션 시작 훅. Codex에서 <code>/hooks</code>로 한 번 신뢰해 주세요</>} /></td></tr>
            <tr><td>Gemini CLI</td><td><T en="Session start hook, works right away" ko="세션 시작 훅, 바로 동작" /></td></tr>
            <tr><td>Cursor, VS Code, Grok Build</td><td><T en="The llmw skill, and the MCP server if you choose it" ko="llmw 스킬, 고르면 MCP 서버도" /></td></tr>
          </tbody>
        </table></div>
      </div></Feat>

      <Feat id="skills"><div className="in two">
        <div>
          <h2><T en="The right skill for each document" ko="문서마다 맞는 스킬" /></h2>
          <p><T
            en="Some documents are best handled with a particular skill of your AI tool, such as a design skill for screen specs. Register skills once per project under short names, tag documents with them, and the AI is reminded to load that skill before reading or changing the document. It only reminds; it never blocks."
            ko="어떤 문서는 AI 도구의 특정 스킬로 다루는 게 좋습니다. 화면 설계에는 디자인 스킬처럼요. 프로젝트마다 스킬을 짧은 이름으로 한 번 등록하고 문서에 그 이름을 달아 두면, AI가 그 문서를 읽거나 고치기 전에 해당 스킬을 쓰라고 알려 줍니다. 알려 주기만 하고 막지는 않습니다." /></p>
        </div>
        <Term>
          <C># projects/myapp/PROJECT.md</C>{'\n'}
          <Y>skill.ui</Y>: frontend-design{'\n'}
          <Y>skill.review</Y>: [code-review, security-review]{'\n\n'}
          <C># specs/SPEC-login.md</C>{'\n'}
          <Y>skill</Y>: ui
        </Term>
      </div></Feat>

      <Feat id="upgrade"><div className="in two">
        <div>
          <h2><T en="Stays current when llmw updates" ko="llmw를 업데이트해도 그대로 최신" /></h2>
          <p><T
            en={<>A new llmw can change the text it wrote into your project's <code>AGENTS.md</code> and its hooks. <code>llmw upgrade</code> brings them up to date, once in each linked project. It only replaces text llmw wrote itself: if you or an AI edited it, llmw leaves it alone and tells you.</>}
            ko={<>새 llmw는 프로젝트의 <code>AGENTS.md</code>에 써 둔 글과 훅을 바꿀 수 있습니다. 연결한 프로젝트마다 <code>llmw upgrade</code>를 한 번 실행하면 최신으로 맞춥니다. llmw가 직접 쓴 글만 바꾸고, 사용자나 AI가 고친 글은 그대로 두고 알려 줍니다.</>} /></p>
          <p className="mute"><T en={<><code>--dry-run</code> shows what would change first. Your other hooks and settings stay as they are.</>} ko={<><code>--dry-run</code>으로 무엇이 바뀔지 먼저 볼 수 있습니다. 사용자의 다른 훅과 설정은 그대로 둡니다.</>} /></p>
        </div>
        <Term>
          <C>$</C> llmw upgrade --dry-run{'\n'}
          {'  '}repo/AGENTS.md (llmw block): up to date{'\n'}
          {'  '}repo/.claude/settings.json: llmw hooks up to date{'\n'}
          {'  '}repo/.codex/hooks.json: llmw hooks up to date{'\n'}
          {'  '}repo/.gemini/settings.json: llmw hooks up to date{'\n'}
          <Y>~ wiki .claude/settings.json: llmw hooks are an old version,{'\n'}  would update (--dry-run)</Y>
        </Term>
      </div></Feat>

      <Feat id="next"><div className="in">
        <span className="soon"><T en="New in 0.1.0-beta.2" ko="0.1.0-beta.2 새 기능" /></span>
        <h2><T en="More ways to use your wiki" ko="위키를 쓰는 방법이 더 늘었습니다" /></h2>
        <p className="mute" style={{ maxWidth: 760 }}><T
          en={<>Added in the latest release. Everything that changed is on <a href="updates.html">Updates</a>.</>}
          ko={<>최신 릴리스에서 새로 들어왔습니다. 바뀐 점 전체는 <a href="updates.html">업데이트 소식</a>에 있습니다.</>} /></p>
        <div className="rows">
          {NEXT.map(([ten, tko, en, ko]) => (
            <div key={ten}>
              <h3><T en={ten} ko={tko} /></h3>
              <p><T en={en} ko={ko} /></p>
            </div>
          ))}
        </div>
      </div></Feat>

      <Feat id="lang" last><div className="in two">
        <div>
          <h2><T en="English and Korean" ko="영어와 한국어" /></h2>
          <p><T
            en={<>Help, messages and the viewer come in English and Korean, following your system language. Each wiki also has its own language for what llmw writes into it. More languages can be added by translators: <a href="translate.html">help translate</a>.</>}
            ko={<>도움말, 메시지, 뷰어가 영어와 한국어를 지원하고 시스템 언어를 따릅니다. 위키마다 llmw가 위키에 쓰는 글의 언어도 따로 정할 수 있습니다. 다른 언어는 번역으로 더할 수 있습니다: <a href="translate.html">번역 참여하기</a>.</>} /></p>
        </div>
        <div>
          <h3><T en="Ready to try it?" ko="써 보고 싶다면" /></h3>
          <p className="mute"><T en="The setup guide walks you through it in a few steps." ko="설치 안내를 따라 몇 단계면 됩니다." /></p>
          <a className="btn main" href="start.html"><T en="Get started" ko="시작하기" /></a>
        </div>
      </div></Feat>
    </>
  );
}

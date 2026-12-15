import { T, useLang } from '../i18n.jsx';
import { CopyTerm, Term, INSTALL_UNIX, INSTALL_WIN, INSTALL_GO, useOS, OSSwitch } from '../ui.jsx';
import { SAFETY } from '../safety.jsx';
import { REPO } from '../Layout.jsx';

const SIDE = [
  ['ask', 'Let your AI set it up', 'AI에게 맡기기'],
  ['install', '1. Install', '1. 설치'],
  ['connect', '2. Connect a project', '2. 프로젝트 연결'],
  ['talk', '3. Talk as usual', '3. 평소처럼 대화'],
  ['view', '4. Read your wiki', '4. 위키 읽기'],
  ['update', 'Updating llmw', 'llmw 업데이트'],
  ['words', 'What goes in the wiki', '위키에 남는 것'],
  ['commands', 'Commands', '명령 모음'],
  ['faq', 'Questions', '자주 묻는 질문'],
];

const REQUEST = {
  en: `Install llmw. On macOS or Linux run
  ${INSTALL_UNIX}
and on Windows (PowerShell)
  ${INSTALL_WIN}
Then read \`llmw guide\`.
Create my wiki with \`llmw init --wiki ~/llm-wiki\`, add this
project with \`llmw project add\`, then connect this folder
with \`llmw link\`. Ask me for the project name and which
AI tools I use before you start.`,
  ko: `llmw를 설치해 줘. macOS나 Linux에서는
  ${INSTALL_UNIX}
Windows(PowerShell)에서는
  ${INSTALL_WIN}
를 실행하면 돼. 그다음 \`llmw guide\`를 읽고,
\`llmw init --wiki ~/llm-wiki\`로 내 위키를 만든 뒤
\`llmw project add\`로 이 프로젝트를 추가하고 \`llmw link\`로
이 폴더를 연결해 줘. 시작하기 전에 프로젝트 이름과 내가 쓰는
AI 도구를 물어봐.`,
};

const SAY = [
  ['"Let\'s use email links for login, not passwords. Record that as a decision."', '"로그인은 비밀번호 말고 이메일 링크로 하자. 결정으로 기록해 줘."'],
  ['"Write the full spec for the settings screen in the wiki."', '"설정 화면 상세 설계를 위키에 전부 적어 줘."'],
  ['"We haven\'t decided the link expiry yet. Keep it as an open question."', '"링크 유효 시간은 아직 못 정했어. 열린 질문으로 남겨 둬."'],
  ['"Save the wiki."', '"위키 저장해 줘."'],
];

const KINDS = [
  ['Decision', '결정', 'ADR', 'What was decided, why, what was rejected, when to revisit', '무엇을 왜 정했는지, 무엇을 버렸는지, 언제 다시 볼지', 'proposed → confirmed → superseded'],
  ['Spec', '설계', 'SPEC', 'The current design in detail: screens, numbers, rules', '지금 설계의 상세: 화면, 수치, 규칙', 'draft → confirmed → deprecated'],
  ['Plan', '계획', 'PLAN', 'Work to be done and in what order', '할 일과 순서', 'draft → confirmed → deprecated'],
  ['Question', '질문', 'Q', 'Something not decided yet', '아직 정하지 못한 것', 'open → answered'],
  ['Session log', '세션 기록', 'LOG', 'A short summary of a work session', '작업 세션의 짧은 요약', ''],
];

const FOR_YOU = [
  ['llmw', 'A menu in the terminal: projects, linking, hooks, saves, language, viewer', '터미널 메뉴: 프로젝트, 연결, 훅, 저장 이력, 언어, 뷰어'],
  ['llmw serve --open', 'Open the viewer', '뷰어 열기'],
  ['llmw status', 'Drafts, open questions, fixes to acknowledge, unsaved changes', '초안, 열린 질문, 확인할 수정, 저장 안 된 변경'],
  ['llmw find <words>', 'Search the wiki', '위키 검색'],
  ['llmw history <ID>', 'See how a finished document was edited', '끝맺은 문서의 수정 이력 보기'],
  ['llmw ack <ID> all', 'Acknowledge wording fixes the AI made', 'AI가 한 표기 수정을 확인했다고 표시'],
  ['llmw log --saves', 'List past saves', '지난 저장 목록'],
  ['llmw restore <ID> --save N', 'Bring a document back as it was in save N', '문서를 N번째 저장 때로 되돌리기'],
  ['llmw upgrade', 'After updating llmw, bring a linked project up to date', 'llmw 업데이트 뒤 연결한 프로젝트를 최신으로 맞추기'],
];

const FOR_AI = [
  [['llmw guide'], 'A short usage guide written for AI', 'AI용 짧은 사용 안내'],
  [['llmw context'], 'The session start summary', '세션 시작 요약'],
  [['llmw note'], 'Quickly record a draft decision or question', '결정이나 질문 초안을 빠르게 기록'],
  [['llmw new', 'set', 'supersede', 'answer'], 'Create documents, change status, replace a decision, answer a question', '문서 만들기, 상태 바꾸기, 결정 대체, 질문에 답하기'],
  [['llmw fix', 'revert'], 'Fix wording with history, undo an edit', '이력을 남기며 표기 수정, 수정 되돌리기'],
  [['llmw save', 'diff'], 'Check and save the wiki, show what changed', '위키 검사 후 저장, 바뀐 내용 보기'],
  [['llmw check'], 'Find broken links, duplicate IDs and missing fields', '깨진 링크, 중복 ID, 빠진 항목 찾기'],
];

const FAQ = [
  ...SAFETY,
  ['Do I need to learn the commands?', '명령을 배워야 하나요?',
    <>No. The AI reads <code>llmw guide</code> and runs the commands. You decide; it records.</>,
    <>아니요. AI가 <code>llmw guide</code>를 읽고 명령을 실행합니다. 사용자는 정하고, AI는 기록합니다.</>],
  ['Does it work on Windows?', 'Windows에서도 되나요?',
    'Yes. llmw runs on macOS, Linux and Windows 10 and 11, in PowerShell, Command Prompt and Git Bash. Session start hooks work on Windows too.',
    '네. llmw는 macOS, Linux, Windows 10·11에서 동작하고, Windows에서는 PowerShell, 명령 프롬프트, Git Bash 모두 됩니다. 세션 시작 훅도 Windows에서 동작합니다.'],
  ['Can my team share one wiki on a server?', '팀이 서버에서 위키를 함께 쓸 수 있나요?',
    <>Not yet. A server edition for teams, installed on your own server, is planned as a separate product. It will be free to use, but its source code will not be published. Nothing changes for llmw itself: it stays open source under the MIT License and keeps the wiki on your computer. See <a href="server.html">Server</a>.</>,
    <>아직은 아닙니다. 팀이 자기 서버에 설치해 쓰는 서버 버전을 별도 제품으로 계획하고 있습니다. 무료로 쓸 수 있지만 소스 코드는 공개하지 않습니다. llmw 자체는 그대로입니다. MIT 오픈소스이고, 위키를 내 컴퓨터에 둡니다. <a href="server.html">서버 버전</a>을 보세요.</>],
];

function Table({ rows }) {
  return (
    <div className="tbl"><table><tbody>
      {rows.map(([cmds, en, ko]) => (
        <tr key={en}>
          <td>{[].concat(cmds).map((c, i) => <span key={c}>{i > 0 && ' · '}<code>{c}</code></span>)}</td>
          <td><T en={en} ko={ko} /></td>
        </tr>
      ))}
    </tbody></table></div>
  );
}

export default function Start() {
  const { lang } = useLang();
  const [os, setOS] = useOS();
  return (
    <>
      <div className="phead"><div className="in">
        <h1><T en="Get started" ko="시작하기" /></h1>
        <p className="lead"><T en="About ten minutes, once. After that you just talk with your AI as usual." ko="처음 한 번, 10분 정도면 됩니다. 그다음부터는 평소처럼 AI와 대화하면 됩니다." /></p>
      </div></div>

      <div className="in docs">
        <nav className="side" aria-label="On this page">
          <b><T en="On this page" ko="이 페이지" /></b>
          {SIDE.map(([id, en, ko]) => <a key={id} href={`#${id}`}><T en={en} ko={ko} /></a>)}
        </nav>

        <article className="doc">
          <h2 id="ask"><T en="Let your AI set it up" ko="AI에게 맡기기" /></h2>
          <p><T
            en="If you already use an AI tool that can run commands, such as Claude Code, Codex or Gemini CLI, the easiest way is to ask it. Open it in your project folder and paste this:"
            ko="Claude Code, Codex, Gemini CLI처럼 명령을 실행할 수 있는 AI 도구를 이미 쓰고 있다면, 그냥 맡기는 게 가장 쉽습니다. 프로젝트 폴더에서 도구를 열고 아래 글을 붙여 넣으세요." /></p>
          <CopyTerm label={<T en="Copy this request" ko="요청 글 복사" />}>{REQUEST[lang] ?? REQUEST.en}</CopyTerm>
          <p className="mute"><T en="Prefer to do it yourself? Follow the steps below." ko="직접 해 보고 싶다면 아래 단계를 따라 하세요." /></p>

          <h2 id="install"><T en="1. Install" ko="1. 설치" /></h2>
          <p><T
            en="llmw is a single program file for macOS, Linux and Windows. Open the Terminal app (PowerShell on Windows) and paste one line. It downloads the right file for your computer, checks it, and installs it for your user account only, with no administrator password."
            ko="llmw는 macOS, Linux, Windows용 프로그램 파일 하나입니다. 터미널 앱(Windows에서는 PowerShell)을 열고 한 줄을 붙여 넣으세요. 컴퓨터에 맞는 파일을 받아 확인한 뒤 내 사용자 계정에만 설치하고, 관리자 비밀번호는 필요 없습니다." /></p>
          <OSSwitch os={os} setOS={setOS} />
          <Term>{os.cmd}</Term>
          <p className="mute"><T
            en={<>If it says the install folder is not on your path yet, run the line it shows, then open a new terminal. On Windows, just open a new terminal. Check with <code>llmw --version</code>.</>}
            ko={<>설치 폴더가 아직 경로에 없다고 나오면 화면에 보이는 한 줄을 실행하고 터미널을 새로 여세요. Windows에서는 터미널만 새로 열면 됩니다. <code>llmw --version</code>으로 확인하세요.</>} /></p>
          <p className="mute small"><T
            en={<>Other ways: with Homebrew, <code>brew install jeongmisnu/tap/llmw</code>; download the file for your computer from the <a href={`${REPO}/releases`}>Releases page</a>; or, with Go 1.22 or later, <code>{INSTALL_GO}</code>.</>}
            ko={<>다른 방법: Homebrew라면 <code>brew install jeongmisnu/tap/llmw</code>, <a href={`${REPO}/releases`}>Releases 페이지</a>에서 내 컴퓨터용 파일 직접 받기, Go 1.22 이상이라면 <code>{INSTALL_GO}</code>.</>} /></p>

          <h2 id="connect"><T en="2. Connect a project folder" ko="2. 프로젝트 폴더 연결" /></h2>
          <p><T
            en={<>Go to the folder where you work with your AI and run <code>llmw init</code>. The first time, that is all: it makes your wiki too.</>}
            ko={<>AI와 함께 작업하는 폴더로 가서 <code>llmw init</code>을 실행합니다. 처음이라면 이것 하나로 끝납니다. 위키도 함께 만듭니다.</>} /></p>
          <Term>{'cd ~/projects/my-app\nllmw init'}</Term>
          <p><T
            en={<>It asks a few questions, and pressing Enter takes the default each time: where to keep the wiki (<code>~/llm-wiki</code>), the project name (the folder's name), and which AI tools you use. It shows every file it will write and asks before writing anything.</>}
            ko={<>몇 가지를 묻고, 매번 Enter를 누르면 기본값으로 갑니다. 위키를 둘 곳(<code>~/llm-wiki</code>), 프로젝트 이름(폴더 이름), 쓰는 AI 도구를 묻습니다. 쓸 파일을 모두 보여 주고, 쓰기 전에 한 번 더 묻습니다.</>} /></p>
          <p className="mute"><T
            en={<>The wiki is an ordinary folder of Markdown files, kept apart from your projects; one wiki holds many projects. For another project, run <code>llmw init</code> there and pick the wiki you already have. Using Codex? Run <code>/hooks</code> in Codex once and trust the llmw hook. To undo the connection, run <code>llmw unlink</code>.</>}
            ko={<>위키는 프로젝트와 따로 떨어진 평범한 마크다운 폴더이고, 위키 하나에 여러 프로젝트를 담습니다. 다른 프로젝트도 그 폴더에서 <code>llmw init</code>을 실행하고 이미 있는 위키를 고르면 됩니다. Codex를 쓴다면 Codex에서 <code>/hooks</code>를 한 번 실행해 llmw 훅을 신뢰해 주세요. 연결을 끊으려면 <code>llmw unlink</code>를 실행합니다.</>} /></p>

          <h2 id="talk"><T en="3. Talk as usual" ko="3. 평소처럼 대화하기" /></h2>
          <p><T
            en="That's the setup. From now on you plan and decide, and the AI records it with llmw. You don't need to learn the commands. Things you might say:"
            ko="설정은 끝났습니다. 이제 기획하고 판단하는 건 사용자, 기록은 AI가 llmw로 합니다. 명령을 외울 필요는 없습니다. 이렇게 말하면 됩니다." /></p>
          <ul>{SAY.map(([en, ko]) => <li key={en}><T en={en} ko={ko} /></li>)}</ul>
          <p><T en="When the next session starts, the AI already knows all of it." ko="다음 세션이 시작되면 AI는 이 내용을 이미 알고 있습니다." /></p>

          <h2 id="view"><T en="4. Read your wiki" ko="4. 위키 읽기" /></h2>
          <p><T
            en="Run this anywhere inside your wiki folder. Your browser opens the viewer, which runs only on your computer."
            ko="위키 폴더 안 어디서든 실행하세요. 브라우저에 뷰어가 열리고, 이 뷰어는 내 컴퓨터에서만 동작합니다." /></p>
          <Term>llmw serve --open</Term>

          <h2 id="update"><T en="Updating llmw" ko="llmw 업데이트" /></h2>
          <p><T
            en="Run the same install line again to get the latest version, then run llmw upgrade once in each project folder you connected. It updates the text and hooks llmw wrote there, and leaves anything you edited alone."
            ko="같은 설치 줄을 다시 실행하면 최신 버전이 설치됩니다. 그다음 연결한 프로젝트 폴더마다 llmw upgrade를 한 번 실행하세요. llmw가 써 둔 글과 훅을 최신으로 맞추고, 사용자가 고친 부분은 건드리지 않습니다." /></p>
          <Term>{os.cmd}{'\n'}cd ~/projects/my-app{'\n'}llmw upgrade</Term>

          <h2 id="words"><T en="What goes in the wiki" ko="위키에 남는 것" /></h2>
          <div className="tbl"><table>
            <thead><tr><th><T en="Kind" ko="종류" /></th><th><T en="What it is" ko="무엇인가" /></th><th><T en="Status" ko="상태" /></th></tr></thead>
            <tbody>
              {KINDS.map(([en, ko, id, den, dko, st]) => (
                <tr key={id}><td><T en={en} ko={ko} /> ({id})</td><td><T en={den} ko={dko} /></td><td>{st}</td></tr>
              ))}
            </tbody>
          </table></div>
          <p className="mute"><T
            en={<>Documents link to each other by ID, like <code>[[ADR-0001]]</code>. Confirmed, done, answered and superseded documents count as finished, and only change with your approval.</>}
            ko={<>문서끼리는 <code>[[ADR-0001]]</code>처럼 ID로 연결됩니다. confirmed, done, answered, superseded 상태의 문서는 끝맺은 문서로, 사용자 허락이 있어야만 바뀝니다.</>} /></p>

          <h2 id="commands"><T en="Commands" ko="명령 모음" /></h2>
          <p><T
            en={<>Your AI runs most of these. <code>llmw help</code> lists everything, and <code>llmw help &lt;command&gt;</code> explains one.</>}
            ko={<>대부분은 AI가 실행합니다. <code>llmw help</code>는 전체 목록을, <code>llmw help &lt;명령&gt;</code>은 명령 하나를 자세히 보여 줍니다.</>} /></p>
          <h3><T en="For you" ko="사용자가 쓸 만한 것" /></h3>
          <Table rows={FOR_YOU} />
          <h3><T en="Mostly for your AI" ko="주로 AI가 쓰는 것" /></h3>
          <Table rows={FOR_AI} />

          <h2 id="faq"><T en="Questions" ko="자주 묻는 질문" /></h2>
          {FAQ.map(([qen, qko, aen, ako]) => (
            <div key={qen}>
              <h3><T en={qen} ko={qko} /></h3>
              <p><T en={aen} ko={ako} /></p>
            </div>
          ))}
        </article>
      </div>
    </>
  );
}

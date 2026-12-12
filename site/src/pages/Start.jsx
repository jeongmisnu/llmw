import { T, useLang } from '../i18n.jsx';
import { CopyTerm, Term, INSTALL } from '../ui.jsx';

const SIDE = [
  ['ask', 'Let your AI set it up', 'AI에게 맡기기'],
  ['install', '1. Install', '1. 설치'],
  ['wiki', '2. Create your wiki', '2. 위키 만들기'],
  ['connect', '3. Connect a project', '3. 프로젝트 연결'],
  ['talk', '4. Talk as usual', '4. 평소처럼 대화'],
  ['view', '5. Read your wiki', '5. 위키 읽기'],
  ['update', 'Updating llmw', 'llmw 업데이트'],
  ['words', 'What goes in the wiki', '위키에 남는 것'],
  ['commands', 'Commands', '명령 모음'],
  ['faq', 'Questions', '자주 묻는 질문'],
];

const REQUEST = {
  en: `Install llmw with
  ${INSTALL}
(install Go first if it is missing). Read \`llmw guide\`.
Create my wiki with \`llmw init --wiki ~/my-wiki\`, add this
project with \`llmw project add\`, then connect this folder
with \`llmw link\`. Ask me for the project name and which
AI tools I use before you start.`,
  ko: `llmw를
  ${INSTALL}
로 설치해 줘 (Go가 없으면 먼저 설치). \`llmw guide\`를 읽고,
\`llmw init --wiki ~/my-wiki\`로 내 위키를 만든 뒤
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
  ['Is it free?', '무료인가요?', 'Yes. llmw is free and open source under the MIT License.', '네. llmw는 무료이며 MIT 라이선스의 오픈소스입니다.'],
  ['Are my plans uploaded anywhere?', '내 기획이 어딘가로 올라가나요?',
    'No. The wiki stays on your computer. llmw does not use git and never uploads anything. The viewer also runs only on your computer.',
    '아니요. 위키는 내 컴퓨터에만 있습니다. llmw는 git을 쓰지 않고 아무것도 올리지 않습니다. 뷰어도 내 컴퓨터에서만 동작합니다.'],
  ['Do I need to learn the commands?', '명령을 배워야 하나요?',
    <>No. The AI reads <code>llmw guide</code> and runs the commands. You decide; it records.</>,
    <>아니요. AI가 <code>llmw guide</code>를 읽고 명령을 실행합니다. 사용자는 정하고, AI는 기록합니다.</>],
  ['Does it work on Windows?', 'Windows에서도 되나요?',
    'Yes. llmw runs on macOS, Linux and Windows 10 and 11, in PowerShell, Command Prompt and Git Bash. Session start hooks work on Windows too.',
    '네. llmw는 macOS, Linux, Windows 10·11에서 동작하고, Windows에서는 PowerShell, 명령 프롬프트, Git Bash 모두 됩니다. 세션 시작 훅도 Windows에서 동작합니다.'],
  ['Can my team share one wiki on a server?', '팀이 서버에서 위키를 함께 쓸 수 있나요?',
    <>A self-hosted server edition is coming soon. Like GitLab's Enterprise Edition, it comes under a separate commercial license; llmw itself stays free and MIT licensed. See <a href="server.html">Server</a>.</>,
    <>자기 서버에 설치해 쓰는 서버 버전이 곧 공개됩니다. GitLab Enterprise Edition처럼 별도의 상용 라이선스로 제공하고, llmw 자체는 계속 무료·MIT입니다. <a href="server.html">서버 버전</a>을 보세요.</>],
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
          <p><T en="llmw runs on macOS, Linux and Windows and is installed with Go, a free programming tool." ko="llmw는 macOS, Linux, Windows에서 동작하고, 무료 개발 도구인 Go로 설치합니다." /></p>
          <ol>
            <li><T en={<>Install Go 1.22 or later from <a href="https://go.dev/dl/">go.dev/dl</a>, if you don't have it.</>} ko={<>Go가 없다면 <a href="https://go.dev/dl/">go.dev/dl</a>에서 1.22 이상을 설치합니다.</>} /></li>
            <li><T en="Open the Terminal app (PowerShell on Windows) and run:" ko="터미널 앱(Windows에서는 PowerShell)을 열고 다음을 실행합니다." /></li>
          </ol>
          <Term>{INSTALL}{'\n'}llmw --version</Term>
          <p className="mute"><T
            en={<>If the terminal says <code>command not found</code>, Go's install folder is not on your path yet. Run this, then open a new terminal:</>}
            ko={<>터미널에 <code>command not found</code>가 나오면 Go가 설치한 폴더가 아직 경로에 없는 것입니다. 아래를 실행하고 터미널을 새로 여세요.</>} /></p>
          <Term>{`echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc`}</Term>
          <p className="mute small"><T en={<>On Linux with bash, use <code>~/.bashrc</code> instead of <code>~/.zshrc</code>. On Windows, the Go installer already adds the folder to your path, so just open a new terminal.</>} ko={<>Linux에서 bash를 쓴다면 <code>~/.zshrc</code> 대신 <code>~/.bashrc</code>를 쓰세요. Windows에서는 Go 설치 프로그램이 이미 경로에 넣어 주므로 터미널만 새로 열면 됩니다.</>} /></p>

          <h2 id="wiki"><T en="2. Create your wiki" ko="2. 위키 만들기" /></h2>
          <p><T
            en="The wiki is an ordinary folder of Markdown files on your computer. Make it in a folder of its own, not inside a project. One wiki can hold many projects."
            ko="위키는 내 컴퓨터에 있는 평범한 마크다운 파일 폴더입니다. 프로젝트 폴더 안이 아니라 따로 떨어진 폴더에 만드세요. 위키 하나에 여러 프로젝트를 담을 수 있습니다." /></p>
          <Term>{'llmw init --wiki ~/my-wiki\ncd ~/my-wiki\nllmw save -m "new wiki"\nllmw project add myapp "My App"'}</Term>
          <p className="mute"><T
            en={<><code>myapp</code> is a short key for your project, and "My App" is its display name. Use your own.</>}
            ko={<><code>myapp</code>은 프로젝트를 가리키는 짧은 이름이고, "My App"은 화면에 보일 이름입니다. 원하는 이름으로 바꾸세요.</>} /></p>

          <h2 id="connect"><T en="3. Connect a project folder" ko="3. 프로젝트 폴더 연결" /></h2>
          <p><T
            en={<>Go to the folder where you work with your AI and run <code>llmw init</code>. It asks for the project key and which AI tools you use, then sets them up so they read your wiki's summary at every session start.</>}
            ko={<>AI와 함께 작업하는 폴더로 가서 <code>llmw init</code>을 실행합니다. 프로젝트 이름과 쓰는 AI 도구를 물어본 뒤, 세션이 시작될 때마다 위키 요약을 읽도록 설정합니다.</>} /></p>
          <Term>{'cd ~/projects/my-app\nllmw init'}</Term>
          <p className="mute"><T
            en={<>Using Codex? Run <code>/hooks</code> in Codex once and trust the llmw hook, or it won't run. To undo the connection, run <code>llmw unlink</code>.</>}
            ko={<>Codex를 쓴다면 Codex에서 <code>/hooks</code>를 한 번 실행해 llmw 훅을 신뢰해 주세요. 그래야 동작합니다. 연결을 끊으려면 <code>llmw unlink</code>를 실행합니다.</>} /></p>

          <h2 id="talk"><T en="4. Talk as usual" ko="4. 평소처럼 대화하기" /></h2>
          <p><T
            en="That's the setup. From now on you plan and decide, and the AI records it with llmw. You don't need to learn the commands. Things you might say:"
            ko="설정은 끝났습니다. 이제 기획하고 판단하는 건 사용자, 기록은 AI가 llmw로 합니다. 명령을 외울 필요는 없습니다. 이렇게 말하면 됩니다." /></p>
          <ul>{SAY.map(([en, ko]) => <li key={en}><T en={en} ko={ko} /></li>)}</ul>
          <p><T en="When the next session starts, the AI already knows all of it." ko="다음 세션이 시작되면 AI는 이 내용을 이미 알고 있습니다." /></p>

          <h2 id="view"><T en="5. Read your wiki" ko="5. 위키 읽기" /></h2>
          <p><T
            en="Run this anywhere inside your wiki folder. Your browser opens the viewer, which runs only on your computer."
            ko="위키 폴더 안 어디서든 실행하세요. 브라우저에 뷰어가 열리고, 이 뷰어는 내 컴퓨터에서만 동작합니다." /></p>
          <Term>llmw serve --open</Term>

          <h2 id="update"><T en="Updating llmw" ko="llmw 업데이트" /></h2>
          <p><T
            en="Install the latest version the same way, then run llmw upgrade once in each project folder you connected. It updates the text and hooks llmw wrote there, and leaves anything you edited alone."
            ko="같은 방법으로 최신 버전을 설치한 뒤, 연결한 프로젝트 폴더마다 llmw upgrade를 한 번 실행하세요. llmw가 써 둔 글과 훅을 최신으로 맞추고, 사용자가 고친 부분은 건드리지 않습니다." /></p>
          <Term>{INSTALL}{'\n'}cd ~/projects/my-app{'\n'}llmw upgrade</Term>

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

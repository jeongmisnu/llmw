import { SAFETY } from './safety.jsx';

// Questions for the FAQ page, in groups. Each question has an id, so an answer can be shared
// as a link (faq.html#<id>). Keep ids stable once published: people link to them.
// An entry is [id, question en, question ko, answer en, answer ko].
const [aiModel, upload, aiSees, free, secrets] = SAFETY;

export const FAQ_GROUPS = [
  {
    id: 'basics', en: 'What llmw is', ko: 'llmw는 무엇인가',
    items: [
      ['what', 'What is llmw?', 'llmw는 무엇인가요?',
        'A small program that keeps your plans and decisions in a Markdown wiki on your computer. Your AI tool records them with llmw as you work, and at the start of every session llmw hands the AI a short summary, so it does not ask again about what you already settled.',
        '기획과 결정을 내 컴퓨터의 마크다운 위키에 남기는 작은 프로그램입니다. 작업하면서 AI 도구가 llmw로 기록하고, 세션을 시작할 때마다 llmw가 짧은 요약을 AI에게 넘겨서, 이미 정한 것을 다시 묻지 않게 합니다.'],
      ['ai-model', ...aiModel],
      ['subscription', 'Do I need a Claude, GPT or Gemini subscription?', 'Claude, GPT, Gemini 구독이 필요한가요?',
        'No. llmw is free and does not need any AI plan of its own. Use the AI tool you already have, with whatever model and plan it runs on. You pay for that tool as you do now; llmw adds nothing to the bill.',
        '아니요. llmw는 무료이고, llmw를 위한 AI 요금제는 따로 필요 없습니다. 이미 쓰는 AI 도구를 그 도구의 모델과 요금제 그대로 쓰면 됩니다. 그 도구 요금은 지금처럼 내고, llmw 때문에 늘어나는 비용은 없습니다.'],
      ['learn-commands', 'Do I need to learn the commands?', '명령을 배워야 하나요?',
        <>No. The AI reads <code>llmw guide</code> and runs the commands. You decide; it records.</>,
        <>아니요. AI가 <code>llmw guide</code>를 읽고 명령을 실행합니다. 사용자는 정하고, AI는 기록합니다.</>],
    ],
  },
  {
    id: 'tools', en: 'AI tools and models', ko: 'AI 도구와 모델',
    items: [
      ['which-tools', 'Which AI tools does it work with?', '어떤 AI 도구에서 쓸 수 있나요?',
        <>In Claude Code, Codex and Gemini CLI, a session start hook hands the AI the summary every time. Cursor, VS Code and Grok Build get the llmw skill, and the MCP server if you choose it, and use the wiki when the task calls for it. Any other AI tool that can run commands can use llmw by reading <code>AGENTS.md</code>. Chat apps in a browser, such as claude.ai or ChatGPT, cannot reach a wiki on your computer.</>,
        <>Claude Code, Codex, Gemini CLI에서는 세션 시작 훅이 매번 요약을 넘깁니다. Cursor, VS Code, Grok Build는 llmw 스킬과, 고르면 MCP 서버를 받아 일이 필요로 할 때 위키를 씁니다. 명령을 실행할 수 있는 다른 AI 도구도 <code>AGENTS.md</code>를 읽고 llmw를 쓸 수 있습니다. claude.ai나 ChatGPT 같은 브라우저 채팅은 내 컴퓨터의 위키에 닿지 못합니다.</>],
      ['local-model', 'Can I use it with a local model?', '로컬 모델과 함께 쓸 수 있나요?',
        <>Yes. llmw does not care which model your AI tool runs on. Codex can run on a model served by Ollama, LM Studio or vLLM, and chat apps such as LM Studio, Goose or Continue can use the wiki through <code>llmw mcp</code>. With a model on your own computer or server, what the AI reads stays there.</>,
        <>네. llmw는 AI 도구가 어떤 모델로 돌아가는지 상관하지 않습니다. Codex는 Ollama, LM Studio, vLLM으로 띄운 모델로 돌릴 수 있고, LM Studio, Goose, Continue 같은 채팅 앱은 <code>llmw mcp</code>로 위키를 씁니다. 내 컴퓨터나 서버의 모델을 쓰면 AI가 읽은 내용도 거기에 머뭅니다.</>],
    ],
  },
  {
    id: 'privacy', en: 'Privacy and data', ko: '개인정보와 데이터',
    items: [
      ['upload', ...upload],
      ['ai-sees', ...aiSees],
      ['secrets', ...secrets],
    ],
  },
  {
    id: 'how', en: 'How it behaves', ko: '어떻게 동작하나',
    items: [
      ['last-session', 'Does the AI remember the last session?', 'AI가 지난 세션을 기억하나요?',
        'It knows what was recorded, not the whole conversation. The session start summary lists confirmed decisions, rejected options, open questions and next steps from the wiki. Anything nobody wrote down is not in it, so ask your AI to record decisions as you make them.',
        '기록된 것을 알 뿐, 대화 전체를 기억하지는 않습니다. 세션 시작 요약에는 위키의 확정 결정, 버린 대안, 열린 질문, 다음 할 일이 들어갑니다. 아무도 적지 않은 것은 들어가지 않으니, 정할 때마다 AI에게 기록해 달라고 하세요.'],
      ['savings', 'How many tokens does it save?', '토큰을 얼마나 아끼나요?',
        <>Measured in the author's environment, on the author's own projects: session start context went from about 3,250 to 1,540 tokens, and understanding a design went from about 20k tokens of narrative docs to about 1.8k with the wiki. These are measurements from those projects, not a guarantee for every project. To check yours, run <code>llmw savings</code>: it replays the same questions on your wiki with grep and file reads and with llmw, and estimates the difference without calling any LLM.</>,
        <>작성자 환경, 곧 작성자의 프로젝트에서 잰 값입니다. 세션 시작 맥락이 약 3,250 → 1,540 토큰으로, 설계를 파악하는 데 드는 양이 서술형 문서 약 20k → 위키 약 1.8k 토큰으로 줄었습니다. 모든 프로젝트에 보장되는 값이 아니라 그 프로젝트에서 측정한 값입니다. 직접 확인하려면 <code>llmw savings</code>를 실행하세요. 같은 질문을 내 위키에서 grep·파일 읽기와 llmw로 재현해 줄어드는 토큰을 추정하며, LLM은 호출하지 않습니다.</>],
      ['finished', 'Can the AI change a confirmed decision?', 'AI가 확정된 결정을 바꿀 수 있나요?',
        <>Not through llmw without your approval: llmw refuses to change the meaning or status of a finished document unless the AI passes your own words. The files are plain Markdown, so an AI could edit one directly; <code>llmw check</code> finds such edits and <code>llmw save</code> stops until they are sorted out. Every change made through llmw is kept in a history you can undo.</>,
        <>사용자 허락 없이는 llmw로 바꿀 수 없습니다. AI가 사용자의 말을 그대로 넘기지 않으면 llmw는 끝맺은 문서의 내용이나 상태를 바꾸지 않고 거부합니다. 파일은 평범한 마크다운이라 AI가 직접 고칠 수는 있지만, <code>llmw check</code>가 그런 수정을 찾아내고 <code>llmw save</code>는 정리될 때까지 멈춥니다. llmw로 한 수정은 모두 이력에 남아 되돌릴 수 있습니다.</>],
      ['several-ai', 'Can several AI tools use the same wiki at once?', '여러 AI 도구가 같은 위키를 동시에 써도 되나요?',
        'Yes. Commands that write take turns through a lock, so numbers never clash and no change is lost, and readers never see half a document.',
        '네. 쓰는 명령은 잠금으로 차례를 지켜서 번호가 겹치거나 변경이 사라지지 않고, 읽는 쪽이 반쪽 문서를 보는 일도 없습니다.'],
      ['git', 'Do I need git?', 'git이 필요한가요?',
        <>No. llmw keeps its own save history in the wiki folder (<code>llmw save</code>, <code>diff</code>, <code>restore</code>). If you kept a wiki in git before, <code>llmw import-git</code> copies its history in once, and only reads git.</>,
        <>아니요. llmw가 위키 폴더 안에 자체 저장 이력을 둡니다(<code>llmw save</code>, <code>diff</code>, <code>restore</code>). 전에 위키를 git으로 관리했다면 <code>llmw import-git</code>이 그 이력을 한 번 옮기고, git은 읽기만 합니다.</>],
    ],
  },
  {
    id: 'setup', en: 'Install and setup', ko: '설치와 설정',
    items: [
      ['windows', 'Does it work on Windows?', 'Windows에서도 되나요?',
        'Yes. llmw runs on macOS, Linux and Windows 10 and 11, in PowerShell, Command Prompt and Git Bash. Session start hooks work on Windows too.',
        '네. llmw는 macOS, Linux, Windows 10·11에서 동작하고, Windows에서는 PowerShell, 명령 프롬프트, Git Bash 모두 됩니다. 세션 시작 훅도 Windows에서 동작합니다.'],
      ['update', 'How do I update llmw?', 'llmw는 어떻게 업데이트하나요?',
        <>Run the install line again (or <code>brew upgrade llmw</code>), then run <code>llmw upgrade</code> once in each connected project folder and once in your wiki folder. It updates only text llmw wrote, never text you edited. What changed in each version is on <a href="updates.html">Updates</a>.</>,
        <>설치 줄을 다시 실행(또는 <code>brew upgrade llmw</code>)한 뒤, 연결한 프로젝트 폴더마다, 그리고 위키 폴더에서 한 번 <code>llmw upgrade</code>를 실행하세요. llmw가 쓴 글만 새로 바꾸고, 사용자가 고친 글은 건드리지 않습니다. 버전마다 바뀐 점은 <a href="updates.html">업데이트 소식</a>에 있습니다.</>],
      ['existing-docs', 'I already have docs. Do I start from zero?', '이미 문서가 있는데 처음부터 다시 써야 하나요?',
        <>No. <code>llmw import</code> turns an existing docs folder, a Markdown file or a Notion export into wiki documents. It shows a plan first, writes only when you apply it, keeps every line of the originals and only reads them.</>,
        <>아니요. <code>llmw import</code>로 지금 있는 문서 폴더, 마크다운 파일, Notion 내보내기를 위키 문서로 옮깁니다. 먼저 계획을 보여 주고, 적용할 때만 쓰며, 원본의 모든 줄을 옮기고 원본은 읽기만 합니다.</>],
    ],
  },
  {
    id: 'cost', en: 'Cost, license and teams', ko: '비용, 라이선스, 팀',
    items: [
      ['free', ...free],
      ['team-server', 'Can my team share one wiki on a server?', '팀이 서버에서 위키를 함께 쓸 수 있나요?',
        <>Not yet. A server edition for teams, installed on your own server, is planned as a separate product. It will be free to use, but its source code will not be published. Nothing changes for llmw itself: it stays open source under the MIT License and keeps the wiki on your computer. See <a href="server.html">Server</a>.</>,
        <>아직은 아닙니다. 팀이 자기 서버에 설치해 쓰는 서버 버전을 별도 제품으로 계획하고 있습니다. 무료로 쓸 수 있지만 소스 코드는 공개하지 않습니다. llmw 자체는 그대로입니다. MIT 오픈소스이고, 위키를 내 컴퓨터에 둡니다. <a href="server.html">서버 버전</a>을 보세요.</>],
    ],
  },
];

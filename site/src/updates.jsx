// Release news for the Updates page and the notice bar.
// To announce a release: add an entry at the top. Leave `date` empty while it is on its way,
// and fill it in (YYYY-MM-DD) once the release is published.
export const UPDATES = [
  {
    version: '0.1.0-beta.2',
    date: '2026-12-14',
    summary: {
      en: 'Easier to install and set up, finds more with fewer tokens, and safer to update and to use from several AI tools at once.',
      ko: '설치와 연결이 쉬워졌고, 더 적은 토큰으로 더 잘 찾고, 업데이트와 여러 AI 도구 동시 사용이 더 안전해졌습니다.',
    },
    added: [
      ['One-line install for macOS, Linux and Windows, and Homebrew.', 'macOS·Linux·Windows 한 줄 설치, 그리고 Homebrew.'],
      [<><code>llmw init</code> sets everything up in one run, from no wiki to connected AI tools. Cursor, VS Code and Grok Build join the supported tools.</>, <><code>llmw init</code> 한 번으로 위키가 없는 상태에서 AI 도구 연결까지 끝납니다. 지원 도구에 Cursor, VS Code, Grok Build가 더해졌습니다.</>],
      ['An llmw skill for AI tools that read skills, and an llmw plugin for Claude Code and Codex.', '스킬을 읽는 AI 도구를 위한 llmw 스킬, 그리고 Claude Code와 Codex용 llmw 플러그인.'],
      [<>Apps that run local models can use the wiki through <code>llmw mcp</code>.</>, <>로컬 모델을 쓰는 앱이 <code>llmw mcp</code>로 위키를 쓸 수 있습니다.</>],
      [<><code>llmw import</code> brings in the docs you already have, including Notion exports. It shows a plan before writing anything.</>, <><code>llmw import</code>로 이미 쓰던 문서와 Notion 내보내기를 가져옵니다. 쓰기 전에 계획을 먼저 보여 줍니다.</>],
      [<><code>llmw savings</code> estimates how many tokens the wiki saves on your own projects.</>, <><code>llmw savings</code>로 내 프로젝트에서 위키가 아끼는 토큰을 어림합니다.</>],
      ['Better search: it looks inside documents, groups results per document, and a search dictionary lets other words find the same lines. The session start summary is shorter.', '더 나은 검색: 문서 본문까지 찾고, 문서별로 묶어 보여 주며, 검색 사전으로 다른 말로도 같은 내용을 찾습니다. 세션 시작 요약도 더 짧아졌습니다.'],
      ['Several AI tools can write to the same wiki at the same time without breaking files.', '여러 AI 도구가 같은 위키에 동시에 써도 파일이 깨지지 않습니다.'],
      ['Safer updates: the wiki records its file format, and every release is tested with wikis made by earlier ones.', '더 안전한 업데이트: 위키가 자기 파일 형식을 적어 두고, 릴리스마다 이전 릴리스로 만든 위키로 시험합니다.'],
    ],
    fixed: [
      ['A # in a title or summary, such as “PR #6”, no longer cuts off the rest.', '제목이나 요약에 “PR #6”처럼 #이 있으면 뒤가 잘리던 문제를 고쳤습니다.'],
      ['The viewer now answers only to your own computer, so a web page cannot read your wiki through it.', '뷰어가 이제 내 컴퓨터에서 온 요청에만 답해서, 웹 페이지가 뷰어로 위키를 읽을 수 없습니다.'],
      ['Through MCP, a model can no longer run setup commands.', 'MCP로는 모델이 설정 명령을 실행할 수 없게 했습니다.'],
      ['Several smaller fixes to saving, search and linking.', '저장, 검색, 연결에서 작은 문제 여러 개를 고쳤습니다.'],
    ],
    steps: [
      ['Run the install line again (or download the new file).', '설치 줄을 다시 실행합니다 (또는 새 파일을 받습니다).'],
      [<>In each connected project folder, and once in your wiki folder, run <code>llmw upgrade</code>. Text you edited is left alone.</>, <>연결한 프로젝트 폴더마다, 그리고 위키 폴더에서 한 번 <code>llmw upgrade</code>를 실행합니다. 사용자가 고친 글은 그대로 둡니다.</>],
      [<>Run <code>llmw check</code> in your wiki and follow what it shows.</>, <>위키에서 <code>llmw check</code>를 실행하고 안내를 따릅니다.</>],
    ],
  },
  {
    version: '0.1.0-beta.1',
    date: '2026-12-12',
    summary: {
      en: 'The first beta: a plain Markdown wiki on your computer that gives your AI a short summary of your plans at every session start.',
      ko: '첫 베타입니다. 내 컴퓨터의 마크다운 위키에 기획을 남기고, 세션을 시작할 때마다 그 요약을 AI에게 넘깁니다.',
    },
    added: [
      ['Saves and history without git. Nothing leaves your computer.', 'git 없이 저장하고 이력을 남깁니다. 아무것도 내 컴퓨터 밖으로 나가지 않습니다.'],
      ['Session start summary for Claude Code, Codex and Gemini CLI, on macOS, Linux and Windows.', 'Claude Code, Codex, Gemini CLI에서 세션 시작 요약. macOS, Linux, Windows 모두.'],
      ['Reminders that keep plans in the wiki instead of AI memory.', '기획을 AI 메모리 대신 위키에 남기도록 알려 주는 기능.'],
      ['Images in documents, a viewer in your browser with themes, and a menu when you type llmw alone.', '문서 속 이미지, 테마를 고를 수 있는 브라우저 뷰어, llmw만 입력하면 나오는 메뉴.'],
      ['English and Korean.', '영어와 한국어.'],
    ],
  },
];

export const LATEST = UPDATES[0];

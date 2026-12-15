// Short answers to the questions users ask most about privacy, cost and safety.
// Shown near the top of the home page and in the Get started FAQ.
export const SAFETY = [
  ['Does llmw use AI?', 'llmw가 AI를 쓰나요?',
    'No. llmw never calls any AI model. It is a small program on your computer that reads and writes Markdown files. The AI tool you already use (Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build, or any tool that can run commands) runs llmw with that tool\'s own model. The tools named on this site are the ones llmw sets up automatically, not models you need to sign up or pay for.',
    '아니요. llmw는 어떤 AI 모델도 부르지 않습니다. 내 컴퓨터에서 마크다운 파일을 읽고 쓰는 작은 프로그램입니다. 이미 쓰는 AI 도구(Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build, 또는 명령을 실행할 수 있는 어떤 도구든)가 그 도구의 모델로 llmw를 실행합니다. 이 사이트에 나오는 도구 이름은 llmw가 자동으로 설정해 주는 대상이지, 따로 가입하거나 결제해야 하는 모델 목록이 아닙니다.'],
  ['Does llmw itself upload my wiki?', 'llmw가 위키를 직접 올리나요?',
    <>No. llmw keeps the wiki and its history in a folder on your computer. It does not use git, does not save to GitHub and sends nothing to any server, and the viewer runs on your own computer. The only time llmw itself goes online is when you press “Check for new version” in the viewer settings: it reads the latest version number from GitHub and sends nothing from your wiki. <b>Your AI tool does read the wiki, though: see the next question.</b></>,
    <>아니요. llmw는 위키와 그 이력을 내 컴퓨터의 폴더에 둡니다. git을 쓰지 않고, GitHub에 저장하지 않으며, 어떤 서버로도 보내지 않고, 뷰어도 내 컴퓨터에서 동작합니다. llmw가 스스로 인터넷에 접속하는 때는 뷰어 설정에서 “새 버전 확인”을 누를 때 하나뿐이고, 이때도 GitHub에서 최신 버전 정보만 읽을 뿐 위키 내용은 보내지 않습니다. <b>다만 AI 도구는 위키를 읽습니다. 다음 질문을 보세요.</b></>],
  ['Then what does my AI service see?', '그럼 AI 서비스는 무엇을 보나요?',
    <>The AI tool you use, such as Claude Code, Codex or Gemini CLI, reads the wiki. At every session start it gets llmw's summary (confirmed decisions, open questions and so on), and during the session it opens the documents it needs. Whatever the AI reads is sent to that AI service and handled under its data policy, the same as any other file you work on with it. At work, use an AI tool your company has approved, such as a business plan. Where outside AI services are not allowed, you can use an AI tool that runs on a model hosted on your company's own servers, so the wiki is read only by that model. Whether that meets your company's rules is for your company to decide.</>,
    <>Claude Code, Codex, Gemini CLI처럼 사용자가 쓰는 AI 도구가 위키를 읽습니다. 세션을 시작할 때마다 llmw의 요약(확정 결정, 열린 질문 등)을 받고, 세션 중에는 필요한 문서를 엽니다. AI가 읽은 내용은 그 AI 서비스로 가고, 그 서비스의 데이터 정책을 따릅니다. 그 AI로 작업하는 다른 파일과 똑같습니다. 회사에서는 회사가 승인한 AI 도구(예: 기업용 요금제)를 쓰세요. 외부 AI 서비스를 쓸 수 없는 곳이라면 사내 서버에 띄운 모델로 동작하는 AI 도구를 쓸 수 있고, 그러면 위키는 그 모델만 읽습니다. 그 방식이 회사 규정에 맞는지는 회사가 판단할 일입니다.</>],
  ['Is it free? Can my company use it?', '무료인가요? 회사에서도 쓸 수 있나요?',
    'Yes. llmw is free and open source under the MIT License, for individuals and companies, for personal and commercial work.',
    '네. llmw는 MIT 라이선스의 무료 오픈소스라서 개인도 회사도, 개인 작업에도 상업 작업에도 쓸 수 있습니다.'],
  ['What should I keep out of the wiki?', '위키에 적으면 안 되는 것은?',
    'Secrets: passwords, API keys, tokens and similar values. Your AI reads the wiki, so keep secrets where you already keep them and write down only their names or where to find them.',
    '비밀 값입니다. 비밀번호, API 키, 토큰 같은 값은 적지 마세요. AI가 위키를 읽기 때문에, 비밀 값은 원래 보관하던 곳에 두고 위키에는 이름이나 보관 위치만 적으세요.'],
];

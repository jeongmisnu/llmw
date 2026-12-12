// Short answers to the questions users ask most about privacy, cost and safety.
// Shown near the top of the home page and in the Get started FAQ.
export const SAFETY = [
  ['Does llmw use AI?', 'llmw가 AI를 쓰나요?',
    'No. llmw never calls any AI. It is a small program on your computer that reads and writes Markdown files.',
    '아니요. llmw는 어떤 AI도 부르지 않습니다. 내 컴퓨터에서 마크다운 파일을 읽고 쓰는 작은 프로그램입니다.'],
  ['Does llmw send my wiki anywhere?', 'llmw가 내 위키를 어딘가로 보내나요?',
    <>No. The wiki and its history stay in a folder on your computer. llmw does not use git, does not save to GitHub and sends nothing to any server. The viewer runs on your own computer too. The only time llmw goes online is when you press “Check for new version” in the viewer settings: it reads the latest version number from GitHub and sends nothing from your wiki.</>,
    <>아니요. 위키와 그 이력은 내 컴퓨터의 폴더에만 있습니다. llmw는 git을 쓰지 않고, GitHub에 저장하지 않으며, 어떤 서버로도 보내지 않습니다. 뷰어도 내 컴퓨터에서만 동작합니다. llmw가 인터넷에 접속하는 때는 뷰어 설정에서 “새 버전 확인”을 누를 때 하나뿐이고, 이때도 GitHub에서 최신 버전 정보만 읽어 올 뿐 위키 내용은 보내지 않습니다.</>],
  ['Then who reads my wiki?', '그럼 위키는 누가 읽나요?',
    <>The AI tool you chose, such as Claude Code, Codex or Gemini CLI. Only what that AI reads goes to that AI service, under that service's data policy, the same as any other file you work on with it. At work, use an AI tool your company has approved, such as a business plan. Where outside AI services are not allowed, use an AI tool running on a model hosted on your company's own servers; then nothing leaves the company.</>,
    <>사용자가 고른 AI 도구(Claude Code, Codex, Gemini CLI 등)가 읽습니다. 그 AI 서비스로 넘어가는 건 AI가 읽은 부분뿐이고, 그 서비스의 데이터 정책을 따릅니다. 그 AI로 작업하는 다른 파일과 똑같습니다. 회사에서는 회사가 승인한 AI 도구(예: 기업용 요금제)를 쓰세요. 외부 AI 서비스를 쓸 수 없는 곳이라면 사내 서버에 띄운 모델로 동작하는 AI 도구와 함께 쓰면 회사 밖으로 나가는 것이 없습니다.</>],
  ['Is it free? Can my company use it?', '무료인가요? 회사에서도 쓸 수 있나요?',
    <>Yes. llmw is free and open source under the MIT License, for individuals and companies, for personal and commercial work. The upcoming <a href="server.html">server edition</a> (enterprise edition) will be free too; only its source code will not be published.</>,
    <>네. llmw는 MIT 라이선스의 무료 오픈소스라서 개인도 회사도, 개인 작업에도 상업 작업에도 쓸 수 있습니다. 공개 예정인 <a href="server.html">서버 버전</a>(엔터프라이즈 에디션)도 무료이고, 소스 코드만 공개하지 않습니다.</>],
  ['What should I keep out of the wiki?', '위키에 적으면 안 되는 것은?',
    'Secrets: passwords, API keys, tokens and similar values. Your AI reads the wiki, so keep secrets where you already keep them and write down only their names or where to find them.',
    '비밀 값입니다. 비밀번호, API 키, 토큰 같은 값은 적지 마세요. AI가 위키를 읽기 때문에, 비밀 값은 원래 보관하던 곳에 두고 위키에는 이름이나 보관 위치만 적으세요.'],
];

## 기획 위키 (llmw)
이 저장소의 기획·결정 기억은 llm-wiki 프로젝트 `{{key}}`에 있다 (`.llmw-link`).
- 이 저장소의 기획은 큰 결정부터 세세한 상세(설계·수치·목록·계획·질문)까지 `docs/`나 대화 메모가 아니라 위키에 쓴다
- 작업 전 `llmw context` 출력을 읽는다 (세션 시작 훅이 이미 넣었으면 생략). 확정 결정은 다시 설계하지 않는다
- 끝맺은 문서(confirmed·done·answered·superseded)의 내용·상태 변경은 사람 허락 먼저
- 결정·설계·계획·질문·세션 요약을 남길 때: `llmw guide`를 한 번 읽고 llmw 명령으로 쓴 뒤 `llmw save` (위키 폴더 안에만 기록한다. git·원격을 쓰지 않고 이 저장소도 건드리지 않는다)
- 위키는 사용자 컴퓨터에만 있다. 위키 내용을 GitHub 등 어디에도 올리거나 복사하지 않는다. 이 컴퓨터에 위키가 없으면(클라우드 세션) 사용자에게 위키 폴더 연결을 요청한다
- `llmw`가 없으면 위키 폴더의 `cli/bin/llmw` (찾기: `find / -maxdepth 4 -name llm-wiki -type d 2>/dev/null`)

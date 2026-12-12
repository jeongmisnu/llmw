## 기획 위키 (llmw)
이 저장소의 기획·결정 기억은 llm-wiki 프로젝트 `{{key}}`에 있다 (`.llmw-link`).
- 작업 전 `llmw context` 출력을 읽는다 (세션 시작 훅이 이미 넣었으면 생략). 확정 결정은 다시 설계하지 않는다
- 끝맺은 문서(confirmed·done·answered·superseded)의 내용·상태 변경은 사람 허락 먼저
- 결정·질문·세션 요약을 남길 때: `llmw guide`를 한 번 읽고 llmw 명령으로 쓴 뒤 `llmw sync`
- `llmw`가 없으면 위키 클론의 `cli/bin/llmw` (찾기: `find / -maxdepth 4 -name llm-wiki -type d 2>/dev/null`)

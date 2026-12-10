# 위키 진입 파일 (모든 AI 공통)

여러 프로젝트의 기획·결정을 ID로 이은 공유 기억이다. 사람은 결정하고, AI는 기억을 이어받아 구현하고 기록한다. 목표는 적은 토큰으로 맥락을 잡고, 확정된 결정을 다시 설계하지 않는 것이다.

## 시작
1. `llmw context -p <키>` 출력 하나로 맥락을 잡는다 (키 목록: `llmw project list`, 공용만이면 `-p` 없이)
2. 더 필요하면 `llmw find <말>` → `llmw show <ID>` (TL;DR만). 폴더를 통째로 읽지 않는다. `sessions/`, `archive/`는 사용자가 이력을 물을 때만
3. 쓰기 전에 `llmw guide`를 한 번 읽는다 (명령·규칙 요약)
- `llmw`가 PATH에 없으면 이 폴더의 `cli/bin/llmw`

## 지킬 것
- `confirmed` 문서는 다시 설계하지 않는다. 새 제안이 충돌하면 ID를 들어 사람에게 먼저 묻는다. ADR의 `## 다시 볼 조건`이 생겼을 때만 재논의를 제안한다
- 끝맺은 문서(confirmed·done·answered·superseded)의 내용·상태 변경은 사람 허락 먼저 (`--approved "원문"`). 표기 수정은 `llmw fix`로 고친 뒤 알린다
- 문서 파일과 머리말은 손으로 만들거나 고치지 않고 llmw로 쓴다. 끝나면 `llmw sync`

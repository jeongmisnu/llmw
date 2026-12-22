# llmw 사용법 (AI용 요약)
위키 = 사용자의 기획을 AI가 이어받는 기억. 사용자는 결정, AI는 기록. 큰 결정부터 세세한 상세까지 모든 기획을 위키에 쓴다 (ADR·SPEC·PLAN·Q). 코드 저장소 `docs/`나 대화 메모에 상세를 남기지 않는다. 문서 파일과 머리말은 손으로 만들거나 고치지 않고 llmw로 한다.
범위: `-p <키>` (없으면 `.llmw-link`·현재 폴더로 정함, 그 밖은 common). ID: 같은 범위 `ADR-0003`, 다른 범위 `myapp:ADR-0003`, 공용 `common:ADR-0003`.

## 읽기 (적게 읽는다)
- `llmw context` 세션 시작 맥락. 훅이 이미 넣었으면 다시 부르지 않는다
- `llmw find <말>` ID·제목·요약 검색 → `llmw show <ID>` 머리말+TL;DR (`--full`은 필요할 때만). 사전: `llmw guide dict`
- `llmw ls` 범위 INDEX · `llmw status` 손볼 것 · `llmw log [<ID>]` 결정 이력·대체 계보 · 폴더를 통째로 읽지 않는다
- `(skill: X)`가 붙은 문서(머리말 `skill: <ID>`, ID는 PROJECT.md에 `skill.<ID>`로 등록): 자세히 읽거나 고치기 전에 스킬 X를 불러온다. ID 목록은 `llmw skill`

## 쓰기
```
llmw new adr "결정 한 문장" --summary "한 줄" --body - <<'EOF'
## 결정
...
EOF
```
- AI 메모리 대신 빠른 기록: `llmw note "제목" "본문"` → 초안 ADR (`--q`·`--log`), 후보 `llmw keep`
- 종류: `adr` `q` `log` (번호 자동), `spec|plan <이름> "제목"`. 섹션 목록: `llmw guide <종류>`
- `llmw set <ID> confirmed` 사용자가 정했을 때만. `llmw set <ID> summary="..." decided_by+=ADR-0010` 머리말 키=값, 목록에 더하기
- `llmw supersede <옛ADR> <새ADR> --approved "사용자 말"` · `llmw answer <Q> <ADR>`
- `llmw fix <ID> "옛 글" "새 글" --note 이유` 본문 일부 바꾸기 (옛 글은 문서에 정확히 한 번)
- `llmw save`는 위키를 저장한다: check→INDEX→바뀐 문서를 `.llmw/saves`에 기록. 위키를 git으로 커밋·푸시하거나 어디에도 올리지 않는다. 코드 저장소는 건드리지 않는다. 오류(깨진 링크·필수 필드·이력 없는 변경)면 멈춘다. 작성 규칙 경고(`llmw check`)는 멈추지 않지만 고친다
- 범위 옮기기: `mv` 말고 허락 후 `llmw move <ID> --to <키> --approved "원문"`
- 합친 뒤 중복 ID면 `llmw renumber <ID> [--refs 새 번호를 뜻한 문서]`

## 끝맺은 문서 (confirmed·done·answered·superseded)
- 뜻·상태 변경: 사용자가 자기 터미널에서 `llmw allow <ID>`로 허락한 뒤 `--approved "허락 원문"`. 없으면 거부 (코드 4)
- 표기 수정(오탈자·깨진 링크·서식): `llmw fix`로 고친 뒤 사용자에게 알린다. 사용자가 확인하면 `llmw ack <ID> all`
- 이력 `llmw history <ID>`, 되돌리기 `llmw revert <ID> <번호>`

## 스레드 끝
정한 것 → `new adr` (사용자가 확정하면 `set confirmed`) · 설계·수치·목록 → `new spec` · 일정·순서 → `new plan` · 남은 질문 → `new q` · 세션 요약 → `new log` · `llmw save`

작성 규칙: `llmw guide rules`

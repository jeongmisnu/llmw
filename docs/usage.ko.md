# llmw 쓰기

[English](usage.md) | **한국어**

## 빠른 시작

**1. 코드 저장소에서 `llmw init`을 실행하세요.** 처음에는 이것만 하면 됩니다.

```sh
cd ~/code/myapp
llmw init
```

몇 가지를 묻고, 매번 Enter면 기본값으로 갑니다: 위키를 만들 곳(`~/llm-wiki`), 프로젝트(폴더 이름), 쓰는 AI 도구(Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build 중 이 컴퓨터에서 찾은 것), 그 도구들이 MCP(`llmw mcp`)로도 위키를 쓸지. 그다음 쓸 파일을 모두 보여 주고, 쓰기 전에 묻습니다. 끝나면 위키, 프로젝트, 도구마다 연결된 것, 다음에 할 일을 요약해 보여 줍니다.

저장소에는 `.llmw-link`, `AGENTS.md`의 `llmw` 블록, 필요하면 `CLAUDE.md` / `GEMINI.md` 포인터, 세션 시작 훅, [스킬 알림 훅](documents.ko.md#문서별-스킬), [메모리 알림 훅](ai-tools.ko.md#기획을-ai-메모리-대신-위키에), [llmw 스킬](ai-tools.ko.md#llmw-스킬과-플러그인)(`SKILL.md`), MCP를 고르면 도구별 프로젝트 설정의 `llmw` 서버(`.mcp.json`, `.codex/config.toml`, `.gemini/settings.json`, `.cursor/mcp.json`, `.vscode/mcp.json`, `.grok/config.toml`)를 만듭니다. 파일의 기존 내용은 건드리지 않고, 홈 폴더의 설정은 바꾸지 않으며, `llmw unlink`로 모두 되돌릴 수 있습니다.

**2. 저장소나 위키를 더 늘릴 때.** 저장소마다 `llmw init`을 실행하고 프로젝트를 번호로 고르거나 새 키를 넣으세요. 묻지 않고 하려면 (스크립트·AI용):

```sh
llmw link myapp --agents claude,cursor --mcp
llmw init --wiki ~/my-wiki                  # 다른 곳에 위키만 따로 만들기
llmw project add myapp "My App"
```

메뉴가 편하면 터미널에서 `llmw`만 치세요. 방향키와 Enter로 프로젝트 보기·만들기, 이 폴더 연결·끊기, AI 도구별 훅 켜기·끄기, `llmw upgrade`, 저장 기록 보기, 화면 언어 고르기, 뷰어 열기를 할 수 있습니다. 메뉴는 기획 문서를 고치지 않습니다. 터미널이 아닌 곳(AI 도구, 파이프)에서는 예전처럼 도움말을 찍습니다.

**3. 평소에 사용자는 말로 정하고, 명령은 AI가 실행합니다.** 보통 세션은 이렇게 흘러갑니다.

```sh
llmw context                          # 훅이 자동으로 실행
llmw find "로그인"                     # ID·제목·요약과 본문 줄 검색
llmw show ADR-0007                    # 머리말 + 요약 섹션
llmw new adr "CLI는 Go로 만든다" --summary "한 줄" --body - <<'EOF'
## 결정
...
EOF
llmw set ADR-0011 confirmed           # 사용자가 정한 뒤에만
llmw save                             # 위키 저장: check → index → 기록 (git 없음, 이 컴퓨터에만)
```

**연습용 위키로 둘러보기.** 실제로 쓰기 전에 둘러보고 싶으면 임시 폴더에 버릴 위키를 만드세요. 다 본 뒤 폴더를 지우면 됩니다.

```sh
llmw init --wiki /tmp/llmw-try
llmw --wiki /tmp/llmw-try project add demo "데모"
llmw serve --wiki /tmp/llmw-try --open
```

### llmw가 위키를 찾는 순서

처음 찾은 것을 씁니다 (`llmw where`로 확인).

1. `--wiki <경로>` 또는 환경 변수 `LLMW_ROOT`
2. 현재 폴더나 상위 폴더의 `.llmw/` (위키 루트)
3. 상위 폴더의 `.llmw-link` (연결된 코드 저장소)
4. `~/.config/llmw/config`의 기본 경로
5. 연결된 저장소 옆, 홈 폴더, `~/mnt`(클라우드 세션에서 사용자 컴퓨터의 연결된 폴더가 보이는 곳)에 있는 `llm-wiki` 폴더

---

## 언어와 색

**언어:** 도움말, 메시지, 오류, 웹 뷰어는 **영어**(기본)와 **한국어**를 지원합니다. `--lang ko`, `LLMW_LANG=ko`, 또는 `~/.config/llmw/config`의 `lang: ko` 줄로 고르고, 없으면 시스템 로캘을 따릅니다 (`LANG=ko_KR.UTF-8` → 한국어, Windows는 Windows 표시 언어). 자세히는 `llmw help lang`.

**색:** 터미널에서는 색과 정렬된 목록으로 보여 줍니다. `--no-color`나 `NO_COLOR=1`이면 색을 끕니다. 파이프로 읽는 출력(AI 도구가 `llmw`를 부르는 방식)은 늘 색 없이 예전 그대로입니다.

위키마다 자기 언어(`.llmw/config`의 `lang:`)도 있습니다. llmw가 위키에 쓰는 글과 AI가 읽는 것(템플릿, `INDEX.md`, 수정 이력, `llmw guide`, `llmw context`)이 이 언어를 따릅니다. `llmw init --wiki`는 그때의 출력 언어로 위키를 만듭니다. 다른 언어를 더하려면 [TRANSLATING.ko.md](../TRANSLATING.ko.md)를 보세요.

---

## 위키 구조

```
my-wiki/
├── AGENTS.md          # AI 진입 파일 (CLAUDE.md / GEMINI.md는 @AGENTS.md 한 줄)
├── INDEX.md           # 공용 문서 목록 (자동 생성)
├── glossary.md        # 용어는 이름 하나만
├── decisions/         # ADR-NNNN  결정 (proposed → confirmed → superseded)
├── specs/             # SPEC-<이름>  현재 설계
├── plans/             # PLAN-<이름>  작업 계획
├── questions/         # Q-NNNN  열린 질문
├── sessions/          # LOG-YYYYMMDD-NN  세션 요약
├── history/           # 끝맺은 문서의 수정 이력
├── archive/           # 보관한 문서
├── assets/            # 문서가 쓰는 이미지 (<ID>-<이름>.png)
└── projects/
    ├── _template/
    └── <키>/          # 위와 같은 폴더 + PROJECT.md, INDEX.md (프로젝트별)
```

**ID.** 같은 범위 안에서는 `ADR-0003`, 다른 범위는 `<키>:ADR-0003`, 공용은 `common:ADR-0003`으로 씁니다. 문서끼리는 `[[ID]]`로 잇습니다.

**문서 상태.**

| 종류 | 상태 |
| --- | --- |
| ADR | `proposed` → `confirmed` → `superseded` |
| SPEC, PLAN | `draft` → `confirmed` → `deprecated` |
| Q | `open` → `answered` |

---

## 명령 모음

`llmw help`는 사용자용 명령 목록이고, `llmw help <명령>`(또는 `llmw <명령> --help`)은 명령 하나의 옵션과 예를 설명합니다. AI는 더 짧은 `llmw guide`를 읽습니다. `-p <키>`로 프로젝트 범위를, `--wiki <경로>`로 위키를 고릅니다.

**시작과 파악**

| 명령 | 하는 일 |
| --- | --- |
| `llmw guide [adr\|q\|spec\|plan\|log\|rules]` | AI용 짧은 사용법(약 700토큰), 종류별 섹션, 작성 규칙 |
| `llmw mcp [--read-only]` | 로컬 모델 앱용 MCP 서버 ([자세히](ai-tools.ko.md#셸이-없는-앱-llmw-mcp)) |
| `llmw context [--budget N] [--full] [--json]` | 토큰 예산(기본 1,500) 안의 세션 시작 맥락: 확정 결정, 버린 대안, 열린 질문, 다음 할 일 |
| `llmw where` | 찾은 위키 루트와 프로젝트 키, 그 근거 |
| `llmw status` | 초안, 열린 질문, 경고, 확인 대기 표기 수정, 저장 안 된 변경 |

**읽기**

| 명령 | 하는 일 |
| --- | --- |
| `llmw find <말>` | 지금 프로젝트와 공용에서 ID·제목·요약과 본문 줄 검색 (`--all`: 모든 프로젝트) |
| `llmw show <ID> [--full]` | 머리말과 첫 섹션 (`--full`은 전체) |
| `llmw ls` | 현재 범위의 INDEX |
| `llmw log [<ID>]` | 결정 이력. ID를 주면 대체 계보, 수정 이력, 관련 세션 |
| `llmw path <ID>` | 문서 파일 경로 |
| `llmw skill [<ID>...]` | 범위에 등록된 스킬, 또는 문서의 스킬 (아래) |
| `llmw memory` | AI 메모리로 보는 파일과 메모리·위키 경계 ([아래](ai-tools.ko.md#기획을-ai-메모리-대신-위키에)) |
| `llmw savings [--docs <폴더>]` | 내 위키에서 llmw가 AI가 읽는 토큰을 얼마나 줄이는지 추정 (같은 질문을 grep·파일 읽기와 llmw로 재현, LLM 안 씀) |

**쓰기**

| 명령 | 하는 일 |
| --- | --- |
| `llmw new adr\|q\|log "제목"` / `new spec\|plan <이름> "제목"` | 번호를 자동으로 붙여 문서 만들기 |
| `llmw note "제목" ["본문"] [--q\|--log]` | 빠른 기록: 제목과 본문으로 초안 결정(또는 질문, 세션 기록) 만들기 |
| `llmw set <ID> [상태] [키=값] [키+=ID]` | 상태나 머리말 바꾸기 |
| `llmw supersede <옛> <새>` | 옛 결정을 새 결정으로 대체 |
| `llmw answer <Q> <ADR>` | 질문에 답한 결정 연결 |
| `llmw fix <ID> "옛 글" "새 글" --note 이유` | 본문 일부 바꾸기 + 이력 |
| `llmw attach <ID> <파일> --alt "..."` | 문서에 이미지 넣기 (`assets/`에 복사) |
| `llmw history <ID>` / `revert <ID> <번호>` / `ack <ID> all` | 수정 이력 보기, 되돌리기, 확인 |
| `llmw renumber <ID> [--refs ...]` | 합친 뒤 생긴 중복 번호 해결 |
| `llmw move <ID> --to <키> --approved "..."` | 문서를 다른 프로젝트·common으로 옮기기 (참조·이력도 고침. 파일을 `mv`하지 않기) |
| `llmw project add <키> "이름"` | 프로젝트 추가 |

**검사와 반영**

| 명령 | 하는 일 |
| --- | --- |
| `llmw check [--strict]` | 깨진 링크, 중복 ID, 필수 필드 누락, 작성 규칙 경고 (파일은 안 바꿈) |
| `llmw index` | 모든 `INDEX.md` 다시 만들기 |
| `llmw save [-m 메시지]` | 위키 저장: check → index → 바뀐 문서를 `.llmw/saves/`에 기록 (git 없음, 아무것도 올리지 않음, 코드 저장소는 건드리지 않음). 오류가 있으면 멈춤 |
| `llmw diff [<ID>] [--save N]` | 마지막 저장 뒤(또는 저장 N에서) 바뀐 줄 |
| `llmw restore <ID\|경로> [--save N]` | 문서를 어느 저장 때 상태로 되돌리기 |
| `llmw log --saves` | 저장 목록 (최근 것부터) |
| `llmw import <폴더\|zip>` | 이미 쓰던 Markdown 문서(README, `docs/`, 노션 내보내기)를 위키로 가져오기: 미리보기 뒤 `--apply` |
| `llmw import-git` | 한 번만: git으로 관리하던 위키 이력을 저장 기록으로 옮기기 |

**연결**

| 명령 | 하는 일 |
| --- | --- |
| `llmw init` | 코드 저장소를 묻기 방식으로 연결. `init --wiki [경로]`는 새 위키, `init --hooks`는 위키 저장소 자체의 훅 |
| `llmw link <키> --agents claude,gpt,gemini,cursor,vscode,grok [--mcp]` | 묻지 않는 `init` |
| `llmw unlink` | `link` 되돌리기 |
| `llmw upgrade [--dry-run] [--show]` | llmw 업데이트 뒤 `AGENTS.md`의 `llmw` 안내(누가 손댔으면 그대로 두고 알림)와 llmw 훅을 새로 쓰기 ([llmw 업데이트](install.ko.md#llmw-업데이트)) |
| `llmw serve [--open]` | 읽기 전용 웹 뷰어 (아래) |
| `llmw theme [<프리셋>] [--mode 모드] [--set 키=값]` | 뷰어 테마 보기·바꾸기 (사용자 설정에 저장) |

알아 둘 종료 코드: `4`는 끝맺은 문서가 사용자의 허락 없이 바뀌려 해서 거부했다는 뜻입니다.

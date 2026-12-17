# llmw

[English](README.md) | **한국어**

AI 코딩 도구에게 기획과 결정의 기억을 주는 작은 CLI입니다.
**사용자는 기획하고 판단하고, AI는 구현하고 기록합니다.** `llmw`는 그 기록을 사용자 컴퓨터의 평문 마크다운 위키에 두고, 세션을 시작할 때마다 몇백 토큰짜리 요약으로 AI에게 넘깁니다.

**llmw는 어떤 AI 모델도 호출하지 않습니다.** 마크다운 파일을 읽고 쓰는 로컬 프로그램입니다. 이미 쓰고 있는 AI 도구(Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build, 또는 명령을 실행할 수 있는 어떤 도구든)가 그 도구의 모델로 llmw를 실행합니다.

> **기획은 사용자 컴퓨터에만 남습니다.** llmw는 git을 쓰지 않고, 위키를 어디에도 올리지 않습니다. [git 없이 저장하고 이력 관리하기](docs/documents.ko.md#git-없이-저장하고-이력-관리하기)를 보세요.
>
> **베타입니다** (0.1.0-beta.x). 다듬어지지 않은 곳이 있습니다. 도움말, 메시지, 웹 뷰어는 영어와 한국어를 지원합니다 ([언어와 색](docs/usage.ko.md#언어와-색)).

## 왜 만들었나

이제 구현은 AI가 우리 대부분보다 잘합니다. AI에게 부족한 것은 **기억**입니다. 세션마다 처음부터 시작하니 이미 정한 것을 다시 묻고, 결정된 것을 다시 설계하고, 함께 만드는 동안 "자꾸 잊어버린다"는 느낌을 줍니다.

`llmw`는 그 빈틈을 채웁니다.

| 원칙 | 뜻 |
| --- | --- |
| 큰 것부터 세세한 것까지 | 결정뿐 아니라 상세(설계·수치·목록·계획·질문)도 코드 저장소 `docs/`가 아니라 위키에 씁니다. 결정만 있는 위키는 AI가 세션마다 상세를 다시 찾게 만듭니다. |
| 규칙보다 이유 | 무엇을 *왜* 정했고, 무엇을 *왜 버렸는지* 남깁니다. AI는 엄격한 하네스 대신 추론으로 따릅니다. |
| 금지보다 다시 볼 조건 | 결정마다 언제 다시 볼지 적습니다. 그때까지는 따르고, 상황이 바뀌면 근거를 들어 사용자에게 묻습니다. |
| 강제보다 주입 | 도구는 AI에게 기억을 넣어 줄 뿐 막지 않습니다. 유일한 강제는 [끝맺은 문서 안전장치](docs/documents.ko.md#끝맺은-문서-안전장치)입니다. |
| 사용자는 결정, AI는 기록 | 판단은 사용자가 하고, 기록은 AI가 `llmw`로 합니다. |
| 적은 토큰 | 문서는 AI가 적은 토큰으로 읽도록 씁니다. 세션은 폴더를 통째로 읽지 않고 `llmw context` 출력 하나로 시작합니다. |

작성자 환경, 곧 작성자의 프로젝트에서 잰 값입니다: 세션 시작 맥락이 약 3,250 → 1,540 토큰으로, 설계를 파악하는 데 드는 양이 서술형 문서 약 20k → 위키 약 1.8k 토큰으로 줄었습니다. 모든 프로젝트에 보장되는 값이 아니라 그 프로젝트에서 측정한 값이고, 같은 시나리오를 내 위키에서 돌리면 내 환경의 값을 얻습니다. 직접 확인하려면 `llmw savings`를 실행하세요. 같은 질문을 내 위키에서 grep·파일 읽기와 llmw로 재현해 줄어드는 토큰을 추정하며, LLM은 호출하지 않습니다.

---

## 어떻게 동작하나

```
사용자: "Y 말고 X로 하자, Z 때문에"
   │
   ▼
AI가 기록 ── llmw new adr ... ── llmw save ──►  내 위키 (내 컴퓨터)
                                                 decisions / specs / plans / questions
                                                        │
              ┌─────────────────────────────────────────┤
              ▼                                         ▼
다음 세션: 훅이 `llmw context` 실행             사용자: `llmw serve` (읽기 전용 뷰어)
   │
   ▼
AI는 약 1,500토큰 요약으로 시작: 확정 결정, 버린 대안, 열린 질문, 다음 할 일
```

1. 사용자가 논의하고 정합니다. AI는 결정(ADR), 질문(Q), 설계(SPEC), 계획(PLAN), 세션 기록(LOG)을 `llmw`로 남깁니다.
2. `llmw save`가 링크와 ID를 검사하고, INDEX를 다시 만든 뒤 위키 자체 저장 기록에 남깁니다 (git 없음, 아무것도 올리지 않음. [git 없이 저장하고 이력 관리하기](docs/documents.ko.md#git-없이-저장하고-이력-관리하기) 참고). 코드 저장소는 `llmw`가 커밋하거나 푸시하지 않습니다. `llmw init`은 그 저장소에 연결 파일(`.llmw-link`, `AGENTS.md`의 블록, AI 도구 진입 파일과 세션 훅 설정)만 쓰고, 커밋은 원할 때 직접 합니다.
3. 다음 세션은 연결된 어느 코드 저장소에서든 `llmw context`로 시작하므로, AI는 이미 무엇이 정해졌고 무엇을 다시 하면 안 되는지 압니다.
4. 사용자는 읽기 전용 웹 뷰어로 전체를 둘러봅니다.

위키 하나가 여러 프로젝트를 담습니다. 루트에는 공용 문서가, 프로젝트마다 같은 구조의 폴더가 있습니다.

---

## 설치

macOS와 Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex
```

또는 `brew install jeongmisnu/tap/llmw`. 다른 설치 방법(빌드 파일 내려받기, `go install`, 소스에서 빌드), 업데이트, Windows 안내는 [llmw 설치와 업데이트](docs/install.ko.md)에 있습니다.

---

## 빠른 시작

코드 저장소에서:

```sh
cd ~/code/myapp
llmw init
```

몇 가지를 묻고(Enter면 기본값), 쓸 파일을 모두 보여 준 뒤 쓰기 전에 묻습니다. 그다음부터는 주로 대화만 하면 되고, 명령은 AI가 실행합니다:

```sh
llmw context                          # 세션 시작 때 저절로 실행됨
llmw find "login"                     # 위키 검색
llmw new adr "Use Go for the CLI"     # 결정 기록
llmw save                             # 위키 저장 (이 컴퓨터 밖으로 나가지 않음)
```

위키는 `llmw serve --open`으로 브라우저에서 봅니다. 먼저 써 보려면 버려도 되는 위키를 만드세요: `llmw init --wiki /tmp/llmw-try`.

---

## 문서

| 문서 | 내용 |
| --- | --- |
| [llmw 설치와 업데이트](docs/install.ko.md) | 모든 설치 방법, 업데이트, 버전 호환, Windows |
| [llmw 쓰기](docs/usage.ko.md) | 빠른 시작 전체, 위키를 찾는 순서, 언어, 위키 구조, 명령 모음 |
| [브라우저로 위키 보기](docs/viewer.ko.md) | 읽기 전용 뷰어와 테마 |
| [훅](docs/hooks.ko.md) | llmw가 AI 도구에 더하는 것, 동작 확인, 지우기 |
| [AI 도구](docs/ai-tools.ko.md) | 로컬 LLM, `llmw mcp`, llmw 스킬과 플러그인, 기획을 AI 메모리 대신 위키에 |
| [문서](docs/documents.ko.md) | 끝맺은 문서 안전장치, 저장과 이력, 이미지, 문서별 스킬, 작성 규칙 |

`llmw help`는 모든 명령을, `llmw help <명령>`은 명령 하나를 설명합니다.

---

## 앞으로 할 일

- 로컬 LLM: 더 많은 에이전트 도구 (예: `llmw link --agents opencode`). 지금 되는 방법은 [로컬 LLM과 함께 쓰기](docs/ai-tools.ko.md#로컬-llm과-함께-쓰기)
- Windows의 winget으로 설치: 릴리스마다 manifest를 이미 만들어 둡니다

---

## 기여

이슈와 PR을 환영합니다. 특히 각자의 AI 도구와 위키에서 써 본 경험을 알려 주세요. 이슈는 [버그 신고나 기능 요청 양식](https://github.com/jeongmisnu/llmw/issues/new/choose)으로 남겨 주시고, 큰 변경은 PR 전에 이슈로 먼저 맞춰 주세요. 이슈는 공개되므로 위키 문서나 기획 내용은 붙여 넣지 마세요. `main`에는 늘 마지막 릴리스의 코드가 있습니다. PR은 다음 릴리스를 모으는 `develop` 브랜치로 보내 주세요. 변경을 보내기 전에 `go vet ./... && go test ./...`를 돌려 주세요. 번역도 환영합니다. 고치는 법과 새 언어를 더하는 법은 [TRANSLATING.ko.md](TRANSLATING.ko.md)에 있습니다. `llmw`는 Go 표준 라이브러리만 씁니다. 이 원칙은 지켜 주세요.

## 라이선스

[MIT](LICENSE)

# llmw

[English](README.md) | **한국어**

AI 코딩 도구에게 기획과 결정의 기억을 주는 작은 CLI입니다.
**사용자는 기획하고 판단하고, AI는 구현하고 기록합니다.** `llmw`는 그 기록을 사용자 컴퓨터의 평문 마크다운 위키에 두고, 세션을 시작할 때마다 몇백 토큰짜리 요약으로 AI에게 넘깁니다.

**llmw는 어떤 AI 모델도 호출하지 않습니다.** 마크다운 파일을 읽고 쓰는 로컬 프로그램입니다. 이미 쓰고 있는 AI 도구(Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build, 또는 명령을 실행할 수 있는 어떤 도구든)가 그 도구의 모델로 llmw를 실행합니다. 이 README에 나오는 도구 이름은 llmw가 위키 요약이나 스킬을 자동으로 넣어 주도록 설정하는 대상이지, 따로 가입하거나 결제해야 하는 모델 목록이 아닙니다.

> **기획은 사용자 컴퓨터에만 남습니다.** llmw는 git을 쓰지 않고, 위키를 GitHub나 어떤 원격에도 올리지 않습니다. 저장과 이력은 llmw가 직접 맡습니다 (`llmw save`, `llmw diff`, `llmw restore`). [git 없이 저장하고 이력 관리하기](#git-없이-저장하고-이력-관리하기)와 [개인정보·비용·안전](#개인정보비용안전)을 보세요.
>
> **0.1.0-beta.1 이전 버전을 썼다면:** 그때의 `llmw sync`는 `git pull`과 `git push`를 실행해서, 원격이 있는 위키는 그 원격에 올라갔습니다. 이제 그러지 않습니다. `llmw sync`는 없어졌고 `llmw save`는 이 컴퓨터 밖으로 나가지 않습니다. 위키에 원격이 있는지 확인하고(`git -C <위키> remote -v`), 원하지 않았다면 원격이나 원격 사본을 정리한 뒤, `llmw import-git`을 한 번 실행해 이력을 옮기세요.

> **베타입니다** (0.1.0-beta.x). 만든 사용자가 매일 쓰는 상태 그대로, 다른 사용자의 반응을 듣고 고쳐 나가려고 일찍 공개했습니다. 다듬어지지 않은 곳이 있습니다. 무엇을 호환되게 지키는지는 [llmw 업데이트](#llmw-업데이트)에 있습니다.
> **언어:** 도움말, 메시지, 오류, 웹 뷰어는 **영어**(기본)와 **한국어**를 지원합니다. `--lang ko`, `LLMW_LANG=ko`, 또는 `~/.config/llmw/config`의 `lang: ko` 줄로 고르고, 없으면 시스템 로캘을 따릅니다 (`LANG=ko_KR.UTF-8` → 한국어, Windows는 Windows 표시 언어). 자세히는 `llmw help lang`.
> **색:** 터미널에서는 색과 정렬된 목록으로 보여 줍니다. `--no-color`나 `NO_COLOR=1`이면 색을 끕니다. 파이프로 읽는 출력(AI 도구가 `llmw`를 부르는 방식)은 늘 색 없이 예전 그대로입니다.
> 위키마다 자기 언어(`.llmw/config`의 `lang:`)도 있습니다. llmw가 위키에 쓰는 글과 AI가 읽는 것(템플릿, `INDEX.md`, 수정 이력, `llmw guide`, `llmw context`)이 이 언어를 따릅니다. `llmw init --wiki`는 그때의 출력 언어로 위키를 만듭니다. 다른 언어를 더하려면 [TRANSLATING.ko.md](TRANSLATING.ko.md)를 보세요.

---

## 목차

- [개인정보·비용·안전](#개인정보비용안전)
- [왜 만들었나](#왜-만들었나)
- [어떻게 동작하나](#어떻게-동작하나)
- [설치](#설치)
- [빠른 시작](#빠른-시작)
- [위키 구조](#위키-구조)
- [명령 모음](#명령-모음)
- [브라우저로 위키 보기](#브라우저로-위키-보기)
- [문서에 이미지 넣기](#문서에-이미지-넣기)
- [훅](#훅)
- [로컬 LLM과 함께 쓰기](#로컬-llm과-함께-쓰기)
- [llmw 스킬과 플러그인](#llmw-스킬과-플러그인)
- [문서별 스킬](#문서별-스킬)
- [기획을 AI 메모리 대신 위키에](#기획을-ai-메모리-대신-위키에)
- [대화 중 저장할 것 모으기](#대화-중-저장할-것-모으기)
- [끝맺은 문서 안전장치](#끝맺은-문서-안전장치)
- [git 없이 저장하고 이력 관리하기](#git-없이-저장하고-이력-관리하기)
- [작성 규칙](#작성-규칙)
- [앞으로 할 일](#앞으로-할-일)
- [기여](#기여)
- [라이선스](#라이선스)

---

## 개인정보·비용·안전

사용자들이 가장 많이 묻는 것에 짧게 답합니다.

**llmw가 AI를 쓰나요?**
아니요. llmw는 어떤 AI 모델도 부르지 않습니다. 내 컴퓨터의 마크다운 파일을 읽고 쓰는 로컬 프로그램입니다. AI 도구가 그 도구의 모델로 llmw를 실행합니다.

**llmw가 위키를 직접 올리나요?**
아니요. 위키와 그 이력은 내 컴퓨터의 위키 폴더에만 있습니다. llmw는 git을 쓰지 않고, GitHub에 저장하지 않으며, 어떤 서버로도 보내지 않습니다. 뷰어(`llmw serve`)도 내 컴퓨터에서 동작합니다. llmw가 스스로 인터넷에 접속하는 때는 뷰어 설정에서 "새 버전 확인"을 누를 때 하나뿐이고, 이때도 GitHub에서 최신 버전 정보만 읽을 뿐 위키 내용은 보내지 않습니다. **다만 AI 도구는 위키를 읽습니다. 다음 질문을 보세요.**

**그럼 AI 서비스는 무엇을 보나요?**
사용자가 쓰는 AI 도구(Claude Code, Codex, Gemini CLI 등)가 위키를 읽습니다. 세션을 시작할 때마다 llmw의 요약을 받고, 세션 중에는 필요한 문서를 엽니다. AI가 읽은 내용은 그 AI 서비스로 가고, 그 서비스의 데이터 정책을 따릅니다. 그 AI로 작업하는 다른 파일과 똑같습니다.
- 회사에서는 회사가 승인한 AI 도구(예: AI 서비스의 기업용 요금제)를 쓰세요.
- 외부 AI 서비스를 쓸 수 없는 곳이라면 사내 서버에 띄운 모델로 동작하는 AI 도구를 쓸 수 있고, 그러면 위키는 그 모델만 읽습니다. 그 방식이 회사 규정에 맞는지는 회사가 판단할 일입니다.

**무료인가요? 회사에서도 쓸 수 있나요?**
네. llmw는 MIT 라이선스의 무료 오픈소스라서 개인과 회사 누구나, 개인 작업과 상업 작업 모두에 쓸 수 있습니다. 따로 사야 하는 유료 버전은 없습니다. 팀용 서버 버전을 별도 제품으로 계획하고 있습니다. 무료로 쓸 수 있고 소스 코드만 공개하지 않습니다. llmw 자체는 바뀌지 않습니다.

**위키에 적으면 안 되는 것은?**
비밀 값입니다. 비밀번호, API 키, 토큰 같은 값은 적지 마세요. AI가 위키를 읽기 때문에, 비밀 값은 원래 보관하던 곳에 두고 위키에는 이름이나 보관 위치만 적으세요.

---

## 왜 만들었나

이제 구현은 AI가 우리 대부분보다 잘합니다. AI에게 부족한 것은 **기억**입니다. 세션마다 처음부터 시작하니 이미 정한 것을 다시 묻고, 결정된 것을 다시 설계하고, 함께 만드는 동안 "자꾸 잊어버린다"는 느낌을 줍니다.

`llmw`는 그 빈틈을 채웁니다.

| 원칙 | 뜻 |
| --- | --- |
| 큰 것부터 세세한 것까지 | 결정뿐 아니라 상세(설계·수치·목록·계획·질문)도 코드 저장소 `docs/`가 아니라 위키에 씁니다. 결정만 있는 위키는 AI가 세션마다 상세를 다시 찾게 만듭니다. |
| 규칙보다 이유 | 무엇을 *왜* 정했고, 무엇을 *왜 버렸는지* 남깁니다. AI는 엄격한 하네스 대신 추론으로 따릅니다. |
| 금지보다 다시 볼 조건 | 결정마다 언제 다시 볼지 적습니다. 그때까지는 따르고, 상황이 바뀌면 근거를 들어 사용자에게 묻습니다. |
| 강제보다 주입 | 도구는 AI에게 기억을 넣어 줄 뿐 막지 않습니다. 유일한 강제는 [끝맺은 문서 안전장치](#끝맺은-문서-안전장치)입니다. |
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
2. `llmw save`가 링크와 ID를 검사하고, INDEX를 다시 만든 뒤 위키 자체 저장 기록에 남깁니다 (git 없음, 아무것도 올리지 않음. [git 없이 저장하고 이력 관리하기](#git-없이-저장하고-이력-관리하기) 참고). 코드 저장소는 `llmw`가 커밋하거나 푸시하지 않습니다. `llmw init`은 그 저장소에 연결 파일(`.llmw-link`, `AGENTS.md`의 블록, AI 도구 진입 파일과 세션 훅 설정)만 쓰고, 커밋은 원할 때 직접 합니다.
3. 다음 세션은 연결된 어느 코드 저장소에서든 `llmw context`로 시작하므로, AI는 이미 무엇이 정해졌고 무엇을 다시 하면 안 되는지 압니다.
4. 사용자는 읽기 전용 웹 뷰어로 전체를 둘러봅니다.

위키 하나가 여러 프로젝트를 담습니다. 루트에는 공용 문서가, 프로젝트마다 같은 구조의 폴더가 있습니다.

---

## 설치

`llmw`는 따로 설치할 것이 없는 프로그램 파일 하나입니다.

**한 줄 설치** (추천). [Releases 페이지](https://github.com/jeongmisnu/llmw/releases)에서 컴퓨터에 맞는 파일을 골라 받고, `SHA256SUMS`로 확인한 뒤 내 사용자 계정에만 설치합니다 (관리자 비밀번호 필요 없음). 같은 줄을 다시 실행하면 업데이트됩니다.

macOS·Linux (`~/.local/bin`에 설치):

```sh
curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh
```

Windows, PowerShell에서 (`%LOCALAPPDATA%\Programs\llmw`에 설치하고 `PATH`에 더함. 설치 뒤 터미널을 새로 여세요):

```powershell
irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex
```

베타를 포함한 가장 새 릴리스를 설치합니다. 버전을 고르려면 `LLMW_VERSION`을 정합니다 (`curl ... | LLMW_VERSION=v0.1.0-beta.2 sh`, PowerShell은 먼저 `$env:LLMW_VERSION='v0.1.0-beta.2'`). `LLMW_INSTALL_DIR`로 설치 폴더를 바꿉니다. 폴더가 `PATH`에 없으면 더할 한 줄을 보여 줍니다. 실행 전에 두 스크립트를 읽어 볼 수 있습니다: [install.sh](install.sh), [install.ps1](install.ps1).

**Homebrew** (macOS·Linux): `brew install jeongmisnu/tap/llmw`, 업데이트는 `brew upgrade llmw`.

**파일 직접 받기.** [Releases 페이지](https://github.com/jeongmisnu/llmw/releases)의 릴리스마다 macOS·Linux·Windows용 파일과, 파일을 확인하는 `SHA256SUMS`가 있습니다. **Pre-release** 표시가 붙은 릴리스는 베타입니다.

1. 컴퓨터에 맞는 파일을 고릅니다: `llmw-darwin-arm64` (Apple 실리콘 Mac), `llmw-darwin-amd64` (Intel Mac), `llmw-linux-amd64`, `llmw-linux-arm64`, `llmw-windows-amd64.exe` (대부분의 Windows PC), `llmw-windows-arm64.exe`.
2. 이름을 `llmw`(Windows는 `llmw.exe`)로 바꿔 `PATH`에 있는 폴더에 둡니다. 그래야 [훅](#훅)이 찾을 수 있습니다.
3. macOS와 Linux에서는 실행할 수 있게 합니다: `chmod +x llmw`. macOS에서 브라우저로 받은 파일은 처음에 막히므로 `xattr -d com.apple.quarantine llmw`로 풀어 줍니다.
4. 확인: `llmw --version`이 릴리스 버전을 보여 줍니다 (예: `llmw 0.1.0-beta.2`).

**Go로 설치** (Go 1.22 이상):

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest           # 최신 릴리스
go install github.com/jeongmisnu/llmw/cmd/llmw@v0.1.0-beta.2    # 특정 릴리스
```

소스에서 빌드:

```sh
git clone https://github.com/jeongmisnu/llmw
cd llmw
go run ./cmd/llmw help     # 설치 없이 실행
./build.sh                 # vet, 테스트 후 Linux·macOS·Windows 바이너리를 dist/에 만듦
./vendor.sh ~/my-wiki      # 빌드 후 바이너리와 실행 스크립트를 ~/my-wiki/cli/bin에 복사
```

테스트: `go test ./...`

### llmw 업데이트

새 `llmw`를 설치하면 `llmw guide`, `llmw context`, 도움말, 검사 규칙은 바로 새 내용이 됩니다. `init`과 `link`가 파일에 써 넣은 글은 저절로 바뀌지 않습니다: 연결된 저장소마다 `AGENTS.md`의 `llmw` 블록, 그리고 위키의 `AGENTS.md`입니다. 이렇게 새로 씁니다.

```sh
cd ~/code/myapp && llmw upgrade --dry-run   # 무엇이 바뀔지 보기
llmw upgrade
```

`llmw`는 이제까지 써 넣은 그 글의 모든 판을 갖고 있어, 지금 글이 그 판 중 하나와 글자까지 같을 때만 바꿉니다. 사용자나 다른 AI가 손댔거나 `<!-- llmw -->` 표시의 짝이 맞지 않으면 파일을 그대로 두고 알립니다. `llmw upgrade --show`로 새 글을 보고 손으로 합치면 됩니다. 블록 밖의 글은 건드리지 않고, `llmw link`도 같은 규칙을 따릅니다. 글이 옛 판이면 `llmw context`가 한 줄로 알려 줍니다. 연결된 저장소마다 한 번씩 실행하거나, 한 번에 모두 업데이트합니다.

```sh
llmw upgrade --all --dry-run   # 이 컴퓨터에서 연결된 저장소 모두와 그 위키
llmw upgrade --all
```

연결된 저장소 목록은 `~/.config/llmw/repos`에 있습니다. `link`와 `init`이 목록에 더하고, 예전 `llmw`로 연결한 저장소는 거기서 `llmw`나 훅이 다음에 돌 때 들어갑니다. 바뀐 파일은 저장소마다 직접 커밋합니다.

버전 번호는 [유의적 버전(SemVer)](https://semver.org/lang/ko/)을 따릅니다. 1.0.0부터는 같은 주 번호 안에서 세 가지를 지킵니다: 위키 파일, AI 도구가 쓰는 명령과 옵션(`context`, `find`, `show`, `new`, `set`, `fix`, `save`, `guide`), `<!-- llmw -->` 블록. 위키는 `.llmw/config`에 파일 형식을 적어 둡니다(`format: 1`, 이 줄이 없는 위키는 형식 1). 나중에 새 `llmw`가 형식을 바꾸면, 옛 `llmw`(다른 컴퓨터나 AI 도구 안의 것)는 그 위키를 읽기만 하고 업데이트하기 전까지 고치지 않습니다. 릴리스마다 이전 릴리스로 만든 위키로 시험합니다. 뷰어 설정 화면에서 버튼을 누르면 새 릴리스가 있는지 확인합니다.

`upgrade`는 훅도 새 판으로 맞춥니다. 새 `llmw`는 훅을 더하거나([메모리 알림](#기획을-ai-메모리-대신-위키에) 등) 훅 명령을 바꿀 수 있는데, `link`가 써 넣은 설정 파일은 저절로 바뀌지 않습니다. `upgrade`는 llmw가 넣은 훅 항목만 새로 씁니다. 대상은 `.llmw-link`의 AI 도구와 설정에 이미 llmw 훅이 있는 도구이고, 위키에서는 이미 훅이 있는 도구만입니다. 사용자의 다른 훅과 설정은 그대로입니다. 훅이 옛 판이면 `llmw context`가 한 줄로 알려 줍니다. Codex는 바뀐 훅을 `/hooks`에서 다시 신뢰해야 합니다.

한 줄 설치로 설치했다면 같은 줄을 다시 실행한 뒤, `llmw upgrade --all`을 실행합니다.

`go install`로 설치했다면 업데이트는 이렇게 합니다.

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest
llmw upgrade --all
```

### Windows

`llmw`는 Windows 10·11(x64, ARM64용 빌드도 포함)의 PowerShell, 명령 프롬프트, Git Bash에서 동작합니다.

1. PowerShell에서 [한 줄 설치](#설치)로 설치합니다 (Go 필요 없음). 또는 [go.dev/dl](https://go.dev/dl/)에서 Go를 설치한 뒤 PowerShell에서:

   ```powershell
   go install github.com/jeongmisnu/llmw/cmd/llmw@latest
   llmw --version
   ```

   `go install`은 `llmw.exe`를 `%USERPROFILE%\go\bin`에 넣고, 이 폴더는 Go 설치 프로그램이 `PATH`에 넣어 둡니다. `llmw`를 못 찾으면 터미널을 새로 여세요.
2. 경로는 두 방식 모두 됩니다: `llmw init --wiki C:\Users\me\my-wiki` 또는 `llmw init --wiki ~/my-wiki` (`~`는 사용자 폴더 `C:\Users\<이름>`). 설정 파일은 `%USERPROFILE%\.config\llmw\config`입니다.
3. 소스에서 빌드할 때는 `./build.sh`와 `./vendor.sh`를 Git Bash([Git for Windows](https://gitforwindows.org/)에 들어 있음)에서 실행합니다. `vendor.sh`가 `cli\bin\llmw.cmd`도 만들어서 PowerShell과 명령 프롬프트에서도 `cli\bin\llmw`로 실행됩니다.

세션 시작 훅도 Windows에서 동작합니다 ([훅](#훅) 참고).

---

## 빠른 시작

**1. 코드 저장소에서 `llmw init`을 실행하세요.** 처음에는 이것만 하면 됩니다.

```sh
cd ~/code/myapp
llmw init
```

몇 가지를 묻고, 매번 Enter면 기본값으로 갑니다: 위키를 만들 곳(`~/llm-wiki`), 프로젝트(폴더 이름), 쓰는 AI 도구(Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build 중 이 컴퓨터에서 찾은 것), 그 도구들이 MCP(`llmw mcp`)로도 위키를 쓸지. 그다음 쓸 파일을 모두 보여 주고, 쓰기 전에 묻습니다. 끝나면 위키, 프로젝트, 도구마다 연결된 것, 다음에 할 일을 요약해 보여 줍니다.

저장소에는 `.llmw-link`, `AGENTS.md`의 `llmw` 블록, 필요하면 `CLAUDE.md` / `GEMINI.md` 포인터, 세션 시작 훅, [스킬 알림 훅](#문서별-스킬), [메모리 알림 훅](#기획을-ai-메모리-대신-위키에), [후보 훅](#대화-중-저장할-것-모으기), [llmw 스킬](#llmw-스킬과-플러그인)(`SKILL.md`), MCP를 고르면 도구별 프로젝트 설정의 `llmw` 서버(`.mcp.json`, `.codex/config.toml`, `.gemini/settings.json`, `.cursor/mcp.json`, `.vscode/mcp.json`, `.grok/config.toml`)를 만듭니다. 파일의 기존 내용은 건드리지 않고, 홈 폴더의 설정은 바꾸지 않으며, `llmw unlink`로 모두 되돌릴 수 있습니다.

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
| `llmw mcp [--read-only]` | 로컬 모델 앱용 MCP 서버 ([자세히](#셸이-없는-앱-llmw-mcp)) |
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
| `llmw memory` | AI 메모리로 보는 파일과 메모리·위키 경계 ([아래](#기획을-ai-메모리-대신-위키에)) |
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
| `llmw upgrade [--all] [--dry-run] [--show]` | llmw 업데이트 뒤 (`--all`은 연결된 저장소 모두) `AGENTS.md`의 `llmw` 안내(누가 손댔으면 그대로 두고 알림)와 llmw 훅을 새로 쓰기 ([llmw 업데이트](#llmw-업데이트)) |
| `llmw serve [--open]` | 읽기 전용 웹 뷰어 (아래) |
| `llmw theme [<프리셋>] [--mode 모드] [--set 키=값]` | 뷰어 테마 보기·바꾸기 (사용자 설정에 저장) |

알아 둘 종료 코드: `4`는 끝맺은 문서가 사용자의 허락 없이 바뀌려 해서 거부했다는 뜻입니다.

---

## 브라우저로 위키 보기

사용자는 읽기만 하고 직접 고치지 않습니다. 쓰기는 AI가 `llmw`로 해야 머리말, INDEX, 수정 이력이 어긋나지 않습니다.

```sh
llmw serve --open          # http://127.0.0.1:8070/
```

위키 안 아무 폴더에서 실행하거나 `--wiki <경로>`를 줍니다. 볼 수 있는 것:

- **홈**: 판단할 것(모든 프로젝트의 열린 질문과 초안), 최근 바뀐 문서, 프로젝트, 상태별로 묶은 문서 목록
- **문서**: 마크다운 렌더링, 눌리는 `[[ID]]` 링크, 위키 폴더 안의 이미지, 머리말, 목차, "연결된 문서"(이 문서가 가리키는 것과 이 문서를 가리키는 것)
- **그래프** (`/graph`): 문서 연결 관계. 전체, 범위별, 한 문서 중심
- **검색**: 여러 낱말 AND 검색, 범위·종류·상태 필터, 강조 표시. 필터만 고르면 맞는 문서를 모두 보여준다. 어디서든 `/` 키로 검색

서버는 `GET`과 `HEAD`만 받고, 새로고침할 때마다 파일을 다시 읽습니다. 인증이 없으므로 `127.0.0.1` 밖으로 열지 마세요 (`--addr`로 주소 변경).

### 테마

뷰어의 색, 글꼴, 글자 크기, 밀도, 너비, 라이트·다크 모드를 바꿀 수 있습니다. 사용자 설정(`~/.config/llmw/config`)에 `theme` 줄을 넣거나, 그 위키를 여는 모든 사용자에게 권할 모습은 위키의 `.llmw/config`에 넣습니다. 사용자 설정이 위키 설정보다 먼저이고, 새로고침하면 반영됩니다.

```
theme: paper                     # 프리셋: default, paper, contrast, compact
theme.accent: #1d6b5f            # 라이트 모드 색: bg, panel, fg, muted, line, accent, code, ok, warn, info, off, bad, *-bg
theme.dark.accent: #7cc4b6       # 같은 이름에 dark.를 붙이면 다크 모드 색
theme.font-size: 16px            # font-body, font-mono, line-height, content-width, side-width도 있음
theme.density: compact           # 또는 comfortable
theme.mode: auto                 # auto(시스템 따라감), light, dark
theme.css: ~/.config/llmw/viewer.css   # 내 CSS 파일, 이 컴퓨터에서만 읽음
```

파일을 직접 고치지 않으려면 뷰어 왼쪽의 **테마**를 열어(프리셋, 밝게·어둡게, 글자 크기, 목록 간격) 고르거나, 터미널에서 `llmw theme paper --mode dark`, `llmw theme --set accent=#1d6b5f`를 실행합니다. 둘 다 사용자 설정의 `theme` 줄만 쓰고 위키는 건드리지 않습니다. 뷰어는 이 컴퓨터(`127.0.0.1`)에서 열렸을 때, 자기 화면에서 온 요청만 저장합니다.

`llmw serve --theme contrast`로 프리셋을 한 번만 써 볼 수 있습니다. 값은 형식을 검사한 뒤 쓰고, 글꼴은 이름으로만 가리키며, 내 CSS에서 `@import`와 `url()`은 빼므로 테마가 바깥에서 무엇을 불러오는 일은 없습니다. 값이 잘못됐거나 직접 정한 색의 대비가 낮으면(WCAG AA 미만) 화면 맨 아래에 알려 줍니다. 모든 키는 `llmw help serve`에 있습니다.

---

## 문서에 이미지 넣기

문서는 평범한 마크다운으로, 문서 기준 상대 경로로 이미지를 가리킵니다.

```markdown
![로그인 오류: 다시 시도 버튼이 꺼져 있음](../assets/SPEC-login-error.png)
```

- 이미지는 범위마다 `assets/` 폴더에 둡니다 (공용은 `assets/`, 프로젝트는 `projects/<키>/assets/`). 이름은 `<ID>-<이름>.<확장자>`. PNG, JPEG, GIF, WebP, 하나에 5 MB까지 (`.llmw/config`의 `image_max_mb:`).
- `llmw attach <ID> <파일> --alt "무엇을 보여 주는지"`가 파일을 거기 복사하고 줄을 붙입니다. 대체 글은 꼭 씁니다. 이미지를 못 보는 AI가 받는 게 이 글입니다.
- `llmw save`는 이미지도 문서와 함께 판을 남깁니다 (같은 내용은 한 번만). 새 이미지는 자유롭게 넣지만, 이미 저장된 이미지를 바꾸거나 지우려면 사용자 허락이 있어야 합니다. AI가 `llmw save --approved "사용자 말"`로 저장할 때까지 `save`가 멈추고, 그 말은 저장 기록에 남습니다. `diff`는 크기를 보여 주고, `restore <ID>`는 문서가 쓰던 이미지도 되돌리고, `renumber`는 `<옛 ID>-*` 이미지 이름을 바꿉니다.
- 뷰어는 위키 폴더 안의 이미지만 보여 줍니다. 인터넷 이미지는 불러오지 않고 링크로 보여 줍니다.
- `llmw show`는 문서의 이미지를 내용 없이 경로·크기·대체 글로 보여 주고, `show --images <ID>`는 이미지를 읽을 수 있는 AI에게 파일 경로를 줍니다.
- `llmw check`는 없는 파일, 위키 밖 경로, 지원하지 않는 형식, 한도를 넘는 파일, 대체 글 없음, 경로의 `\`, 대소문자만 다른 이름을 알리고, `--strict`면 안 쓰는 이미지도 알립니다.

---

## 훅

훅은 AI 도구가 정해진 때에 스스로 실행하는 짧은 명령입니다. llmw는 훅을 써서 "먼저 위키 읽어", "이 문서는 그 스킬로 봐" 같은 말을 사용자가 매번 하지 않아도 되게 합니다. llmw 훅은 AI가 읽는 글을 더하기만 합니다. AI를 막거나 도구를 멈추거나 문서를 바꾸지 않습니다. 후보 훅만 위키 안의 자기 목록에 적습니다.

### llmw가 설치하는 훅

| 훅 | 실행되는 때 | 하는 일 |
| --- | --- | --- |
| 세션 시작 | 세션을 시작하거나 이어 할 때 | `llmw context`를 실행해 요약(확정된 결정, 진행 중인 일, 열린 질문)을 AI에게 넘김 |
| 스킬 알림 | AI가 파일을 읽거나 고치기 직전 (Gemini CLI는 직후) | 그 파일이 [스킬이 등록된](#문서별-스킬) 위키 문서면 그 스킬을 불러오라고 알림. 한 세션에서 문서마다 한 번 |
| 메모리 알림 | AI가 `CLAUDE.md`, `GEMINI.md` 같은 AI 메모리 파일에 쓰기 직전 (Gemini CLI는 직후) | 기획과 결정은 메모리가 아니라 위키에 쓰라고 알림. [기획을 AI 메모리 대신 위키에](#기획을-ai-메모리-대신-위키에) 참고 |
| 후보 | 사용자가 입력할 때 | 결정·취향·바로잡은 말로 보이는 문장을 저장 후보로 적음. 문서는 사용자가 고른 것만. [대화 중 저장할 것 모으기](#대화-중-저장할-것-모으기) 참고 |

`llmw link`와 `llmw init`은 고른 AI 도구마다 이 훅을 코드 저장소에 씁니다. `llmw init --wiki`로 만든 새 위키에도 들어가서, 위키 폴더 자체에서 연 세션도 위키 요약으로 시작합니다. 전에 만든 위키라면 위키 안에서 `llmw init --hooks`를 실행하세요.

| AI 도구 | 훅 파일 | 세션 시작 | 스킬·메모리 알림 | 처음 쓰기 전에 |
| --- | --- | --- | --- | --- |
| Claude Code | `.claude/settings.json` | `SessionStart` | `Read`, `Edit`, `MultiEdit`, `Write`, `Bash`의 `PreToolUse` (메모리: `Write`, `Edit`, `MultiEdit`) | 할 일 없음 |
| Codex | `.codex/hooks.json` | `SessionStart` | `Bash`, `apply_patch`의 `PreToolUse` (메모리도) | **프로젝트를 신뢰하고, `/hooks`에서 훅을 확인해 신뢰**. 그 전에는 Codex가 건너뜀 |
| Gemini CLI | `.gemini/settings.json` | `SessionStart` (이름 `llmw-context`, JSON 출력) | `read_file`, `read_many_files`, `write_file`, `replace`, `run_shell_command`의 `AfterTool` (이름 `llmw-skill`. 메모리: `write_file`, `replace`) | 새로 생기거나 바뀐 프로젝트 훅은 Gemini가 실행 전에 경고함. 허용하면 됨 |

후보 훅은 Claude Code와 Codex에서 `UserPromptSubmit`, Gemini CLI에서 `BeforeAgent`(이름 `llmw-keep`)에 들어갑니다.

훅 하나는 최대 10초까지 돕니다. 그 파일의 다른 내용과 사용자가 넣은 훅은 그대로 둡니다. llmw는 자기 항목(명령에 `context --hook`, `skill --hook`, `memory --hook`, `keep --hook`이 든 것)만 넣거나 바꿉니다.

### 훅이 llmw를 찾아야 합니다

훅 파일에는 llmw 경로가 적혀 있지 않아서, 어느 컴퓨터에서나 같은 파일이 동작합니다. 훅은 아래 순서로 llmw를 찾아 처음 찾은 것을 실행합니다:

| 훅이 도는 곳 | 찾는 순서 |
| --- | --- |
| macOS, Linux, Git Bash가 있는 Windows의 Claude Code | `PATH`의 `llmw` → 저장소 옆 폴더의 `llm-wiki/cli/bin/llmw` → `~/llm-wiki/cli/bin/llmw` → `/home/user/llm-wiki/cli/bin/llmw`, `/home/claude/llm-wiki/cli/bin/llmw` (클라우드 세션) |
| Windows PowerShell (Gemini CLI, Git Bash가 없는 Claude Code) | `PATH`의 `llmw` → `..\llm-wiki\cli\bin`과 `~\llm-wiki\cli\bin`의 `llmw-windows-amd64.exe` (또는 `-arm64`) |
| Windows의 Codex (명령 프롬프트) | `PATH`의 `llmw`만 |
| 위키 폴더 안 | 위키의 `cli/bin/llmw` (Windows의 Codex는 `cli\bin\llmw.cmd`), 그다음 `PATH`의 `llmw` |

**어디서나 동작하는 가장 간단한 방법은 `llmw`를 `PATH`에 두는 것입니다.** 위키가 다른 곳(외장 디스크 등)에 있고 llmw가 `PATH`에 없으면, 코드 저장소의 훅은 아무것도 찾지 못합니다. `cli/bin` 자리는 Go가 없는 컴퓨터(클라우드 세션 등)를 위한 것입니다. llmw 소스에서 `./vendor.sh <위키-폴더>`를 실행하면 그곳에 바이너리가 들어갑니다.

llmw가 실행되면 위키는 평소처럼 찾습니다 ([llmw가 위키를 찾는 순서](#llmw가-위키를-찾는-순서) 참고). `.llmw-link`가 없는 코드 저장소에서는 세션 시작 훅이 아무것도 넣지 않습니다.

llmw를 못 찾거나, 위키를 못 찾거나, 무엇이든 실패하면 훅은 조용히 끝납니다. 그래서 세션이 막히지는 않지만, 돌지 못하는 훅과 훅이 없는 것이 겉으로 똑같아 보입니다. 설정한 뒤 한 번은 확인하세요.

### 동작하는지 확인하기

1. 코드 저장소에서 `llmw where`를 실행해 위키와 프로젝트가 맞게 나오는지 봅니다. 이어서 `llmw context`를 실행하면, 세션 시작 때 AI가 받는 글이 그대로 나옵니다.
2. AI 도구가 훅을 보는지 확인합니다: Claude Code는 `/hooks`, Codex는 `/hooks`(여기서 신뢰), Gemini CLI는 `/hooks panel`.
3. **새** 세션을 열고 "이 프로젝트에서 정해진 게 뭐야?"라고 물어봅니다. AI가 명령을 먼저 실행하지 않고 요약에서 바로 답하면 됩니다.
4. 스킬 알림은 스킬이 있는 문서로 직접 시험할 수 있습니다:

   ```sh
   echo '{"tool_input":{"file_path":"<문서 경로>"}}' | llmw skill --hook
   ```

   알림이 든 JSON 한 줄이 나오고, 문서에 스킬이 없으면 아무것도 나오지 않습니다.

### 훅이 닿지 못하는 곳

훅은 위 AI 도구 안에서, 저장소가 있고 llmw를 실행할 수 있는 컴퓨터(사용자 컴퓨터나 클라우드 세션)에서만 돕니다. 다음에는 아무 일도 하지 않습니다:

- 사용자 파일 위에서 돌지 않는 채팅 앱(claude.ai나 ChatGPT 채팅)과 그 앱의 메모리(claude.ai 프로젝트 메모리, ChatGPT 메모리 등). llmw는 그 메모리를 보거나 바꿀 수 없습니다
- 다른 AI 도구. `AGENTS.md`를 읽는 도구는 llmw 블록의 규칙은 받지만 훅은 없습니다
- 위 표의 자리에 llmw가 없는 클라우드 세션

### 저장소를 함께 쓸 때

훅 파일은 커밋하라고 만든 파일입니다. 저장소를 받은 다른 사용자도 같은 훅을 받고, 한 파일이 macOS·Linux·Windows에서 모두 동작합니다. 다만 사용자마다 llmw를 설치해야 하고(`PATH`가 가장 쉬움), Codex 사용자는 각자 `/hooks`에서 한 번 신뢰해야 합니다. Windows에서는 AI 도구마다 훅을 돌리는 셸이 달라서, 모두에서 돌도록 씁니다:

| AI | Windows의 셸 | llmw가 쓰는 것 |
| --- | --- | --- |
| Claude Code | Git Bash, 없으면 PowerShell | sh와 PowerShell이 모두 실행하는 명령 하나 |
| Gemini CLI | PowerShell | Claude Code와 같은 명령 |
| Codex | 명령 프롬프트(`cmd.exe`) | 따로 넣는 `commandWindows` 명령 |

### llmw를 업데이트한 뒤 (기존 사용자)

llmw를 업데이트해도 저장소에 이미 있는 훅 파일은 **바뀌지 않습니다**. 그래서 전에 연결한 저장소에는 새 훅(메모리 알림 등)이나 Windows용 명령이 없을 수 있습니다. 훅이 옛 판이면 `llmw context`가 AI에게 한 줄로 알려 줍니다. 업데이트할 때마다 연결한 코드 저장소마다 한 번, 위키 폴더 안에서 한 번 실행하세요:

```sh
llmw upgrade --dry-run   # 무엇이 바뀌는지 미리 보기
llmw upgrade
```

llmw 자기 훅 항목만 바꾸고 다른 훅과 설정은 그대로 둡니다 ([llmw 업데이트](#llmw-업데이트) 참고). 그다음:

- 새 세션을 엽니다 (AI 도구는 세션을 시작할 때 훅 파일을 읽습니다)
- Codex: `/hooks`에서 바뀐 훅을 다시 신뢰합니다. 그 전에는 바뀐 훅을 건너뜁니다
- Gemini CLI: 바뀐 훅을 경고하면 허용합니다
- 바뀐 훅 파일을 커밋해 다른 사용자도 받게 합니다

훅이 생기기 전에 만든 위키에는 `upgrade`가 고칠 훅 파일이 없습니다. 그 위키 안에서 `llmw init --hooks`를 한 번 실행하세요.

### 훅 지우기

코드 저장소에서 `llmw unlink`를 실행하면 `.llmw-link`, `AGENTS.md`의 llmw 블록, llmw가 넣은 포인터, 세 훅 파일의 llmw 항목이 지워집니다. llmw가 만들었고 다른 내용이 없는 훅 파일은 파일째 지웁니다. 사용자가 넣은 훅은 남습니다.

위키 폴더에는 지우는 명령이 없습니다. 세 훅 파일을 열어 명령에 `llmw`가 든 항목을 지우세요 (다른 내용이 없으면 파일을 지워도 됩니다). 지우지 않고 잠시 끄려면 AI 도구에서 끕니다. 예: Gemini CLI의 `/hooks disable llmw-context`.

`llmw help hooks`로 이 절의 짧은 판을 볼 수 있습니다.

---

## 로컬 LLM과 함께 쓰기

llmw는 AI를 부르지 않고 어디에도 아무것도 보내지 않습니다. 위키를 읽는 것은 저장소에서 실행하는 AI 도구입니다. 그 도구가 로컬 모델(Ollama, LM Studio, vLLM, 또는 내 컴퓨터나 사내망의 OpenAI 호환 서버)로 돌면 기획은 밖으로 나가지 않습니다.

### Codex를 로컬 모델로

Codex는 로컬 모델로 돌릴 수 있고, `llmw link --agents gpt`가 이미 Codex용 설정(`AGENTS.md`, `.codex/hooks.json` 훅)을 만듭니다. 그래서 지금 바로 됩니다:

```sh
llmw link myapp --agents gpt   # 또는 llmw init에서 Codex 선택
ollama pull gpt-oss:20b
codex --oss -m gpt-oss:20b     # Ollama로 Codex 실행
```

LM Studio, vLLM 같은 OpenAI 호환 서버는 `~/.codex/config.toml`에 모델 제공자로 추가합니다 (Codex·Ollama 문서 참고). 훅은 평소처럼 `/hooks`에서 신뢰합니다. 그러면 세션 시작 훅이 상용 모델과 똑같이 위키 요약을 로컬 모델에 넘깁니다.

### 작은 모델에서 쓸 때

- 컨텍스트 창을 32k 토큰 이상으로 주세요 (Codex는 64k를 권합니다). Ollama 기본값은 훨씬 작습니다.
- 모델이 `AGENTS.md`를 따르고 스스로 셸 명령을 불러야 합니다. 도구 호출·코딩용 모델이 잘합니다. 새 세션에서 "이 프로젝트에서 정해진 게 뭐야?"로 확인하세요.
- 시작 요약은 1,500 토큰 안팎이라 작은 모델에도 부담이 적습니다.

### 셸이 없는 앱: `llmw mcp`

LM Studio, Goose, Continue 같은 채팅 앱은 셸로 `llmw`를 실행하지 못하지만 MCP 서버는 쓸 수 있습니다. `llmw mcp`가 그 서버입니다. 앱이 띄우고 모델이 도구를 부르며, 도구로 llmw의 모든 명령을 쓸 수 있습니다.

| 도구 | 실행하는 것 |
| --- | --- |
| `llmw_context` | `llmw context`: 먼저 읽는 요약 |
| `llmw_find`, `llmw_show`, `llmw_list` | `llmw find`, `llmw show [--full]`, `llmw ls` |
| `llmw_status`, `llmw_guide` | `llmw status`, `llmw guide [종류]` |
| `llmw_note`, `llmw_new` | `llmw note`(빠른 초안), `llmw new` |
| `llmw_set`, `llmw_fix`, `llmw_save` | `llmw set`, `llmw fix`, `llmw save` |
| `llmw_run` | 그 밖의 모든 명령: `supersede`, `answer`, `move`, `log`, `history` 등 |

그래서 채팅 앱의 모델도 셸이 있는 AI 도구와 똑같이 위키를 다루고, 안전장치도 같습니다: 끝맺은 문서는 사용자 말 원문(`approved`, `--approved`)이 있어야 바뀝니다. `serve`와 `mcp` 자신만 쓸 수 없습니다. `llmw mcp --read-only`는 읽기만 엽니다.

앱은 보통 저장소 밖에서 MCP 서버를 띄우므로 위키와 프로젝트를 적어 줍니다. LM Studio(`mcp.json`)와 같은 형식을 쓰는 앱 대부분:

```json
{
  "mcpServers": {
    "llmw": { "command": "llmw", "args": ["mcp", "--wiki", "/path/to/llm-wiki", "-p", "myapp"] }
  }
}
```

OpenCode (`opencode.json`):

```json
{
  "mcp": {
    "llmw": { "type": "local", "command": ["llmw", "mcp", "--wiki", "/path/to/llm-wiki", "-p", "myapp"] }
  }
}
```

Codex (`~/.codex/config.toml`):

```toml
[mcp_servers.llmw]
command = "llmw"
args = ["mcp", "--wiki", "/path/to/llm-wiki", "-p", "myapp"]
```

앱의 `PATH`에 `llmw`가 없으면 command에 전체 경로를 적습니다. "이 프로젝트에서 정해진 게 뭐야?"로 확인하세요. 모델이 `llmw_context`를 불러야 합니다.

---

## llmw 스킬과 플러그인

요즘 AI 코딩 도구는 대부분 같은 스킬 형식([Agent Skills](https://agentskills.io), `SKILL.md`가 든 폴더)을 읽습니다. 스킬은 필요할 때까지 100토큰쯤만 쓰고, 작업에 필요해지면 도구가 글 전체를 불러옵니다. llmw는 사용법(`llmw guide`)을 이런 스킬로 제공합니다. 이름은 `llmw`입니다.

**저장소 안에.** `llmw init`과 `llmw link`가 고른 도구가 찾는 곳에 스킬을 씁니다.

| 파일 | 읽는 도구 |
| --- | --- |
| `.claude/skills/llmw/SKILL.md` | Claude Code |
| `.agents/skills/llmw/SKILL.md` | Codex, Cursor, Grok Build, Antigravity CLI (Gemini CLI의 뒤를 이음) |
| `.github/skills/llmw/SKILL.md` | VS Code의 Copilot |

다른 파일과 함께 커밋하세요. `AGENTS.md` 블록처럼, 스킬 파일도 llmw가 쓴 판과 글자까지 같을 때만 새로 씁니다. `llmw upgrade`가 새 판으로 바꾸고(스킬이 생기기 전에 연결한 저장소에는 새로 쓰고), 누가 고친 파일은 그대로 둡니다. `llmw unlink`가 지웁니다. 홈 폴더처럼 다른 곳에 넣으려면 `llmw guide --skill`로 출력하세요.

**플러그인으로.** 이 저장소는 플러그인 마켓이기도 합니다. `llmw` 플러그인은 스킬, [`llmw mcp`](#셸이-없는-앱-llmw-mcp) 서버, [훅](#훅)을 묶어서 한 번 설치로 셋을 모두 넣습니다. `llmw` 프로그램은 들어 있지 않으니 먼저 [llmw를 설치](#설치)해 `PATH`에 두세요.

```sh
# Claude Code
claude plugin marketplace add jeongmisnu/llmw
claude plugin install llmw@llmw

# Codex
codex plugin marketplace add jeongmisnu/llmw
```

플러그인은 llmw와 같은 방법(`.llmw-link`, 그다음 기본 위키)으로 위키와 프로젝트를 찾습니다. `llmw link`로 llmw 훅이 이미 들어간 저장소에서는 같은 말을 두 번 하지 않도록 플러그인 훅이 조용히 있습니다. Codex 플러그인에는 스킬과 MCP 서버가 들어 있고, Codex 훅은 `llmw link`가 넣습니다.

브라우저의 채팅 앱(claude.ai, ChatGPT)은 사용자 컴퓨터의 위키에 닿지 못해서 아직 플러그인 대상이 아닙니다.

## 문서별 스킬

어떤 문서는 AI 도구의 특정 스킬로 다루는 게 좋습니다. UI 명세는 디자인 스킬, 보안 결정은 리뷰 스킬처럼요. 프로젝트가 쓰는 스킬을 `projects/<키>/PROJECT.md` 머리말에 짧은 ID로 한 번 등록하고, 문서에는 그 ID를 적습니다:

```yaml
# projects/myapp/PROJECT.md
skill.ui: frontend-design
skill.review: [code-review, security-review]

# specs/SPEC-login.md  (llmw set SPEC-login skill=ui)
skill: ui
```

문서에는 스킬 이름이 아니라 ID를 적으므로, 스킬 이름이 바뀌어도 한 줄만 고치면 됩니다. 모든 프로젝트가 쓰는 스킬은 위키의 `.llmw/config`에 같은 형식으로 적습니다. 같은 ID면 프로젝트 등록이 먼저입니다.

AI는 `llmw context`·`show`·`find`에서 문서 옆의 `(skill: frontend-design)`를 보고, 가이드의 규칙 한 줄(그 문서를 자세히 읽거나 고치기 전에 스킬을 불러온다)을 따릅니다. `llmw init`이 설치하는 [스킬 알림 훅](#훅)도 도구가 그런 문서를 읽거나 고치기 직전에 알려 줍니다. 한 세션에서 문서마다 한 번입니다.

훅은 알려 주기만 하고 도구를 막지 않습니다. `llmw check`는 등록 안 된 ID를 경고합니다.

## 기획을 AI 메모리 대신 위키에

AI 도구는 `CLAUDE.md`, `GEMINI.md`, `AGENTS.md`, Claude Code 메모리 폴더 같은 자기 메모리를 가집니다. 그대로 두면 AI는 습관대로 기획과 결정을 거기에 적고, 다른 AI 도구나 다음 세션은 그것을 보지 못해 위키가 점점 덜 쓰입니다. llmw는 사용자가 지적하지 않아도 둘을 나눕니다:

1. **경계 규칙.** `AGENTS.md`의 `llmw` 블록과 `llmw guide`가 AI에게 알려 줍니다: 기획·결정·질문·할 일은 위키에, 메모리에는 작업 방법(빌드·명령·코드 규칙)과 위키 ID만.
2. **메모리 알림 훅.** AI 도구가 메모리 파일을 쓰려 하면 훅이 맥락에 "기획이면 위키에 쓴다" 한 줄을 넣습니다. 빌드 명령이나 코드 규칙은 메모리에 있어야 하므로 쓰기를 막지는 않습니다. 보는 파일 목록은 `llmw memory`.

   | AI | 훅 | 시점 |
   | --- | --- | --- |
   | Claude Code | `Write`, `Edit`, `MultiEdit`의 `PreToolUse` | 쓰기 전 |
   | Codex (GPT) | `apply_patch`, `Bash`(`.md` 파일을 쓰는 명령만)의 `PreToolUse` | 쓰기 전 |
   | Gemini CLI | `write_file`, `replace`의 `AfterTool` | 쓴 직후 |
3. **메모만큼 쉬운 `llmw note`.** `llmw note "로컬 저장소는 SQLite" "파일 하나, 서버 없음."`은 초안 결정을, `--q`는 질문을 만듭니다. 나머지 템플릿 섹션은 나중에 채웁니다.

한계: llmw를 설치하는 것만으로는 훅이 생기지 않습니다. `llmw link`나 `llmw init`을 실행할 때 저장소에 들어갑니다 (예전 llmw로 연결한 저장소는 `llmw upgrade` 실행). 훅은 사용자 컴퓨터의 AI 도구가 쓰는 파일만 보므로 클라우드에 있는 메모리(claude.ai 프로젝트 메모리, ChatGPT 메모리)는 닿지 않습니다. 그때는 `AGENTS.md`의 규칙만 기댑니다.

---

## 대화 중 저장할 것 모으기

"그걸로 하자", "아니, 주간 말이야" 같은 결정은 대화 속에서 그냥 지나갑니다. llmw는 이런 말을 **후보**로만 모아 두고 끝날 때 한 번 묻습니다:

1. 훅이 사용자의 입력마다 결정·취향·바로잡은 말로 보이는 문장을 찾아 그대로 적습니다. AI 모델이 아니라 낱말 규칙이라 놓치는 말이 많고, 놓친 것은 AI가 `llmw keep add`로 더합니다. 물음, 코드, 긴 붙여넣기, 비밀번호나 키처럼 보이는 말은 담지 않습니다.
2. "오늘은 여기까지"처럼 말하면 AI가 번호 목록을 보여 줍니다.
3. 사용자가 고른 것만 그 말을 인용한 확정 결정이 됩니다(`llmw keep ok 1 3 --approved "1번이랑 3번 저장해"`). 나머지는 버리거나 남겨 둡니다. 남은 것은 다음 세션 시작에 개수를 한 줄로 알립니다.

후보는 문서가 아닙니다. `INDEX.md`, `find`, 저장 기록에 들어가지 않고 위키 안 `.llmw/keep.jsonl`에만 있습니다. 사용자의 말이 그대로 들어 있으니 위키를 git으로 관리한다면 이 파일을 `.gitignore`에 넣으세요. 끄려면 위키의 `.llmw/config`에 `keep: off`를 적습니다.

## 끝맺은 문서 안전장치

도구가 강제하는 유일한 규칙입니다.

상태가 `confirmed`, `done`, `answered`, `superseded`인 문서를 **끝맺은 문서**라고 합니다.

| 바꾸는 것 | 처리 |
| --- | --- |
| 뜻이나 상태가 바뀌는 변경 | AI가 먼저 사용자에게 묻고, 사용자의 말을 `--approved "..."`로 넘겨야 합니다. 없으면 `llmw`가 거부합니다 (종료 코드 4). |
| 표기 수정 (오탈자, 깨진 링크, 서식) | AI가 `llmw fix`로 고친 뒤 사용자에게 알립니다. 사용자는 `llmw ack <ID> all`로 확인합니다. |
| 모든 변경 | `history/<ID>.md`에 남아 `llmw history`로 보고 `llmw revert`로 되돌릴 수 있습니다. |

`llmw check`는 `llmw` 밖에서 이력 없이 고친 끝맺은 문서도 잡아내고, 해결될 때까지 `llmw save`는 멈춥니다.

---

## git 없이 저장하고 이력 관리하기

기획은 사용자 컴퓨터에만 있습니다. `llmw`는 git을 쓰지 않고 아무것도 올리지 않습니다.

- `llmw save`가 커밋 역할을 합니다: 위키를 검사하고 INDEX를 다시 만든 뒤, 바뀐 문서를 저장 하나로 `.llmw/saves/`(무엇이·언제·누가·왜)에 기록하고 내용은 `.llmw/objects/`(버전마다 한 번, 압축)에 둡니다.
- `llmw status`는 아직 저장 안 된 것, `llmw diff`는 바뀐 줄, `llmw log --saves`는 저장 목록을 보여줍니다.
- `llmw restore <ID> --save N`은 문서를 저장 N 때 상태로 되돌립니다 (지운 문서는 경로로). 끝맺은 문서는 여전히 사용자 허락이 필요합니다.
- 클라우드 AI 세션은 다른 곳의 사본이 아니라, 세션에 연결한 사용자 컴퓨터의 위키 폴더에서 작업합니다.
- 여러 AI 도구·세션이 같은 위키를 동시에 써도 됩니다. 쓰는 명령(`new`, `set`, `fix`, `save` 등)은 잠금 파일 `.llmw/lock`으로 차례를 지켜서 번호가 겹치거나 변경·이력이 사라지지 않습니다. 읽기는 기다리지 않고, 파일은 통째로 바뀌어서 읽는 쪽이 반쪽 문서를 보지 않습니다. 다른 `llmw`가 10초 넘게 위키를 쓰고 있으면 아무것도 쓰지 않고 종료 코드 5로 끝납니다. 다시 실행하면 됩니다.
- 위키가 llmw 소스 폴더 안에 있으면 `llmw save`가 거부하고, 이 저장소에 예시가 아닌 위키가 들어오면 테스트가 실패합니다. 기록이 실수로 공개 llmw 저장소에 섞이지 않게 하기 위해서입니다.

**이미 있는 문서로 시작하기.** 빈 위키로는 효과를 느끼기 어렵습니다. `llmw import ~/code/myapp`(폴더, `.md` 파일 하나, 또는 노션 "Markdown & CSV" 내보내기 `.zip`)은 어떤 문서를 만들지 보여 주고 계획 파일을 씁니다. 아직 아무것도 바뀌지 않습니다. 계획에서 줄마다 종류(spec, plan, adr, q, skip)·이름·제목을 바꿀 수 있고, `llmw import --apply`가 문서를 만듭니다. 원본 하나가 원문 그대로 SPEC 초안 하나가 되고, 파일끼리의 링크는 `[[ID]]`로, 이미지는 `assets/`로 복사됩니다. 그 뒤 원본마다 모든 줄을 새 문서에서 찾아 빠진 줄 수(0)를 보여 주고, 원본 → ID 대응표를 LOG 문서로 남깁니다. 원본은 읽기만 합니다. 각 문서의 TL;DR과 summary는 가져온 뒤 AI에게 맡기세요.

**git으로 관리하던 위키에서 옮기기.** 첫 `llmw save` 전에 `llmw import-git`을 한 번 실행하세요. 커밋 이력을 읽어 커밋마다 저장 하나로 남깁니다 (git은 읽기만 하고 원격은 건드리지 않음). 그 뒤 위키의 `.git` 폴더와 원격 사본은 원할 때 지우면 됩니다.

---

## 작성 규칙

어떤 AI가 읽어도 같은 뜻으로 읽히도록 씁니다. 전체 목록은 `llmw guide rules`, 요약하면:

- 문서 종류마다 섹션 이름과 순서 고정 (템플릿 사용)
- 한 문장에 사실 하나, 주어를 씀
- 다른 문서는 "위 결정"이 아니라 `[[ID]]`로 가리킴
- 절대 날짜만. "어제", "최근" 금지
- 결정 강도는 상태와 "한다 / 하지 않는다 / 선호한다"로만
- 버린 대안에는 항상 이유
- 사용자의 결정은 날짜와 원문 인용
- 평문 마크다운만

기계로 잴 수 있는 것은 `llmw check`가 경고합니다.

---

## 앞으로 할 일

- 로컬 LLM: 더 많은 에이전트 도구 (예: `llmw link --agents opencode`). 지금 되는 방법은 [로컬 LLM과 함께 쓰기](#로컬-llm과-함께-쓰기)
- Windows의 winget으로 설치: 릴리스마다 manifest를 이미 만들어 둡니다

---

## 기여

이슈와 PR을 환영합니다. 특히 각자의 AI 도구와 위키에서 써 본 경험을 알려 주세요. 이슈는 [버그 신고나 기능 요청 양식](https://github.com/jeongmisnu/llmw/issues/new/choose)으로 남겨 주시고, 큰 변경은 PR 전에 이슈로 먼저 맞춰 주세요. 이슈는 공개되므로 위키 문서나 기획 내용은 붙여 넣지 마세요. `main`에는 늘 마지막 릴리스의 코드가 있습니다. PR은 다음 릴리스를 모으는 `develop` 브랜치로 보내 주세요. 변경을 보내기 전에 `go vet ./... && go test ./...`를 돌려 주세요. 번역도 환영합니다. 고치는 법과 새 언어를 더하는 법은 [TRANSLATING.ko.md](TRANSLATING.ko.md)에 있습니다. `llmw`는 Go 표준 라이브러리만 씁니다. 이 원칙은 지켜 주세요.

## 라이선스

[MIT](LICENSE)

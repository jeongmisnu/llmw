# 훅

[English](hooks.md) | **한국어**

훅은 AI 도구가 정해진 때에 스스로 실행하는 짧은 명령입니다. llmw는 훅을 써서 "먼저 위키 읽어", "이 문서는 그 스킬로 봐" 같은 말을 사용자가 매번 하지 않아도 되게 합니다. llmw 훅은 AI가 읽는 글을 더하기만 합니다. AI를 막거나 도구를 멈추거나 파일을 바꾸지 않습니다.

### llmw가 설치하는 훅

| 훅 | 실행되는 때 | 하는 일 |
| --- | --- | --- |
| 세션 시작 | 세션을 시작하거나 이어 할 때 | `llmw context`를 실행해 요약(확정된 결정, 진행 중인 일, 열린 질문)을 AI에게 넘김 |
| 스킬 알림 | AI가 파일을 읽거나 고치기 직전 (Gemini CLI는 직후) | 그 파일이 [스킬이 등록된](documents.ko.md#문서별-스킬) 위키 문서면 그 스킬을 불러오라고 알림. 한 세션에서 문서마다 한 번 |
| 메모리 알림 | AI가 `CLAUDE.md`, `GEMINI.md` 같은 AI 메모리 파일에 쓰기 직전 (Gemini CLI는 직후) | 기획과 결정은 메모리가 아니라 위키에 쓰라고 알림. [기획을 AI 메모리 대신 위키에](ai-tools.ko.md#기획을-ai-메모리-대신-위키에) 참고 |

`llmw link`와 `llmw init`은 고른 AI 도구마다 이 훅을 코드 저장소에 씁니다. `llmw init --wiki`로 만든 새 위키에도 들어가서, 위키 폴더 자체에서 연 세션도 위키 요약으로 시작합니다. 전에 만든 위키라면 위키 안에서 `llmw init --hooks`를 실행하세요.

| AI 도구 | 훅 파일 | 세션 시작 | 스킬·메모리 알림 | 처음 쓰기 전에 |
| --- | --- | --- | --- | --- |
| Claude Code | `.claude/settings.json` | `SessionStart` | `Read`, `Edit`, `MultiEdit`, `Write`, `Bash`의 `PreToolUse` (메모리: `Write`, `Edit`, `MultiEdit`) | 할 일 없음 |
| Codex | `.codex/hooks.json` | `SessionStart` | `Bash`, `apply_patch`의 `PreToolUse` (메모리도) | **프로젝트를 신뢰하고, `/hooks`에서 훅을 확인해 신뢰**. 그 전에는 Codex가 건너뜀 |
| Gemini CLI | `.gemini/settings.json` | `SessionStart` (이름 `llmw-context`, JSON 출력) | `read_file`, `read_many_files`, `write_file`, `replace`, `run_shell_command`의 `AfterTool` (이름 `llmw-skill`. 메모리: `write_file`, `replace`) | 새로 생기거나 바뀐 프로젝트 훅은 Gemini가 실행 전에 경고함. 허용하면 됨 |

훅 하나는 최대 10초까지 돕니다. 그 파일의 다른 내용과 사용자가 넣은 훅은 그대로 둡니다. llmw는 자기 항목(명령에 `context --hook`, `skill --hook`, `memory --hook`이 든 것)만 넣거나 바꿉니다.

### 훅이 llmw를 찾아야 합니다

훅 파일에는 llmw 경로가 적혀 있지 않아서, 어느 컴퓨터에서나 같은 파일이 동작합니다. 훅은 아래 순서로 llmw를 찾아 처음 찾은 것을 실행합니다:

| 훅이 도는 곳 | 찾는 순서 |
| --- | --- |
| macOS, Linux, Git Bash가 있는 Windows의 Claude Code | `PATH`의 `llmw` → 저장소 옆 폴더의 `llm-wiki/cli/bin/llmw` → `~/llm-wiki/cli/bin/llmw` → `/home/user/llm-wiki/cli/bin/llmw`, `/home/claude/llm-wiki/cli/bin/llmw` (클라우드 세션) |
| Windows PowerShell (Gemini CLI, Git Bash가 없는 Claude Code) | `PATH`의 `llmw` → `..\llm-wiki\cli\bin`과 `~\llm-wiki\cli\bin`의 `llmw-windows-amd64.exe` (또는 `-arm64`) |
| Windows의 Codex (명령 프롬프트) | `PATH`의 `llmw`만 |
| 위키 폴더 안 | 위키의 `cli/bin/llmw` (Windows의 Codex는 `cli\bin\llmw.cmd`), 그다음 `PATH`의 `llmw` |

**어디서나 동작하는 가장 간단한 방법은 `llmw`를 `PATH`에 두는 것입니다.** 위키가 다른 곳(외장 디스크 등)에 있고 llmw가 `PATH`에 없으면, 코드 저장소의 훅은 아무것도 찾지 못합니다. `cli/bin` 자리는 Go가 없는 컴퓨터(클라우드 세션 등)를 위한 것입니다. llmw 소스에서 `./vendor.sh <위키-폴더>`를 실행하면 그곳에 바이너리가 들어갑니다.

llmw가 실행되면 위키는 평소처럼 찾습니다 ([llmw가 위키를 찾는 순서](usage.ko.md#llmw가-위키를-찾는-순서) 참고). `.llmw-link`가 없는 코드 저장소에서는 세션 시작 훅이 아무것도 넣지 않습니다.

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

llmw 자기 훅 항목만 바꾸고 다른 훅과 설정은 그대로 둡니다 ([llmw 업데이트](install.ko.md#llmw-업데이트) 참고). 그다음:

- 새 세션을 엽니다 (AI 도구는 세션을 시작할 때 훅 파일을 읽습니다)
- Codex: `/hooks`에서 바뀐 훅을 다시 신뢰합니다. 그 전에는 바뀐 훅을 건너뜁니다
- Gemini CLI: 바뀐 훅을 경고하면 허용합니다
- 바뀐 훅 파일을 커밋해 다른 사용자도 받게 합니다

훅이 생기기 전에 만든 위키에는 `upgrade`가 고칠 훅 파일이 없습니다. 그 위키 안에서 `llmw init --hooks`를 한 번 실행하세요.

### 훅 지우기

코드 저장소에서 `llmw unlink`를 실행하면 `.llmw-link`, `AGENTS.md`의 llmw 블록, llmw가 넣은 포인터, 세 훅 파일의 llmw 항목이 지워집니다. llmw가 만들었고 다른 내용이 없는 훅 파일은 파일째 지웁니다. 사용자가 넣은 훅은 남습니다.

위키 폴더에는 지우는 명령이 없습니다. 세 훅 파일을 열어 명령에 `llmw`가 든 항목을 지우세요 (다른 내용이 없으면 파일을 지워도 됩니다). 지우지 않고 잠시 끄려면 AI 도구에서 끕니다. 예: Gemini CLI의 `/hooks disable llmw-context`.

`llmw help hooks`로 이 절의 짧은 판을 볼 수 있습니다.

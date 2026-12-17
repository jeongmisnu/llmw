# AI 도구: 로컬 LLM, MCP, 스킬, 메모리

[English](ai-tools.md) | **한국어**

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

**플러그인으로.** 이 저장소는 플러그인 마켓이기도 합니다. `llmw` 플러그인은 스킬, [`llmw mcp`](#셸이-없는-앱-llmw-mcp) 서버, [훅](hooks.ko.md#훅)을 묶어서 한 번 설치로 셋을 모두 넣습니다. `llmw` 프로그램은 들어 있지 않으니 먼저 [llmw를 설치](install.ko.md#설치)해 `PATH`에 두세요.

```sh
# Claude Code
claude plugin marketplace add jeongmisnu/llmw
claude plugin install llmw@llmw

# Codex
codex plugin marketplace add jeongmisnu/llmw
```

플러그인은 llmw와 같은 방법(`.llmw-link`, 그다음 기본 위키)으로 위키와 프로젝트를 찾습니다. `llmw link`로 llmw 훅이 이미 들어간 저장소에서는 같은 말을 두 번 하지 않도록 플러그인 훅이 조용히 있습니다. Codex 플러그인에는 스킬과 MCP 서버가 들어 있고, Codex 훅은 `llmw link`가 넣습니다.

브라우저의 채팅 앱(claude.ai, ChatGPT)은 사용자 컴퓨터의 위키에 닿지 못해서 아직 플러그인 대상이 아닙니다.

---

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

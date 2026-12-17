# llmw 설치와 업데이트

[English](install.md) | **한국어**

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

베타를 포함한 가장 새 릴리스를 설치합니다. 버전을 고르려면 `LLMW_VERSION`을 정합니다 (`curl ... | LLMW_VERSION=v0.1.0-beta.2 sh`, PowerShell은 먼저 `$env:LLMW_VERSION='v0.1.0-beta.2'`). `LLMW_INSTALL_DIR`로 설치 폴더를 바꿉니다. 폴더가 `PATH`에 없으면 더할 한 줄을 보여 줍니다. 실행 전에 두 스크립트를 읽어 볼 수 있습니다: [install.sh](../install.sh), [install.ps1](../install.ps1).

**Homebrew** (macOS·Linux): `brew install jeongmisnu/tap/llmw`, 업데이트는 `brew upgrade llmw`.

**파일 직접 받기.** [Releases 페이지](https://github.com/jeongmisnu/llmw/releases)의 릴리스마다 macOS·Linux·Windows용 파일과, 파일을 확인하는 `SHA256SUMS`가 있습니다. **Pre-release** 표시가 붙은 릴리스는 베타입니다.

1. 컴퓨터에 맞는 파일을 고릅니다: `llmw-darwin-arm64` (Apple 실리콘 Mac), `llmw-darwin-amd64` (Intel Mac), `llmw-linux-amd64`, `llmw-linux-arm64`, `llmw-windows-amd64.exe` (대부분의 Windows PC), `llmw-windows-arm64.exe`.
2. 이름을 `llmw`(Windows는 `llmw.exe`)로 바꿔 `PATH`에 있는 폴더에 둡니다. 그래야 [훅](hooks.ko.md#훅)이 찾을 수 있습니다.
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

`llmw`는 이제까지 써 넣은 그 글의 모든 판을 갖고 있어, 지금 글이 그 판 중 하나와 글자까지 같을 때만 바꿉니다. 사용자나 다른 AI가 손댔거나 `<!-- llmw -->` 표시의 짝이 맞지 않으면 파일을 그대로 두고 알립니다. `llmw upgrade --show`로 새 글을 보고 손으로 합치면 됩니다. 블록 밖의 글은 건드리지 않고, `llmw link`도 같은 규칙을 따릅니다. 글이 옛 판이면 `llmw context`가 한 줄로 알려 줍니다. 연결된 저장소마다 한 번씩 실행합니다.

버전 번호는 [유의적 버전(SemVer)](https://semver.org/lang/ko/)을 따릅니다. 1.0.0부터는 같은 주 번호 안에서 세 가지를 지킵니다: 위키 파일, AI 도구가 쓰는 명령과 옵션(`context`, `find`, `show`, `new`, `set`, `fix`, `save`, `guide`), `<!-- llmw -->` 블록. 위키는 `.llmw/config`에 파일 형식을 적어 둡니다(`format: 1`, 이 줄이 없는 위키는 형식 1). 나중에 새 `llmw`가 형식을 바꾸면, 옛 `llmw`(다른 컴퓨터나 AI 도구 안의 것)는 그 위키를 읽기만 하고 업데이트하기 전까지 고치지 않습니다. 릴리스마다 이전 릴리스로 만든 위키로 시험합니다. 뷰어 설정 화면에서 버튼을 누르면 새 릴리스가 있는지 확인합니다.

`upgrade`는 훅도 새 판으로 맞춥니다. 새 `llmw`는 훅을 더하거나([메모리 알림](ai-tools.ko.md#기획을-ai-메모리-대신-위키에) 등) 훅 명령을 바꿀 수 있는데, `link`가 써 넣은 설정 파일은 저절로 바뀌지 않습니다. `upgrade`는 llmw가 넣은 훅 항목만 새로 씁니다. 대상은 `.llmw-link`의 AI 도구와 설정에 이미 llmw 훅이 있는 도구이고, 위키에서는 이미 훅이 있는 도구만입니다. 사용자의 다른 훅과 설정은 그대로입니다. 훅이 옛 판이면 `llmw context`가 한 줄로 알려 줍니다. Codex는 바뀐 훅을 `/hooks`에서 다시 신뢰해야 합니다.

한 줄 설치로 설치했다면 같은 줄을 다시 실행한 뒤, 연결한 저장소마다 `llmw upgrade`를 한 번 실행합니다.

`go install`로 설치했다면 업데이트는 이렇게 합니다.

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest
cd ~/code/myapp && llmw upgrade   # 연결된 저장소마다 한 번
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

세션 시작 훅도 Windows에서 동작합니다 ([훅](hooks.ko.md#훅) 참고).

### 0.1.0-beta.1 이전 버전을 썼다면

그때의 `llmw sync`는 `git pull`과 `git push`를 실행해서, 원격이 있는 위키는 그 원격에 올라갔습니다. 이제 그러지 않습니다. `llmw sync`는 없어졌고 `llmw save`는 이 컴퓨터 밖으로 나가지 않습니다. 위키에 원격이 있는지 확인하고(`git -C <위키> remote -v`), 원하지 않았다면 원격이나 원격 사본을 정리한 뒤, `llmw import-git`을 한 번 실행해 이력을 옮기세요.

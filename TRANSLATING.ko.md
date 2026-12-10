# llmw 번역하기

[English](TRANSLATING.md) | **한국어**

`llmw`는 도움말, 메시지, 오류, 웹 뷰어를 사용자의 언어로 보여줍니다.
원문은 영어이고, 다른 언어는 평문 파일 몇 개에 들어 있습니다.
그래서 Go 코드를 건드리지 않고 번역을 고치거나 새 언어를 더할 수 있습니다.

## 번역하는 것

| 부분 | 번역 | 위치 |
| --- | --- | --- |
| 도움말 (`llmw help`, `llmw <명령> --help`) | 함 | `internal/app/help/<언어>/` |
| 메시지, 경고, 오류 | 함 | `internal/i18n/locales/<언어>.po` |
| 웹 뷰어 (`llmw serve`) | 함 | `internal/i18n/locales/<언어>.po` |
| AI용 가이드(`llmw guide`), 세션 시작 맥락(`llmw context`) | 아직 | `internal/app/guide/`, `internal/app/context.go` |
| llmw가 위키에 쓰는 것 (템플릿, `INDEX.md`, 수정 이력, `AGENTS.md` 블록) | 아직 | `internal/wiki/`, `example/` |

아래 두 줄은 사용자가 아니라 위키에 딸린 것입니다. 여러 사용자가 함께 쓰는 위키의 문서 형식이
사용자마다 언어에 따라 바뀌면 안 됩니다. 나중에 위키별 언어 설정으로 다룰 예정이니 지금은 그대로 둡니다.

## 언어를 정하는 순서

처음 정해진 것을 씁니다.

1. `--lang <코드>`
2. 환경 변수 `LLMW_LANG`
3. `~/.config/llmw/config` (또는 `$XDG_CONFIG_HOME/llmw/config`)의 `lang: <코드>` 줄
4. 시스템 로캘: `LC_ALL`, `LC_MESSAGES`, `LANG` (`ko_KR.UTF-8` → `ko`)
5. 영어

언어 코드는 두 글자 [ISO 639-1](https://en.wikipedia.org/wiki/List_of_ISO_639-1_codes) 코드입니다 (`ko`, `ja`, `de`).
`internal/i18n/locales/<코드>.po`가 있으면 지원하는 언어입니다.
`llmw where`가 지금 쓰는 언어와 그 근거를 보여줍니다.

## 파일

```
internal/i18n/
  i18n.go              언어 고르기, 메시지 찾기 (T)
  locales/ko.po        한국어 메시지
internal/app/help/
  en/overview.txt      llmw help
  en/commands.txt      llmw help <명령>, 명령마다 한 부분
  ko/overview.txt
  ko/commands.txt
```

### 메시지 파일 (`locales/<언어>.po`)

gettext PO 형식의 작은 부분집합입니다. 항목마다 영어 메시지와 번역을 짝짓습니다.

```po
# 주석
msgid "%s: no history\n"
msgstr "%s: 이력 없음\n"
```

- `msgid`는 코드에 있는 영어 글 그대로입니다. `.po` 파일에서 고치지 않습니다.
- `msgstr`이 번역입니다. 문자열은 Go 이스케이프(`\n`, `\"`, `\t`)를 씁니다.
  긴 문자열은 따옴표 문자열만 있는 다음 줄로 이어 쓸 수 있습니다.
- printf 동사(`%s`, `%d`, `%q`, `%v`, `%w`)를 모두, 같은 개수로 남깁니다.
  동사의 순서도 영어와 같아야 합니다. 필요하면 문장을 동사 순서에 맞춰 다시 짭니다.
- 앞뒤 공백과 `\n`을 그대로 둡니다. 메시지를 이어 붙이는 곳이 많습니다.
- 명령 이름, 옵션, 파일 이름, ID, 백틱 안의 글은 바꾸지 않습니다
  (`llmw sync`, `--approved`, `PROJECT.md`, `ADR-0001`).
- `msgstr ""`(빈 값)은 "아직 번역 안 함"입니다. llmw는 영어를 보여줍니다.
- 번역할 말이 없는 사용법 줄(`check [--strict]`)은 그대로 옮겨 적습니다.

### 도움말 파일 (`help/<언어>/`)

`overview.txt`는 `llmw help`의 글입니다. `commands.txt`는 명령마다 한 부분이고,
각 부분은 `== <명령>` 줄로 시작합니다. `== lang`은 명령이 아니라 도움말 주제입니다.

- 설명을 번역합니다. 첫 줄 모양 `llmw <명령> — <한 줄 설명>`은 지킵니다.
- `overview.txt`의 명령 줄은 공백 두 칸, 명령 이름, 공백 한 칸으로 시작해야 합니다. 테스트가 이 모양을 읽습니다.
- 명령 사용법 줄에 있는 옵션(`--full`, `--approved` 등)을 모두 설명에 남깁니다.
- 도움말 파일이 없는 언어, 또는 빠진 부분은 영어로 보여줍니다.

## 새 언어 더하기

일본어(`ja`)를 더한다면:

1. 한국어 파일을 복사해 번역을 비웁니다.
   ```sh
   sed 's/^msgstr ".*"$/msgstr ""/' internal/i18n/locales/ko.po > internal/i18n/locales/ja.po
   ```
   (여러 줄로 된 `msgstr`은 이어진 줄을 손으로 지웁니다.)
2. `msgstr`을 모두 채웁니다.
3. `internal/app/help/en/`을 `internal/app/help/ja/`로 복사해 두 파일을 번역합니다.
4. 모든 `help/<언어>/commands.txt`의 `== lang` 부분 `언어:` 줄과 `README.md`, `README.ko.md`의 언어 안내에 새 언어를 적습니다.
5. 아래 검사를 돌리고 직접 실행해 봅니다: `go run ./cmd/llmw --lang ja help`.

Go 코드는 바꾸지 않아도 됩니다. `.po` 파일과 도움말 폴더는 빌드할 때 바이너리에 들어갑니다.

## 코드에서 메시지를 바꾸거나 더할 때

사용자에게 무언가를 출력하는 Go 코드를 쓸 때:

- 메시지는 영어로 쓰고 `T(...)`로 감쌉니다. 안에는 상수 문자열을 넣습니다.
  ```go
  fmt.Fprintf(e.Out, T("%s: fixed%s\n"), ref, tag)
  return e.fail(fmt.Errorf(T("%s not found"), id))
  return e.fail(errors.New(T("id cannot be changed")))
  ```
  `T`는 패키지마다 있고(`internal/app/i18n.go` 등) `i18n.T`를 부릅니다.
- `register(...)`의 `usage:`, `summary:`는 출력할 때 번역합니다. 영어로 씁니다.
- 뷰어 템플릿에서는 `{{t "글"}}`, 숫자가 들어가면 `{{printf (t "%d item(s)") .N}}`을 씁니다.
- `T`는 출력할 때 부릅니다. 패키지 수준 `var`에서 부르면 안 됩니다. 언어는 llmw가 시작할 때 정해지고, 패키지 변수는 그 전에 정해집니다.
- 위키 파일에 쓰는 글과 AI만 읽는 글은 번역하지 않습니다 (위의 표).
- 새 영어 메시지와 그 번역을 모든 `locales/<언어>.po`에 더합니다.
  영어 메시지를 바꾸면 모든 `.po` 파일의 `msgid`도 바꿉니다. 번역을 직접 고칠 수 없으면 `msgstr`을 비워 둡니다 (영어로 보임).
- 명령의 도움말을 더하거나 바꾸면 모든 `help/<언어>/` 폴더를 함께 고칩니다.

## 검사

```sh
go vet ./... && go test ./...
```

다음일 때 테스트가 실패합니다.

- `.po` 파일을 읽을 수 없거나, 같은 `msgid`가 두 번 있음
- `T(...)`로 감싼 메시지, `usage:`/`summary:` 문자열, 템플릿의 `{{t "..."}}`에 어떤 `.po` 파일의 번역이 없음
- `.po` 파일에 코드가 더는 쓰지 않는 `msgid`가 있음
- 번역의 printf 동사가 영어와 다름
- 어떤 언어의 도움말에 명령, 명령의 옵션, 영어에 있는 부분이 빠짐
- `llmw --lang en help`에 한국어가 보임

출력을 보려면 작업 중인 언어로 llmw를 실행합니다.

```sh
go run ./cmd/llmw --lang ko help sync
go run ./cmd/llmw --lang ko --wiki example status
go run ./cmd/llmw --lang ko --wiki example serve --open
```

## 문체

- 개발자가 아니라 사용자에게 쓰듯 짧고 쉬운 문장으로 씁니다.
- "사람"이 아니라 "사용자"라고 씁니다 (영어 the user).
- llmw의 개념은 도움말이 이미 쓰는 말을 따릅니다 (끝맺은 문서, 표기 수정, 범위, 머리말). 같은 개념은 어디서나 같은 이름이어야 합니다.

# 브라우저로 위키 보기

[English](viewer.md) | **한국어**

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

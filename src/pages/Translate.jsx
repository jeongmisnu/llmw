import { T, useLang } from '../i18n.jsx';
import { REPO } from '../Layout.jsx';
import { CopyTerm, Term, C, G } from '../ui.jsx';

const SIDE = [
  ['now', 'Languages today', '지금 지원하는 언어'],
  ['easy', 'Without writing code', '코드 없이 돕기'],
  ['ai', 'Let your AI translate', 'AI에게 맡기기'],
  ['parts', 'What gets translated', '번역할 것'],
  ['fix', 'Fix a translation', '번역 고치기'],
  ['add', 'Add a language', '새 언어 더하기'],
  ['rules', 'Rules for translators', '번역 규칙'],
  ['site', 'Translate this website', '이 사이트 번역하기'],
  ['send', 'Send your translation', '번역 보내기'],
];

const YES = <G>✓</G>;

const STATUS = [
  // language, messages + viewer, help, wiki pack, website
  ['English', '영어', <T en="source" ko="원문" />, <T en="source" ko="원문" />, <T en="source" ko="원문" />, <T en="source" ko="원문" />],
  ['Korean', '한국어', YES, YES, YES, YES],
];

const PARTS = [
  ['Help', '도움말', <><code>llmw help</code>, <code>llmw &lt;command&gt; --help</code></>, 'internal/app/help/<lang>/'],
  ['Messages, warnings, errors', '메시지, 경고, 오류', <T en="What llmw prints in the terminal" ko="llmw가 터미널에 출력하는 글" />, 'internal/i18n/locales/<lang>.po'],
  ['Web viewer', '웹 뷰어', <code>llmw serve</code>, 'internal/i18n/locales/<lang>.po'],
  ['Wiki pack', '위키 묶음', <T en="Document templates, the AI guide, the wiki entry file" ko="문서 템플릿, AI용 안내, 위키 진입 파일" />, 'internal/i18n/content/<lang>/'],
  ['Short wiki texts', '위키의 짧은 글', <T en={<><code>INDEX.md</code>, change history, the session start summary</>} ko={<><code>INDEX.md</code>, 수정 이력, 세션 시작 요약</>} />, 'internal/i18n/content/<lang>/wiki.po'],
];

const REQUEST = {
  en: `In this llmw repository, add a translation into <your language>.
Follow TRANSLATING.md: translate internal/i18n/locales/<code>.po,
internal/app/help/<code>/ and, if you can, the wiki pack in
internal/i18n/content/<code>/. Keep every %s, %d, command name,
option and file name as it is. Then run
  go vet ./... && go test ./...
and fix what fails. Show me the parts you were unsure about.`,
  ko: `이 llmw 저장소에 <내 언어> 번역을 더해 줘.
TRANSLATING.md를 따라 internal/i18n/locales/<코드>.po,
internal/app/help/<코드>/, 가능하면 위키 묶음
internal/i18n/content/<코드>/까지 번역해 줘. %s, %d, 명령 이름,
옵션, 파일 이름은 그대로 둬. 그다음
  go vet ./... && go test ./...
를 돌려서 실패하는 걸 고치고, 확신이 없었던 부분을 보여 줘.`,
};

const RULES = [
  ['Write for users, not developers: short, plain sentences.', '개발자가 아니라 사용자를 위해, 짧고 쉬운 문장으로 씁니다.'],
  [<>Keep every <code>%s</code>, <code>%d</code>, <code>%q</code>, <code>%v</code> and <code>%w</code>, the same number of each, in the same order.</>,
    <><code>%s</code>, <code>%d</code>, <code>%q</code>, <code>%v</code>, <code>%w</code>는 개수와 순서를 그대로 둡니다. 필요하면 문장을 그 순서에 맞게 바꿉니다.</>],
  [<>Keep spaces and <code>\n</code> at the start and end of a message: messages are often joined together.</>,
    <>메시지 앞뒤의 공백과 <code>\n</code>은 그대로 둡니다. 메시지끼리 이어 붙는 경우가 많습니다.</>],
  [<>Keep command names, options, file names, IDs and anything in backticks as they are (<code>llmw save</code>, <code>--approved</code>, <code>ADR-0001</code>).</>,
    <>명령 이름, 옵션, 파일 이름, ID, 백틱 안의 글은 번역하지 않습니다(<code>llmw save</code>, <code>--approved</code>, <code>ADR-0001</code>).</>],
  [<>Never change a <code>msgid</code>. It is the English text exactly as it is in the code.</>,
    <><code>msgid</code>는 바꾸지 않습니다. 코드에 있는 영어 원문 그대로입니다.</>],
  [<>Leave <code>msgstr ""</code> empty when you are not sure. llmw then shows the English text.</>,
    <>확신이 없으면 <code>msgstr ""</code>를 비워 둡니다. 그러면 llmw는 영어 원문을 보여 줍니다.</>],
  ['Say "the user", not "the human" or "a person". Use one word for one idea everywhere.',
    '"사람" 대신 "사용자"라고 씁니다. 같은 개념에는 어디서나 같은 말을 씁니다(끝맺은 문서, 표기 수정, 범위, 머리말).'],
  ['Keep the AI guide and rules short: the AI reads them, and every line costs tokens.',
    'AI용 안내와 규칙은 짧게 씁니다. AI가 읽는 글이라 줄마다 토큰이 듭니다.'],
];

export default function Translate() {
  const { lang } = useLang();
  return (
    <>
      <div className="phead"><div className="in">
        <h1><T en="Help translate llmw" ko="llmw 번역에 참여하기" /></h1>
        <p className="lead"><T
          en="llmw speaks English and Korean today. Every other language lives in plain text files, so you can fix a translation or add your language without knowing Go."
          ko="llmw는 지금 영어와 한국어를 지원합니다. 다른 언어는 모두 평범한 텍스트 파일에 들어가므로, Go를 몰라도 번역을 고치거나 내 언어를 더할 수 있습니다." /></p>
      </div></div>

      <div className="in docs">
        <nav className="side" aria-label="On this page">
          <b><T en="On this page" ko="이 페이지" /></b>
          {SIDE.map(([id, en, ko]) => <a key={id} href={`#${id}`}><T en={en} ko={ko} /></a>)}
        </nav>

        <article className="doc">
          <h2 id="now"><T en="Languages today" ko="지금 지원하는 언어" /></h2>
          <div className="tbl"><table>
            <thead><tr>
              <th><T en="Language" ko="언어" /></th>
              <th><T en="Messages and viewer" ko="메시지와 뷰어" /></th>
              <th><T en="Help" ko="도움말" /></th>
              <th><T en="Wiki pack" ko="위키 묶음" /></th>
              <th><T en="This website" ko="이 사이트" /></th>
            </tr></thead>
            <tbody>
              {STATUS.map(([en, ko, ...cells]) => (
                <tr key={en}><td><T en={en} ko={ko} /></td>{cells.map((c, i) => <td key={i}>{c}</td>)}</tr>
              ))}
            </tbody>
          </table></div>
          <p className="mute"><T
            en="A user picks the language of messages and help; each wiki has its own language for what llmw writes into it. A missing translation simply shows the English text."
            ko="메시지와 도움말의 언어는 사용자가 고르고, llmw가 위키에 쓰는 글의 언어는 위키마다 정합니다. 번역이 빠진 곳은 영어 원문이 나옵니다." /></p>

          <h2 id="easy"><T en="Without writing code" ko="코드 없이 돕기" /></h2>
          <p><T
            en="Spotted an awkward or wrong translation, or want llmw in your language? Open an issue on GitHub. Say which language, what llmw showed (a screenshot is fine) and what it should say."
            ko="어색하거나 틀린 번역을 봤거나, llmw를 내 언어로 쓰고 싶다면 GitHub에 이슈를 남겨 주세요. 어떤 언어인지, llmw가 무엇을 보여 줬는지(스크린샷도 좋습니다), 어떻게 바뀌어야 하는지 적어 주면 됩니다." /></p>
          <p><a className="btn" href={`${REPO}/issues/new`}><T en="Open an issue" ko="이슈 남기기" /></a></p>

          <h2 id="ai"><T en="Let your AI translate" ko="AI에게 맡기기" /></h2>
          <p><T
            en={<>An AI coding tool can do most of the work, and you review the wording. Get a copy of the llmw source (<code>git clone {REPO}</code>), open your AI tool in that folder and paste this, with your language filled in:</>}
            ko={<>번역 작업 대부분은 AI 코딩 도구가 할 수 있고, 사용자는 표현만 검토하면 됩니다. llmw 소스를 받아(<code>git clone {REPO}</code>) 그 폴더에서 AI 도구를 열고, 언어 이름을 채워 아래 글을 붙여 넣으세요.</>} />
          </p>
          <CopyTerm label={<T en="Copy this request" ko="요청 글 복사" />}>{REQUEST[lang] ?? REQUEST.en}</CopyTerm>
          <p className="mute"><T
            en="A native speaker's review is what makes a translation good. Read the result in llmw itself before you send it (see below)."
            ko="번역의 질은 그 언어를 쓰는 사용자의 검토로 정해집니다. 보내기 전에 llmw에서 직접 결과를 읽어 보세요(아래 참고)." /></p>

          <h2 id="parts"><T en="What gets translated" ko="번역할 것" /></h2>
          <p><T
            en="English is the source. Each part is a text file inside the llmw source; <lang> is a two-letter language code such as ja or de."
            ko="원문은 영어입니다. 각 부분은 llmw 소스 안의 텍스트 파일이고, <lang>은 ja, de 같은 두 글자 언어 코드입니다." /></p>
          <div className="tbl"><table>
            <thead><tr><th><T en="Part" ko="부분" /></th><th><T en="What it is" ko="무엇인가" /></th><th><T en="File" ko="파일" /></th></tr></thead>
            <tbody>
              {PARTS.map(([en, ko, what, file]) => (
                <tr key={en}><td><T en={en} ko={ko} /></td><td>{what}</td><td><code>{file}</code></td></tr>
              ))}
            </tbody>
          </table></div>

          <h2 id="fix"><T en="Fix a translation" ko="번역 고치기" /></h2>
          <p><T
            en={<>Messages are in <code>.po</code> files. Each entry maps the English text to its translation. Find the English text, change only the line under it:</>}
            ko={<>메시지는 <code>.po</code> 파일에 있습니다. 항목마다 영어 원문과 번역이 짝지어 있습니다. 영어 원문을 찾아서 그 아래 줄만 고치세요.</>} /></p>
          <Term>
            <C># internal/i18n/locales/ko.po</C>{'\n'}
            msgid "%s: no history\n"{'\n'}
            msgstr <G>"%s: 이력 없음\n"</G>
          </Term>
          <p><T
            en={<>Help text is in <code>internal/app/help/&lt;lang&gt;/overview.txt</code> and <code>commands.txt</code>, one section per command starting with <code>== &lt;command&gt;</code>. Translate the sentences and keep the command lines and options as they are.</>}
            ko={<>도움말은 <code>internal/app/help/&lt;lang&gt;/overview.txt</code>와 <code>commands.txt</code>에 있고, 명령마다 <code>== &lt;명령&gt;</code> 줄로 시작하는 구역이 있습니다. 문장만 번역하고 명령 줄과 옵션은 그대로 둡니다.</>} /></p>

          <h2 id="add"><T en="Add a language" ko="새 언어 더하기" /></h2>
          <p><T en="Say you are adding Japanese (ja). Nothing in the Go code needs to change." ko="일본어(ja)를 더한다고 해 보겠습니다. Go 코드는 한 줄도 바꿀 필요가 없습니다." /></p>
          <ol>
            <li><T
              en={<>Make <code>internal/i18n/locales/ja.po</code> from the Korean file with the translations cleared, then fill in every <code>msgstr</code>.</>}
              ko={<>한국어 파일에서 번역을 비운 <code>internal/i18n/locales/ja.po</code>를 만들고, <code>msgstr</code>를 모두 채웁니다.</>} /></li>
            <li><T
              en={<>Copy <code>internal/app/help/en/</code> to <code>internal/app/help/ja/</code> and translate both files.</>}
              ko={<><code>internal/app/help/en/</code>을 <code>internal/app/help/ja/</code>로 복사해 두 파일을 번역합니다.</>} /></li>
            <li><T
              en={<>Optional but welcome: copy the wiki pack <code>internal/i18n/content/en/</code> to <code>content/ja/</code>, translate it, and make <code>wiki.po</code> from the Korean one. Section names in the templates must match <code>wiki.po</code>.</>}
              ko={<>선택이지만 환영합니다: 위키 묶음 <code>internal/i18n/content/en/</code>을 <code>content/ja/</code>로 복사해 번역하고, 한국어 것을 바탕으로 <code>wiki.po</code>를 만듭니다. 템플릿의 섹션 이름은 <code>wiki.po</code>와 같아야 합니다.</>} /></li>
            <li><T
              en={<>Add the language to the <code>Languages:</code> line in the <code>== lang</code> section of every help folder, and to the language notes of both READMEs.</>}
              ko={<>모든 도움말 폴더의 <code>== lang</code> 구역 <code>Languages:</code> 줄과 두 README의 언어 안내에 새 언어를 더합니다.</>} /></li>
            <li><T en="Check it and look at the result:" ko="검사하고 결과를 직접 봅니다." /></li>
          </ol>
          <Term>
            <C># the checks fail on a missing message, a changed %s, a missing help section...</C>{'\n'}
            go vet ./... &amp;&amp; go test ./...{'\n\n'}
            <C># read your translation in llmw itself</C>{'\n'}
            go run ./cmd/llmw --lang ja help{'\n'}
            go run ./cmd/llmw --lang ja init --wiki /tmp/ja-wiki
          </Term>

          <h2 id="rules"><T en="Rules for translators" ko="번역 규칙" /></h2>
          <ul>{RULES.map(([en, ko], i) => <li key={i}><T en={en} ko={ko} /></li>)}</ul>

          <h2 id="site"><T en="Translate this website" ko="이 사이트 번역하기" /></h2>
          <p><T
            en={<>This website lives in the <code>gh-pages</code> branch of the same repository. Add your language to <code>LANGS</code> in <code>src/i18n.jsx</code>, then give each text a prop with your language code next to <code>en</code> and <code>ko</code>. Texts you have not translated yet show in English.</>}
            ko={<>이 사이트는 같은 저장소의 <code>gh-pages</code> 브랜치에 있습니다. <code>src/i18n.jsx</code>의 <code>LANGS</code>에 언어를 더하고, 글마다 <code>en</code>, <code>ko</code> 옆에 그 언어 코드의 값을 넣으면 됩니다. 아직 번역하지 않은 글은 영어로 나옵니다.</>} /></p>
          <Term>
            &lt;T en="Get started" ko="시작하기" <G>ja="はじめる"</G> /&gt;
          </Term>
          <p className="mute"><T
            en={<>Run <code>npm install</code> and <code>npm run dev</code> to see it, and <code>npm run build</code> before you commit.</>}
            ko={<><code>npm install</code>, <code>npm run dev</code>로 확인하고, 커밋 전에 <code>npm run build</code>를 실행하세요.</>} /></p>

          <h2 id="send"><T en="Send your translation" ko="번역 보내기" /></h2>
          <ol>
            <li><T en="Fork the repository on GitHub and make your changes there." ko="GitHub에서 저장소를 fork하고 그곳에서 고칩니다." /></li>
            <li><T en={<>Make sure <code>go vet ./... &amp;&amp; go test ./...</code> passes.</>} ko={<><code>go vet ./... &amp;&amp; go test ./...</code>가 통과하는지 확인합니다.</>} /></li>
            <li><T en="Open a pull request. Mention which language it is and anything you were unsure about." ko="Pull request를 엽니다. 어떤 언어인지, 확신이 없었던 부분이 무엇인지 적어 주세요." /></li>
          </ol>
          <p><a className="btn main" href={`${REPO}/fork`}><T en="Fork on GitHub" ko="GitHub에서 fork하기" /></a></p>
          <p className="mute"><T
            en="Every translation is released under the MIT License, like the rest of llmw. Thank you for helping more users keep their plans."
            ko="모든 번역은 llmw의 나머지와 같이 MIT 라이선스로 공개됩니다. 더 많은 사용자가 자기 기획을 지킬 수 있게 도와주셔서 고맙습니다." /></p>
        </article>
      </div>
    </>
  );
}

import { T } from '../i18n.jsx';
import { REPO } from '../Layout.jsx';

export default function Server() {
  return (
    <>
      <div className="in hero" style={{ gridTemplateColumns: 'minmax(0,1fr)' }}>
        <div style={{ maxWidth: 760 }}>
          <span className="soon"><T en="Coming soon" ko="공개 예정" /></span>
          <h1><T en="llmw Server" ko="llmw 서버 버전" /></h1>
          <p className="lead"><T
            en="A self-hosted llmw that individuals and companies install on their own servers, the way many teams run their own GitLab. Your plans stay on machines you control."
            ko="개인과 기업이 자기 서버에 설치해 쓰는 설치형 llmw입니다. 많은 팀이 GitLab을 직접 설치해 쓰듯이, 기획은 내가 관리하는 서버에만 남습니다." /></p>
          <div className="btns">
            <a className="btn main" href={REPO}><T en="Watch on GitHub for news" ko="GitHub에서 소식 받기" /></a>
            <a className="btn" href="start.html"><T en="Start with llmw today" ko="지금 llmw 시작하기" /></a>
          </div>
          <p className="small mute" style={{ marginTop: 14 }}><T
            en="On GitHub, choose Watch at the top of the repository to be notified."
            ko="GitHub 저장소 위쪽의 Watch를 누르면 소식을 받을 수 있습니다." /></p>
        </div>
      </div>

      <section className="band alt">
        <div className="in two">
          <div><h2><T en="llmw is free and open source" ko="llmw는 무료이며 오픈소스입니다" /></h2></div>
          <div>
            <p className="lead"><T
              en="llmw is released under the MIT License. You can use it for free, read the code, change it, and use it for personal or commercial work."
              ko="llmw는 MIT 라이선스로 공개되어 있습니다. 무료로 쓰고, 코드를 읽고 고치고, 개인 작업이나 상업 작업에 자유롭게 쓸 수 있습니다." /></p>
            <p className="lead"><T
              en="You don't have to wait for the server edition. The llmw you install today already keeps your plans on your own computer."
              ko="서버 버전을 기다릴 필요는 없습니다. 지금 설치하는 llmw도 이미 기획을 내 컴퓨터에만 남깁니다." /></p>
          </div>
        </div>
      </section>
    </>
  );
}

// 모든 화면: "/" 키로 검색 칸, Esc로 빠져나오기. 위키를 바꾸지 않는다.
(function () {
  document.addEventListener("keydown", function (ev) {
    var t = ev.target, typing = t && (t.tagName === "INPUT" || t.tagName === "TEXTAREA" || t.tagName === "SELECT" || t.isContentEditable);
    if (ev.key === "/" && !typing && !ev.metaKey && !ev.ctrlKey && !ev.altKey) {
      var q = document.querySelector("main .filters input[type=search]") || document.getElementById("q");
      if (q) { ev.preventDefault(); q.focus(); q.select(); }
    } else if (ev.key === "Escape" && typing && t.type === "search") {
      t.blur();
    }
  });
})();

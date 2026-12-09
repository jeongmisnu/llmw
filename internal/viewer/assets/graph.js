// 그래프 화면: 휠 확대·축소, 끌어서 이동, 마우스를 올린 문서와 이웃 강조. 위키를 바꾸지 않는다.
(function () {
  document.querySelectorAll("svg.graph").forEach(function (svg) {
    var vp = svg.querySelector(".viewport");
    var lines = Array.prototype.slice.call(svg.querySelectorAll(".edges line"));
    var nodes = Array.prototype.slice.call(svg.querySelectorAll(".node"));
    var s = 1, tx = 0, ty = 0;
    function apply() { vp.setAttribute("transform", "translate(" + tx + " " + ty + ") scale(" + s + ")"); }
    function point(ev) {
      var r = svg.getBoundingClientRect(), vb = svg.viewBox.baseVal;
      return { x: (ev.clientX - r.left) * vb.width / r.width, y: (ev.clientY - r.top) * vb.height / r.height };
    }
    if (!svg.classList.contains("small")) {
      svg.addEventListener("wheel", function (ev) {
        ev.preventDefault();
        var p = point(ev), k = ev.deltaY < 0 ? 1.15 : 1 / 1.15, ns = Math.min(6, Math.max(0.3, s * k));
        tx = p.x - (p.x - tx) * ns / s; ty = p.y - (p.y - ty) * ns / s; s = ns; apply();
      }, { passive: false });
      var drag = null, moved = false;
      svg.addEventListener("pointerdown", function (ev) { drag = point(ev); moved = false; });
      window.addEventListener("pointermove", function (ev) {
        if (!drag) return;
        var p = point(ev);
        if (Math.abs(p.x - drag.x) + Math.abs(p.y - drag.y) > 3) moved = true;
        tx += p.x - drag.x; ty += p.y - drag.y; drag = p; apply();
      });
      window.addEventListener("pointerup", function () { drag = null; });
      svg.addEventListener("click", function (ev) { if (moved) { ev.preventDefault(); moved = false; } }, true);
    }
    nodes.forEach(function (n) {
      var i = n.getAttribute("data-i");
      n.addEventListener("mouseenter", function () {
        svg.classList.add("dim");
        n.classList.add("hl");
        lines.forEach(function (l) {
          var a = l.getAttribute("data-a"), b = l.getAttribute("data-b");
          if (a === i || b === i) {
            l.classList.add("hl");
            var o = a === i ? b : a;
            if (nodes[o]) nodes[o].classList.add("hl");
          }
        });
      });
      n.addEventListener("mouseleave", function () {
        svg.classList.remove("dim");
        svg.querySelectorAll(".hl").forEach(function (e) { e.classList.remove("hl"); });
      });
    });
  });
})();

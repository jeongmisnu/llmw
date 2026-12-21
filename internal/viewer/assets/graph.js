// 그래프 화면: 휠 확대·축소, 끌어서 이동, 문서 선택과 이웃 강조, 그래프 안 찾기.
// 라벨은 확대 배율과 관계없이 같은 글자 크기로 보이고, 겹치는 라벨은 연결 많은 문서부터 남긴다.
// 움직임: 처음에 구슬이 차례로 떠오르고, 문서를 고르면 이웃이 둘레로 부드럽게 펼쳐지며 화면이 따라간다.
// 움직임 줄이기 설정(prefers-reduced-motion)이면 바로 옮긴다.
// 위키를 바꾸지 않는다.
(function () {
  document.querySelectorAll("svg.graph").forEach(function (svg) {
    var small = svg.classList.contains("small");
    var calm = window.matchMedia && matchMedia("(prefers-reduced-motion: reduce)").matches;
    var lines = Array.prototype.slice.call(svg.querySelectorAll(".edges line"));
    var nodes = Array.prototype.slice.call(svg.querySelectorAll(".node"));
    var neighbors = nodes.map(function () { return []; });
    var lineOf = nodes.map(function () { return []; });
    lines.forEach(function (l) {
      var a = +l.getAttribute("data-a"), b = +l.getAttribute("data-b");
      neighbors[a].push(b); neighbors[b].push(a);
      lineOf[a].push(l); lineOf[b].push(l);
    });

    function clearHl() {
      svg.classList.remove("dim");
      svg.querySelectorAll(".hl").forEach(function (e) { e.classList.remove("hl"); });
    }
    function highlight(set) { // set: 강조할 문서 번호 목록
      clearHl();
      if (!set.length) return;
      svg.classList.add("dim");
      set.forEach(function (i) {
        nodes[i].classList.add("hl");
        lineOf[i].forEach(function (l) {
          var a = +l.getAttribute("data-a"), b = +l.getAttribute("data-b");
          if (set.indexOf(a) >= 0 && set.indexOf(b) >= 0) l.classList.add("hl");
        });
      });
    }

    if (small) {
      nodes.forEach(function (n, i) {
        n.addEventListener("mouseenter", function () { highlight([i].concat(neighbors[i])); });
        n.addEventListener("mouseleave", clearHl);
      });
      return;
    }

    svg.classList.add("js");
    var box = svg.closest(".graphwrap") || svg.parentNode;
    var vp = svg.querySelector(".viewport");
    var marker = svg.querySelector("marker");
    var texts = nodes.map(function (n) { return n.querySelector("text"); });
    var titles = Array.prototype.slice.call(svg.querySelectorAll("text.cluster"));
    var circ = nodes.map(function (n) {
      var c = n.querySelector("circle.core") || n.querySelector("circle");
      return { x: +c.getAttribute("cx"), y: +c.getAttribute("cy"), r: +c.getAttribute("r") };
    });
    // lay = 간격 배율을 적용한 자리, off = 펼침으로 더한 거리. 화면 자리(circ) = lay + off.
    var lay = circ.map(function (c) { return { x: c.x, y: c.y }; });
    var off = circ.map(function () { return { x: 0, y: 0 }; });
    var allCircles = nodes.map(function (n) { return Array.prototype.slice.call(n.querySelectorAll("circle")); });
    var ends = lines.map(function (l) { return [+l.getAttribute("data-a"), +l.getAttribute("data-b")]; });
    var grads = lines.map(function (l) { var id = l.getAttribute("data-grad"); return id ? svg.getElementById(id) : null; });
    function draw() { // 구슬·선·그라데이션을 지금 자리로 옮긴다
      circ.forEach(function (c, i) {
        c.x = lay[i].x + off[i].x; c.y = lay[i].y + off[i].y;
        allCircles[i].forEach(function (el) { el.setAttribute("cx", c.x); el.setAttribute("cy", c.y); });
        if (texts[i]) texts[i].setAttribute("x", c.x);
      });
      lines.forEach(function (l, j) {
        var a = circ[ends[j][0]], b = circ[ends[j][1]];
        var dx = b.x - a.x, dy = b.y - a.y, d = Math.max(Math.hypot(dx, dy), 0.01), r = b.r + 1.5;
        var x2 = b.x - dx / d * r, y2 = b.y - dy / d * r;
        l.setAttribute("x1", a.x); l.setAttribute("y1", a.y); l.setAttribute("x2", x2); l.setAttribute("y2", y2);
        var g = grads[j];
        if (g) { g.setAttribute("x1", a.x); g.setAttribute("y1", a.y); g.setAttribute("x2", x2); g.setAttribute("y2", y2); }
      });
    }
    function ease(t) { return 1 - Math.pow(1 - t, 3); }
    function easeBack(t) { var c = 1.4; return 1 + (c + 1) * Math.pow(t - 1, 3) + c * Math.pow(t - 1, 2); }
    // 펼침: 고른 문서의 이웃을 둘레로 밀어낸다 (가까운 이웃일수록 더).
    var offAnim = 0;
    function spreadAround(i) {
      var target = circ.map(function () { return { x: 0, y: 0 }; });
      if (i >= 0) {
        var c = lay[i], seen = {};
        neighbors[i].forEach(function (j) {
          if (seen[j] || j === i) return;
          seen[j] = true;
          var dx = lay[j].x - c.x, dy = lay[j].y - c.y, d = Math.hypot(dx, dy);
          if (d < 0.01) { dx = 1; dy = 0; d = 1; }
          if (d > 170) return; // 멀리 있는 이웃(다른 묶음 등)은 제자리에 둔다
          var want = Math.max(d, 120) + 30;
          target[j] = { x: dx / d * (want - d), y: dy / d * (want - d) };
        });
      }
      var from = off.map(function (o) { return { x: o.x, y: o.y }; });
      var id = ++offAnim, t0 = performance.now(), dur = calm ? 0 : 650;
      (function step(now) {
        if (id !== offAnim) return;
        var t = dur ? Math.min(1, (now - t0) / dur) : 1, e = easeBack(t);
        off.forEach(function (o, j) {
          o.x = from[j].x + (target[j].x - from[j].x) * e;
          o.y = from[j].y + (target[j].y - from[j].y) * e;
        });
        draw(); relabel();
        if (t < 1) requestAnimationFrame(step);
      })(t0);
      return target;
    }
    // 고른 자리에서 빛 고리가 퍼진다.
    function ripple(i) {
      if (calm || !vp.animate) return;
      var r = document.createElementNS("http://www.w3.org/2000/svg", "circle");
      r.setAttribute("class", "ripple"); r.setAttribute("cx", circ[i].x); r.setAttribute("cy", circ[i].y); r.setAttribute("r", circ[i].r + 2);
      r.setAttribute("stroke", getComputedStyle(nodes[i]).color);
      vp.insertBefore(r, vp.querySelector(".nodes"));
      var a = r.animate([{ transform: "scale(1)", opacity: 0.9 }, { transform: "scale(5)", opacity: 0 }], { duration: 900, easing: "cubic-bezier(.2,.7,.3,1)" });
      a.onfinish = function () { r.remove(); };
    }
    var deg = nodes.map(function (n) { return +n.getAttribute("data-deg"); });
    var s = 1, tx = 0, ty = 0;
    var k = 1, gx = svg.viewBox.baseVal.width / 2, gy = svg.viewBox.baseVal.height / 2; // 노드 간격 배율과 그 기준점
    var selected = -1, matches = [];

    function ppu() { // 화면 픽셀 / SVG 단위 (확대 1일 때)
      var r = svg.getBoundingClientRect(), vb = svg.viewBox.baseVal;
      return Math.min(r.width / vb.width, r.height / vb.height) || 1;
    }
    function point(ev) {
      var p = svg.createSVGPoint();
      p.x = ev.clientX; p.y = ev.clientY;
      return p.matrixTransform(svg.getScreenCTM().inverse());
    }

    // 라벨 자리 정하기: 우선순위(선택·이웃 > 찾은 문서 > 연결 수) 순서로 놓고, 겹치면 숨긴다.
    var queued = false;
    function relabel() {
      if (queued) return;
      queued = true;
      requestAnimationFrame(function () { queued = false; place(); });
    }
    function place() {
      vp.setAttribute("transform", "translate(" + tx + " " + ty + ") scale(" + s + ")");
      var z = ppu() * s, font = 12 / z;
      if (marker) {
        var m = Math.min(7, 9 / z);
        marker.setAttribute("markerWidth", m); marker.setAttribute("markerHeight", m);
      }
      titles.forEach(function (t) { t.setAttribute("font-size", 15 / z); });
      var vb = svg.viewBox.baseVal;
      var view = { x0: -tx / s, y0: -ty / s, x1: (vb.width - tx) / s, y1: (vb.height - ty) / s };
      var rank = nodes.map(function (n, i) {
        var p = deg[i];
        if (n.classList.contains("focus")) p += 5000;
        if (matches.indexOf(i) >= 0) p += 2000;
        if (n.classList.contains("hl")) p += 1000;
        if (i === selected) p += 10000;
        return [p, i];
      }).sort(function (a, b) { return b[0] - a[0] || a[1] - b[1]; });
      var dimmed = svg.classList.contains("dim");
      // 다른 문서의 원도 라벨이 덮지 않게 한다.
      var circles = circ.map(function (c, i) {
        var m = 2 / z;
        return { i: i, x0: c.x - c.r - m, x1: c.x + c.r + m, y0: c.y - c.r - m, y1: c.y + c.r + m };
      });
      var taken = [];
      rank.forEach(function (pr) {
        var i = pr[1], t = texts[i];
        if (!t) return;
        var c = circ[i], y = c.y + c.r + 13 / z;
        t.setAttribute("font-size", font);
        t.setAttribute("y", y);
        var w = t.textContent.length * font * 0.62, h = font * 1.25;
        var px = 6 / z, py = 2 / z; // 라벨 사이 여백
        var bx = { x0: c.x - w / 2 - px, x1: c.x + w / 2 + px, y0: y - h * 0.85 - py, y1: y + h * 0.15 + py };
        var show = !(dimmed && !nodes[i].classList.contains("hl"));
        if (show && (bx.x1 < view.x0 || bx.x0 > view.x1 || bx.y1 < view.y0 || bx.y0 > view.y1)) show = false;
        if (show) {
          for (var k = 0; k < taken.length; k++) {
            var o = taken[k];
            if (bx.x0 < o.x1 && bx.x1 > o.x0 && bx.y0 < o.y1 && bx.y1 > o.y0) { show = false; break; }
          }
        }
        if (show && !nodes[i].classList.contains("hl")) {
          for (var q = 0; q < circles.length; q++) {
            var o2 = circles[q];
            if (o2.i !== i && bx.x0 < o2.x1 && bx.x1 > o2.x0 && bx.y0 < o2.y1 && bx.y1 > o2.y0) { show = false; break; }
          }
        }
        t.classList.toggle("off", !show);
        if (show) taken.push(bx);
      });
    }

    // 화면 이동을 부드럽게 (가는 동안 라벨도 다시 놓는다).
    var camAnim = 0;
    function camera(ns, ntx, nty) {
      var id = ++camAnim, s0 = s, x0 = tx, y0 = ty, t0 = performance.now(), dur = calm ? 0 : 520;
      (function step(now) {
        if (id !== camAnim) return;
        var t = dur ? Math.min(1, (now - t0) / dur) : 1, e = ease(t);
        s = s0 + (ns - s0) * e; tx = x0 + (ntx - x0) * e; ty = y0 + (nty - y0) * e;
        place();
        if (t < 1) requestAnimationFrame(step);
      })(t0);
    }
    function zoomAt(p, ns) {
      camAnim++;
      ns = Math.min(16, Math.max(0.5 / k, ns));
      tx = p.x - (p.x - tx) * ns / s; ty = p.y - (p.y - ty) * ns / s; s = ns; relabel();
    }
    function fitBox(x0, y0, x1, y1, maxS) {
      var vb = svg.viewBox.baseVal, pad = 40 / ppu();
      var ns = Math.min(vb.width / (x1 - x0 + 2 * pad), vb.height / (y1 - y0 + 2 * pad), maxS || 16);
      ns = Math.max(0.5 / k, ns);
      camera(ns, vb.width / 2 - (x0 + x1) / 2 * ns, vb.height / 2 - (y0 + y1) / 2 * ns);
    }
    function fitNodes(list, maxS, at) {
      if (!list.length) return;
      var x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity;
      list.forEach(function (i) {
        var c = at ? { x: lay[i].x + at[i].x, y: lay[i].y + at[i].y, r: circ[i].r } : circ[i];
        x0 = Math.min(x0, c.x - c.r); y0 = Math.min(y0, c.y - c.r);
        x1 = Math.max(x1, c.x + c.r); y1 = Math.max(y1, c.y + c.r + 20);
      });
      fitBox(x0, y0, x1, y1, maxS);
    }
    function fitAll(now) {
      if (now) { camAnim++; s = 1 / k; tx = gx - gx / k; ty = gy - gy / k; relabel(); return; }
      camera(1 / k, gx - gx / k, gy - gy / k);
    }

    svg.addEventListener("wheel", function (ev) {
      ev.preventDefault();
      var k = Math.pow(1.0018, -ev.deltaY * (ev.deltaMode === 1 ? 30 : 1));
      var p = point(ev);
      // point()는 viewport 밖 좌표이므로 그대로 쓴다.
      zoomAt(p, s * k);
    }, { passive: false });
    var drag = null, moved = false;
    svg.addEventListener("pointerdown", function (ev) { drag = point(ev); moved = false; });
    window.addEventListener("pointermove", function (ev) {
      if (!drag) return;
      var p = point(ev);
      if (Math.abs(p.x - drag.x) + Math.abs(p.y - drag.y) > 3 / ppu()) moved = true;
      if (!moved) return;
      camAnim++;
      tx += p.x - drag.x; ty += p.y - drag.y; drag = p; relabel();
    });
    window.addEventListener("pointerup", function () { drag = null; });

    // 문서 정보 칸
    var info = box.querySelector(".graphinfo");
    function showInfo(i) {
      if (!info) return;
      if (i < 0) { info.hidden = true; return; }
      var n = nodes[i];
      info.querySelector(".k").textContent = n.getAttribute("data-key");
      info.querySelector(".t").textContent = n.getAttribute("data-title");
      info.querySelector(".s").textContent = n.getAttribute("data-summary");
      info.querySelector(".n").textContent = (info.getAttribute("data-links") || "%d").replace("%d", neighbors[i].filter(function (v, j, a) { return a.indexOf(v) === j; }).length);
      info.querySelector("a.open").setAttribute("href", n.getAttribute("href"));
      info.querySelector("a.center").setAttribute("href", n.getAttribute("data-graph"));
      info.hidden = false;
    }
    function select(i, quiet) {
      if (selected >= 0) nodes[selected].classList.remove("sel");
      selected = i;
      var at = spreadAround(i);
      if (i < 0) {
        if (matches.length) highlight(matches); else clearHl();
      } else {
        nodes[i].classList.add("sel");
        highlight([i].concat(neighbors[i]));
        ripple(i);
        // 펼친 이웃이 화면 밖으로 나가면 함께 보이게 따라간다.
        if (!quiet) {
          var vb = svg.viewBox.baseVal, out = false;
          [i].concat(neighbors[i]).forEach(function (j) {
            var x = (lay[j].x + at[j].x) * s + tx, y = (lay[j].y + at[j].y) * s + ty;
            if (x < 20 || y < 20 || x > vb.width - 20 || y > vb.height - 20) out = true;
          });
          if (out) fitNodes([i].concat(neighbors[i]), Math.max(s, 1.2), at);
        }
      }
      showInfo(i);
      relabel();
      return at;
    }

    svg.addEventListener("click", function (ev) {
      if (moved) { ev.preventDefault(); ev.stopPropagation(); moved = false; return; }
      var a = ev.target.closest && ev.target.closest(".node");
      var t = ev.target.closest && ev.target.closest("text.cluster");
      if (a) {
        if (ev.metaKey || ev.ctrlKey || ev.shiftKey) return; // 새 탭으로 열기는 그대로
        ev.preventDefault();
        var i = nodes.indexOf(a);
        select(i === selected ? -1 : i);
      } else if (t) {
        var b = t.getAttribute("data-box").split(" ").map(Number);
        fitBox(b[0], b[1], b[0] + b[2], b[1] + b[3]);
      } else {
        select(-1);
      }
    }, true);
    svg.addEventListener("dblclick", function (ev) {
      var a = ev.target.closest && ev.target.closest(".node");
      if (a) location.href = a.getAttribute("href");
    });
    nodes.forEach(function (n, i) {
      n.addEventListener("mouseenter", function () {
        if (selected >= 0 || matches.length) return;
        highlight([i].concat(neighbors[i])); relabel();
      });
      n.addEventListener("mouseleave", function () {
        if (selected >= 0 || matches.length) return;
        clearHl(); relabel();
      });
    });

    // 그래프 안 찾기
    var find = box.querySelector(".gfind input");
    var count = box.querySelector(".gfind .cnt");
    if (find) {
      find.addEventListener("input", function () {
        var q = find.value.trim().toLowerCase();
        matches = [];
        nodes.forEach(function (n, i) {
          var hay = (n.getAttribute("data-key") + " " + n.getAttribute("data-title")).toLowerCase();
          var hit = q !== "" && hay.indexOf(q) >= 0;
          n.classList.toggle("match", hit);
          if (hit) matches.push(i);
        });
        if (count) count.textContent = q ? (count.getAttribute("data-fmt") || "%d").replace("%d", matches.length) : "";
        selected = -1; showInfo(-1);
        if (matches.length) highlight(matches); else clearHl();
        relabel();
      });
      find.addEventListener("keydown", function (ev) {
        if (ev.key === "Enter") {
          ev.preventDefault();
          if (matches.length === 1) { var at = select(matches[0], true); fitNodes([matches[0]].concat(neighbors[matches[0]]), 3, at); }
          else fitNodes(matches, 3);
        } else if (ev.key === "Escape") {
          find.value = ""; find.dispatchEvent(new Event("input"));
        }
      });
    }
    var fit = box.querySelector("button.fit");
    if (fit) fit.addEventListener("click", function () { select(-1, true); fitAll(); });
    document.addEventListener("keydown", function (ev) {
      if (ev.key === "Escape" && document.activeElement !== find) select(-1);
    });
    window.addEventListener("resize", relabel);

    // 노드 간격 슬라이더: 그래프 가운데를 기준으로 자리만 늘이고 줄인다 (원·라벨 크기는 그대로).
    var spread = box.querySelector(".gspread");
    if (spread) {
      var range = spread.querySelector("input");
      var base = lay.map(function (c) { return { x: c.x, y: c.y }; });
      var tbase = titles.map(function (t) {
        return { x: +t.getAttribute("x"), y: +t.getAttribute("y"), b: t.getAttribute("data-box").split(" ").map(Number) };
      });
      var vb0 = svg.viewBox.baseVal;
      var zones = Array.prototype.slice.call(svg.querySelectorAll("rect.zone"));
      function setSpread(nk) {
        // 보던 곳이 그대로 가운데에 남도록 이동량도 맞춘다.
        var cx = (vb0.width / 2 - tx) / s, cy = (vb0.height / 2 - ty) / s;
        var wx = gx + (cx - gx) / k * nk, wy = gy + (cy - gy) / k * nk;
        k = nk;
        lay.forEach(function (c, i) { c.x = gx + (base[i].x - gx) * k; c.y = gy + (base[i].y - gy) * k; });
        draw();
        zones.forEach(function (z, j) { // 묶음 바닥은 묶음 상자(이름의 data-box)에 여백을 더한 것
          var o = tbase[j].b;
          z.setAttribute("x", gx + (o[0] - gx) * k - 22); z.setAttribute("y", gy + (o[1] - gy) * k - 11);
          z.setAttribute("width", o[2] * k + 44); z.setAttribute("height", o[3] * k + 55);
        });
        titles.forEach(function (t, j) {
          var o = tbase[j];
          t.setAttribute("x", gx + (o.x - gx) * k); t.setAttribute("y", gy + (o.y - gy) * k);
          t.setAttribute("data-box", [gx + (o.b[0] - gx) * k, gy + (o.b[1] - gy) * k, o.b[2] * k, o.b[3] * k].join(" "));
        });
        tx = vb0.width / 2 - wx * s; ty = vb0.height / 2 - wy * s;
        relabel();
      }
      var saved = parseFloat(localStorage.getItem("llmw.graph.spread"));
      if (saved >= +range.min && saved <= +range.max) { range.value = saved; setSpread(saved); fitAll(true); }
      range.addEventListener("input", function () {
        setSpread(+range.value);
        localStorage.setItem("llmw.graph.spread", range.value);
      });
      spread.hidden = false;
    }
    var f = nodes.findIndex(function (n) { return n.classList.contains("focus"); });
    if (f >= 0) select(f, true); else relabel();
    // 처음 열 때 구슬이 가운데에서 가까운 차례로 떠오르고, 선은 뒤따라 번진다.
    if (!calm && vp.animate) {
      var cx0 = gx, cy0 = gy, far = 1;
      circ.forEach(function (c) { far = Math.max(far, Math.hypot(c.x - cx0, c.y - cy0)); });
      nodes.forEach(function (n, i) {
        var d = Math.hypot(circ[i].x - cx0, circ[i].y - cy0) / far;
        n.querySelectorAll("circle").forEach(function (el) {
          el.animate([{ transform: "scale(0)", opacity: 0 }, { transform: "scale(1)" }], { duration: 700, delay: 80 + d * 650, easing: "cubic-bezier(.2,.9,.3,1.35)", fill: "backwards" });
        });
      });
      var eg = svg.querySelector(".edges");
      if (eg) eg.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 900, delay: 500, fill: "backwards" });
    }
  });
})();

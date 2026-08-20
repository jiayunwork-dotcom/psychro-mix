"use strict";

const $ = (id) => document.getElementById(id);

function humidityPayload(mode, value) {
  const h = { mode };
  if (mode === "rh") h.rh = value;
  else if (mode === "twb") h.twb = value;
  else if (mode === "tdew") h.tdew = value;
  return h;
}

function showError(el, msg) {
  $(el).textContent = msg || "";
}

async function loadExample() {
  const res = await fetch("/api/example");
  if (!res.ok) return;
  const data = await res.json();
  $("st_t").value = data.t;
  $("st_p").value = data.p;
  if (data.humidity) {
    $("st_mode").value = data.humidity.mode || "rh";
    const h = data.humidity;
    $("st_hum").value = h.rh != null ? h.rh : h.twb != null ? h.twb : h.tdew;
  }
}

async function computeState() {
  showError("stateError", "");
  const body = {
    t: parseFloat($("st_t").value),
    p: parseFloat($("st_p").value),
    humidity: humidityPayload($("st_mode").value, parseFloat($("st_hum").value)),
  };
  const res = await fetch("/api/state", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = await res.json();
  if (!res.ok || data.error) {
    showError("stateError", data.error || "计算失败");
    return;
  }
  $("stateTable").querySelector("tbody").innerHTML =
    `<tr><td>${fmt(data.w)}</td><td>${fmt(data.h)}</td><td>${fmt(data.v)}</td>` +
    `<td>${fmt(data.twb)}</td><td>${fmt(data.tdew)}</td><td>${fmt(data.phi)}</td></tr>`;
  drawChart([{ t: data.t, w: data.w, cls: "dotA", label: "状态" }]);
}

function streamPayload(prefix) {
  return {
    mda: parseFloat($(prefix + "_mda").value),
    t: parseFloat($(prefix + "_t").value),
    p: parseFloat($(prefix + "_p").value),
    humidity: humidityPayload($(prefix + "_mode").value, parseFloat($(prefix + "_hum").value)),
  };
}

async function computeMix() {
  showError("mixError", "");
  const body = { a: streamPayload("a"), b: streamPayload("b") };
  const res = await fetch("/api/mix", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = await res.json();
  if (!res.ok || data.error) {
    showError("mixError", data.error || "混合失败");
    return;
  }
  $("mixTable").querySelector("tbody").innerHTML =
    `<tr><td>${fmt(data.tm)}</td><td>${fmt(data.wm)}</td>` +
    `<td>${fmt(data.hm)}</td><td>${fmt(data.phim)}</td></tr>`;
  const pts = [
    { t: data.a.t, w: data.a.w, cls: "dotA", label: "A" },
    { t: data.b.t, w: data.b.w, cls: "dotB", label: "B" },
    { t: data.tm, w: data.wm, cls: "dotM", label: "M" },
  ];
  drawChart(pts, true);
}

function fmt(x) {
  if (x == null || Number.isNaN(x)) return "-";
  if (Math.abs(x) >= 1) return x.toFixed(2);
  return x.toFixed(4);
}

function drawChart(points, connect) {
  const svg = $("chart");
  const W = 400, H = 300, m = 38;
  svg.innerHTML = "";
  if (!points.length) return;
  const ts = points.map((p) => p.t);
  const ws = points.map((p) => p.w);
  let tMin = Math.min(...ts), tMax = Math.max(...ts);
  let wMin = Math.min(...ws), wMax = Math.max(...ws);
  if (tMax - tMin < 1e-6) { tMin -= 2; tMax += 2; }
  if (wMax - wMin < 1e-6) { wMin = Math.max(0, wMin - 0.002); wMax += 0.002; }
  const padT = (tMax - tMin) * 0.12, padW = (wMax - wMin) * 0.15;
  tMin -= padT; tMax += padT; wMin -= padW; wMax += padW;
  if (wMin < 0) wMin = 0;

  const sx = (t) => m + ((t - tMin) / (tMax - tMin)) * (W - 2 * m);
  const sy = (w) => H - m - ((w - wMin) / (wMax - wMin)) * (H - 2 * m);

  const NS = "http://www.w3.org/2000/svg";
  const add = (tag, attrs) => {
    const e = document.createElementNS(NS, tag);
    for (const k in attrs) e.setAttribute(k, attrs[k]);
    svg.appendChild(e);
    return e;
  };

  add("line", { class: "axis", x1: m, y1: H - m, x2: W - m, y2: H - m });
  add("line", { class: "axis", x1: m, y1: m, x2: m, y2: H - m });
  add("text", { class: "label", x: W - m + 4, y: H - m + 4 }).textContent = "T(°C)";
  add("text", { class: "label", x: 4, y: m - 6 }).textContent = "W";

  const ticks = 4;
  for (let i = 0; i <= ticks; i++) {
    const t = tMin + ((tMax - tMin) * i) / ticks;
    const w = wMin + ((wMax - wMin) * i) / ticks;
    add("line", { class: "gridline", x1: sx(t), y1: m, x2: sx(t), y2: H - m });
    add("line", { class: "gridline", x1: m, y1: sy(w), x2: W - m, y2: sy(w) });
    const tx = document.createElementNS(NS, "text");
    tx.setAttribute("class", "label");
    tx.setAttribute("x", sx(t));
    tx.setAttribute("y", H - m + 14);
    tx.textContent = t.toFixed(1);
    svg.appendChild(tx);
    const wy = document.createElementNS(NS, "text");
    wy.setAttribute("class", "label");
    wy.setAttribute("x", 4);
    wy.setAttribute("y", sy(w));
    wy.textContent = w.toFixed(4);
    svg.appendChild(wy);
  }

  if (connect && points.length === 3) {
    add("line", { class: "mixline", x1: sx(points[0].t), y1: sy(points[0].w), x2: sx(points[2].t), y2: sy(points[2].w) });
    add("line", { class: "mixline", x1: sx(points[1].t), y1: sy(points[1].w), x2: sx(points[2].t), y2: sy(points[2].w) });
  }

  points.forEach((p) => {
    add("circle", { class: "dot " + p.cls, cx: sx(p.t), cy: sy(p.w), r: 5 });
    const lab = document.createElementNS(NS, "text");
    lab.setAttribute("class", "label");
    lab.setAttribute("x", sx(p.t) + 7);
    lab.setAttribute("y", sy(p.w) - 7);
    lab.textContent = p.label;
    svg.appendChild(lab);
  });
}

$("loadExample").addEventListener("click", loadExample);
$("computeState").addEventListener("click", computeState);
$("computeMix").addEventListener("click", computeMix);

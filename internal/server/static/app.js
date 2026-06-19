// Minimal status poller and renderer for codespace-dynamic-forward.
"use strict";

// Up to 10 distinct, subtle task-manager-like colors.
const COLORS = [
  "#3a6ea5", "#7a9e3a", "#a5563a", "#7a3a9e", "#3a9e8e",
  "#9e8e3a", "#5a5a5a", "#9e3a6e", "#3a9e4a", "#6e3a9e",
];

const tabsEl = document.getElementById("tabs");
const monitorsEl = document.getElementById("monitors");
const selectedEl = document.getElementById("selected");

let selected = "";

function colorFor(i) { return COLORS[i % COLORS.length]; }

async function post(path) {
  await fetch(path, { method: "POST" });
  refresh();
}

// Click selects; clicking the active tab resets.
function onTabClick(name) {
  if (name === selected) {
    post("/api/reset");
  } else {
    post("/api/select?name=" + encodeURIComponent(name));
  }
}

function renderTabs(codespaces) {
  tabsEl.replaceChildren();
  codespaces.slice(0, 10).forEach((cs) => {
    const b = document.createElement("button");
    b.className = "tab" + (cs.selected ? " active" : "");
    b.style.setProperty("--c", colorFor(cs.color));
    b.textContent = cs.name;
    b.onclick = () => onTabClick(cs.name);
    tabsEl.appendChild(b);
  });
}

// Draw 60 one-second bars: out (client->codespace) and in stacked.
function drawChart(canvas, samples) {
  const ctx = canvas.getContext("2d");
  const w = canvas.width, h = canvas.height;
  ctx.clearRect(0, 0, w, h);
  const max = Math.max(1, ...samples.map((s) => s.bytes_in + s.bytes_out));
  const bw = w / samples.length;
  samples.forEach((s, i) => {
    const x = i * bw;
    const inH = (s.bytes_in / max) * h;
    const outH = (s.bytes_out / max) * h;
    ctx.fillStyle = "#3a6ea5";
    ctx.fillRect(x, h - outH, Math.max(1, bw - 1), outH);
    ctx.fillStyle = "#7a9e3a";
    ctx.fillRect(x, h - outH - inH, Math.max(1, bw - 1), inH);
  });
}

function fmtBytes(n) {
  if (n < 1024) return n + " B";
  if (n < 1048576) return (n / 1024).toFixed(1) + " KB";
  return (n / 1048576).toFixed(1) + " MB";
}

function renderMonitors(codespaces) {
  monitorsEl.replaceChildren();
  codespaces.forEach((cs) => {
    const box = document.createElement("section");
    box.className = "monitor";
    box.style.setProperty("--c", colorFor(cs.color));

    const title = document.createElement("h2");
    title.textContent = cs.name;
    box.appendChild(title);

    (cs.ports || []).forEach((p) => {
      const port = document.createElement("div");
      port.className = "port";

      const label = document.createElement("div");
      label.className = "port-label";
      const left = document.createElement("span");
      left.textContent = p.remote_port + " \u2192 " + p.local_port;
      const right = document.createElement("span");
      right.textContent = "in " + fmtBytes(p.total.bytes_in) + " / out " + fmtBytes(p.total.bytes_out);
      label.append(left, right);

      const canvas = document.createElement("canvas");
      canvas.width = 300;
      canvas.height = 48;

      port.append(label, canvas);
      box.appendChild(port);
      drawChart(canvas, p.window);
    });
    monitorsEl.appendChild(box);
  });
}

async function refresh() {
  try {
    const res = await fetch("/api/status");
    const status = await res.json();
    selected = status.selected || "";
    selectedEl.textContent = selected ? "connected: " + selected : "none connected";
    const list = status.codespaces || [];
    renderTabs(list);
    renderMonitors(list);
  } catch (e) {
    selectedEl.textContent = "disconnected";
  }
}

refresh();
setInterval(refresh, 1000);

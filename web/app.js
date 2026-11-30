(function () {
  "use strict";

  const state = {
    ready: false,
    dmRaw: "",
    dmName: "",
    trRaw: "",
    retRaw: "",
    lastHTML: "",
    cutRaw: "",
    cutName: "",
    lastEDL: "",
    lastMarkers: "",
    viralRaw: ""
  };

  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s == null ? "" : s)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");

  const clock = (sec) => {
    sec = Math.max(0, Math.floor(sec || 0));
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    const p = (v) => String(v).padStart(2, "0");
    return h ? `${h}:${p(m)}:${p(s)}` : `${m}:${p(s)}`;
  };

  const barClass = (v) => (v >= 70 ? "" : v >= 45 ? "warn" : "bad");

  const downloadText = (filename, content, mime) => {
    const blob = new Blob([content], { type: mime || "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  };

  // Tabs
  document.querySelectorAll(".tab").forEach((btn) => {
    btn.addEventListener("click", () => {
      document.querySelectorAll(".tab").forEach((b) => {
        b.classList.remove("active");
        b.setAttribute("aria-selected", "false");
      });
      document.querySelectorAll(".panel").forEach((p) => p.classList.remove("active"));
      btn.classList.add("active");
      btn.setAttribute("aria-selected", "true");
      $("panel-" + btn.dataset.tab).classList.add("active");
    });
  });

  // Dropzone helper
  function bindDropzone(inputId, nameId, onLoad) {
    const input = $(inputId);
    const zone = input.closest(".dropzone");
    const read = (file) => {
      if (!file) return;
      const reader = new FileReader();
      reader.onload = () => {
        zone.classList.add("loaded");
        $(nameId).textContent = `${file.name}（${(file.size / 1024).toFixed(1)} KB）`;
        onLoad(String(reader.result || ""), file.name);
      };
      reader.readAsText(file, "utf-8");
    };
    input.addEventListener("change", () => read(input.files[0]));
    zone.addEventListener("dragover", (e) => { e.preventDefault(); zone.classList.add("dragover"); });
    zone.addEventListener("dragleave", () => zone.classList.remove("dragover"));
    zone.addEventListener("drop", (e) => {
      e.preventDefault();
      zone.classList.remove("dragover");
      if (e.dataTransfer && e.dataTransfer.files.length) read(e.dataTransfer.files[0]);
    });
  }

  bindDropzone("file-dm", "name-dm", (raw, name) => { state.dmRaw = raw; state.dmName = name; });
  bindDropzone("file-tr", "name-tr", (raw) => { state.trRaw = raw; });
  bindDropzone("file-ret", "name-ret", (raw) => { state.retRaw = raw; });
  bindDropzone("file-cut", "name-cut", (raw, name) => { state.cutRaw = raw; state.cutName = name; });
  bindDropzone("file-viral", "name-viral", (raw) => { state.viralRaw = raw; });

  function callWasm(fnName, ...args) {
    if (!state.ready || !window.BiliWasm) {
      throw new Error("本地 WebAssembly 引擎还在加载中，请稍候一秒再试。");
    }
    const raw = window.BiliWasm[fnName](...args);
    const parsed = JSON.parse(raw);
    if (parsed && parsed.error) throw new Error(parsed.error);
    return parsed;
  }

  function renderError(containerId, err) {
    $(containerId).innerHTML = `<div class="notice-err">${esc(err.message || err)}</div>`;
  }

  // ---- 1. Danmaku & Retention ----
  async function loadSampleDanmaku() {
    try {
      const [dm, tr, ret] = await Promise.all([
        fetch("samples/danmaku.xml").then((r) => r.text()),
        fetch("samples/transcript.srt").then((r) => r.text()),
        fetch("samples/retention.csv").then((r) => r.text())
      ]);
      state.dmRaw = dm;
      state.dmName = "danmaku.xml（合成样例）";
      state.trRaw = tr;
      state.retRaw = ret;
      $("file-dm").closest(".dropzone").classList.add("loaded");
      $("file-tr").closest(".dropzone").classList.add("loaded");
      $("file-ret").closest(".dropzone").classList.add("loaded");
      $("name-dm").textContent = "已加载 samples/danmaku.xml";
      $("name-tr").textContent = "已加载 samples/transcript.srt";
      $("name-ret").textContent = "已加载 samples/retention.csv";
      runDanmaku();
    } catch (e) {
      renderError("out-danmaku", new Error("样例加载失败：" + e.message));
    }
  }

  function runDanmaku() {
    try {
      const data = callWasm("danmaku", state.dmRaw, state.trRaw, state.retRaw, 0, state.dmName || "视频体检");
      state.lastHTML = data.html || "";
      $("btn-dl-html").disabled = !state.lastHTML;
      renderDanmaku(data);
    } catch (e) {
      renderError("out-danmaku", e);
    }
  }

  function renderDanmaku(data) {
    const d = data.danmaku;
    const r = data.retention;
    const dur = (d && d.duration) || (data.curve && data.curve.length ? data.curve[data.curve.length - 1][0] : 0);

    let kpis = "";
    if (r) {
      const cls = r.hook_band === "健康" ? "good" : r.hook_band === "漏" ? "warn" : "bad";
      kpis += `
        <div class="kpi">
          <div class="kpi-label">开头 30 秒流失</div>
          <div class="kpi-val">${r.hook_leak.toFixed(1)}%</div>
          <div class="kpi-sub"><span class="pill ${cls}">${esc(r.hook_band)}</span> 全片 ${r.start.toFixed(1)}% → ${r.end.toFixed(1)}%</div>
        </div>`;
    }
    if (d) {
      kpis += `
        <div class="kpi">
          <div class="kpi-label">有效弹幕 / 时长</div>
          <div class="kpi-val">${d.total}</div>
          <div class="kpi-sub">时长 ${clock(dur)} · ${d.normalized_by_retention ? "已按留存归一化" : "未归一化"}</div>
        </div>
        <div class="kpi">
          <div class="kpi-label">集体空降 / 疑惑</div>
          <div class="kpi-val">${(d.skips || []).length} / ${(d.confusion || []).length}</div>
          <div class="kpi-sub">直接定位水段与讲懵处</div>
        </div>
        <div class="kpi">
          <div class="kpi-label">笑点高能高峰 / 纠错</div>
          <div class="kpi-val">${(d.peaks || []).length} / ${(d.corrections || []).length}</div>
          <div class="kpi-sub">高峰切竖屏 · 纠错进置顶</div>
        </div>`;
    }

    const skipsHTML = d && d.skips && d.skips.length
      ? d.skips.map((s, i) => `
          <li class="signal-item">
            <div class="signal-top">
              <span class="tc">跳过 ${clock(s.from_median)}–${clock(s.target)}</span>
              <span class="pill bad">${s.count} 条空降</span>
            </div>
            <div class="excerpt">在 ${clock(s.from_min)}–${clock(s.from_max)} 发出${data.skip_excerpts[i] ? ` · “${esc(data.skip_excerpts[i])}”` : ""}</div>
          </li>`).join("")
      : `<div class="hint" style="margin:8px 0 0">没有成组的空降弹幕。</div>`;

    const confHTML = d && d.confusion && d.confusion.length
      ? d.confusion.map((c, i) => `
          <li class="signal-item">
            <div class="signal-top">
              <span class="tc">${clock(c.start)}–${clock(c.end)}</span>
              <span class="pill warn">${c.count} 条疑惑</span>
            </div>
            <div class="chips">${(c.top || []).map((t) => `<span class="chip">“${esc(t.text)}”×${t.count}</span>`).join("")}</div>
            ${data.conf_excerpts[i] ? `<div class="excerpt">原话：“${esc(data.conf_excerpts[i])}”</div>` : ""}
          </li>`).join("")
      : `<div class="hint" style="margin:8px 0 0">没有明显的疑惑聚集。</div>`;

    const peaksHTML = d && d.peaks && d.peaks.length
      ? d.peaks.map((p, i) => `
          <li class="signal-item">
            <div class="signal-top">
              <span class="tc">${clock(p.at)}–${clock(p.end)}</span>
              <span class="pill good">${esc(p.dominant)} 占 ${Math.round(p.share * 100)}% · ${p.count} 条</span>
            </div>
            <div class="chips">${(p.top || []).map((t) => `<span class="chip">“${esc(t.text)}”×${t.count}</span>`).join("")}</div>
            ${data.peak_excerpts[i] ? `<div class="excerpt">原话：“${esc(data.peak_excerpts[i])}”</div>` : ""}
          </li>`).join("")
      : `<div class="hint" style="margin:8px 0 0">没有明显高于均值的高峰段。</div>`;

    const cliffsHTML = r && r.cliffs && r.cliffs.length
      ? r.cliffs.map((cl, i) => `
          <li class="signal-item">
            <div class="signal-top">
              <span class="tc">${cl.at_seconds != null ? clock(cl.at_seconds) : `${cl.from}%`}</span>
              <span class="pill bad">-${cl.lost.toFixed(1)}%</span>
            </div>
            ${data.cliff_excerpts[i] ? `<div class="excerpt">原话：“${esc(data.cliff_excerpts[i])}”</div>` : ""}
          </li>`).join("")
      : `<div class="hint" style="margin:8px 0 0">没有单点陡降，流失主要是中段滑坡。</div>`;

    $("out-danmaku").innerHTML = `
      <div class="kpis">${kpis}</div>
      <div class="card">
        <div class="card-head">
          <h2>时间轴同步视图（悬停查看秒数、留存与原话）</h2>
          <div class="legend">
            ${r ? `<span><i class="dot" style="background:#14161A"></i>留存曲线</span>` : ""}
            ${d ? `<span><i class="dot" style="background:#FB7299"></i>弹幕反应</span>` : ""}
            <span><i class="dot" style="background:rgba(220,38,38,0.32)"></i>空降</span>
            <span><i class="dot" style="background:rgba(217,119,6,0.32)"></i>疑惑</span>
            <span><i class="dot" style="background:rgba(13,148,136,0.32)"></i>高峰</span>
          </div>
        </div>
        <div class="chart-wrap">
          <svg id="dm-svg" class="timeline" viewBox="0 0 820 250"></svg>
          <div id="dm-tip" class="tooltip"></div>
        </div>
      </div>
      <div class="res-grid">
        ${d ? `<div class="card"><h3>空降区间（观众帮别人跳过）</h3><ul class="signal-list">${skipsHTML}</ul></div>` : ""}
        ${d ? `<div class="card"><h3>疑惑聚集（讲懵的地方）</h3><ul class="signal-list">${confHTML}</ul></div>` : ""}
        ${d ? `<div class="card"><h3>笑点与高能高峰（切片候选）</h3><ul class="signal-list">${peaksHTML}</ul></div>` : ""}
        ${r ? `<div class="card"><h3>留存断崖</h3><ul class="signal-list">${cliffsHTML}</ul></div>` : ""}
      </div>`;

    drawSyncedChart(data, dur);
  }

  function drawSyncedChart(data, dur) {
    const svg = $("dm-svg");
    const tip = $("dm-tip");
    const NS = "http://www.w3.org/2000/svg";
    const W = 820, H = 250, padL = 42, padR = 14, padT = 16, padB = 30;
    const plotW = W - padL - padR, plotH = H - padT - padB;
    const safeDur = Math.max(dur || 1, 1);

    const el = (tag, attrs) => {
      const n = document.createElementNS(NS, tag);
      for (const [k, v] of Object.entries(attrs || {})) n.setAttribute(k, v);
      return n;
    };
    const xAt = (t) => padL + Math.max(0, Math.min(1, t / safeDur)) * plotW;

    for (let p = 0; p <= 100; p += 25) {
      const y = padT + plotH * (1 - p / 100);
      svg.appendChild(el("line", { x1: padL, y1: y, x2: W - padR, y2: y, stroke: "rgba(20,22,26,0.08)", "stroke-dasharray": p === 0 ? "" : "3 3" }));
      if (data.curve && data.curve.length) {
        const tx = el("text", { x: padL - 7, y: y + 4, "text-anchor": "end", fill: "#7C8494", "font-size": "11", "font-family": "monospace" });
        tx.textContent = p + "%";
        svg.appendChild(tx);
      }
    }

    const d = data.danmaku;
    if (d) {
      (d.skips || []).forEach((s) => {
        svg.appendChild(el("rect", { x: xAt(s.from_median), y: padT, width: Math.max(4, xAt(s.target) - xAt(s.from_median)), height: plotH, fill: "rgba(220,38,38,0.14)" }));
      });
      (d.confusion || []).forEach((c) => {
        svg.appendChild(el("rect", { x: xAt(c.start), y: padT, width: Math.max(4, xAt(c.end) - xAt(c.start)), height: plotH, fill: "rgba(217,119,6,0.18)" }));
      });
      (d.peaks || []).forEach((p) => {
        svg.appendChild(el("rect", { x: xAt(p.at), y: padT, width: Math.max(4, xAt(p.end) - xAt(p.at)), height: plotH, fill: "rgba(13,148,136,0.16)" }));
      });
    }

    const series = (d && d.reaction_series) || [];
    const bucket = (d && d.bucket) || (safeDur / Math.max(1, series.length));
    const maxD = Math.max(1, ...series);
    series.forEach((v, i) => {
      const bw = Math.max(2, (bucket / safeDur) * plotW - 1.5);
      const bh = (v / maxD) * (plotH * 0.62);
      svg.appendChild(el("rect", { x: xAt(i * bucket), y: padT + plotH - bh, width: bw, height: bh, rx: 2, fill: "#FB7299", opacity: "0.78" }));
    });

    const curve = data.curve || [];
    if (curve.length >= 2) {
      const pathD = curve.map((pt, i) => (i === 0 ? "M" : "L") + xAt(pt[0]).toFixed(1) + "," + (padT + plotH * (1 - pt[1] / 100)).toFixed(1)).join(" ");
      svg.appendChild(el("path", { d: pathD, fill: "none", stroke: "#14161A", "stroke-width": "2.3", "stroke-linejoin": "round" }));
    }

    for (let i = 0; i <= 6; i++) {
      const t = safeDur * i / 6;
      const tx = el("text", { x: xAt(t), y: H - 8, "text-anchor": i === 0 ? "start" : i === 6 ? "end" : "middle", fill: "#7C8494", "font-size": "11", "font-family": "monospace" });
      tx.textContent = clock(t);
      svg.appendChild(tx);
    }

    const cross = el("line", { x1: padL, y1: padT, x2: padL, y2: padT + plotH, stroke: "#14161A", "stroke-width": "1", "stroke-dasharray": "3 3", opacity: "0" });
    svg.appendChild(cross);

    const retAt = (t) => {
      if (!curve.length) return null;
      if (t <= curve[0][0]) return curve[0][1];
      for (let i = 1; i < curve.length; i++) {
        if (t <= curve[i][0]) {
          const span = curve[i][0] - curve[i - 1][0] || 1;
          return curve[i - 1][1] + ((t - curve[i - 1][0]) / span) * (curve[i][1] - curve[i - 1][1]);
        }
      }
      return curve[curve.length - 1][1];
    };

    const overlay = el("rect", { x: padL, y: padT, width: plotW, height: plotH, fill: "transparent", style: "cursor:crosshair" });
    overlay.addEventListener("mousemove", (e) => {
      const rect = svg.getBoundingClientRect();
      const rx = ((e.clientX - rect.left) / rect.width) * W;
      const t = Math.max(0, Math.min(safeDur, ((rx - padL) / plotW) * safeDur));
      cross.setAttribute("x1", xAt(t));
      cross.setAttribute("x2", xAt(t));
      cross.setAttribute("opacity", "0.75");
      const idx = Math.min(series.length - 1, Math.max(0, Math.floor(t / bucket)));
      const parts = [];
      const rv = retAt(t);
      if (rv !== null) parts.push(`留存 ${rv.toFixed(1)}%`);
      if (series.length) parts.push(`弹幕反应 ${series[idx]} 条`);
      const sub = data.subtitles && data.subtitles[idx];
      tip.innerHTML = `<div class="tt-time">${clock(t)}</div><div>${parts.join(" · ")}</div>${sub ? `<div class="tt-sub">“${esc(sub)}”</div>` : ""}`;
      tip.style.opacity = "1";
      const px = e.clientX - rect.left;
      tip.style.left = (px > rect.width * 0.62 ? Math.max(8, px - 260) : px + 14) + "px";
      tip.style.top = "12px";
    });
    overlay.addEventListener("mouseleave", () => { cross.setAttribute("opacity", "0"); tip.style.opacity = "0"; });
    svg.appendChild(overlay);
  }

  // ---- 2. Hook Scorer ----
  function runHook() {
    try {
      const data = callWasm("hook", $("input-hook").value);
      const html = data.results.map((r, idx) => {
        const cls = r.band === "强" ? "good" : r.band === "可用" ? "warn" : "bad";
        const props = data.order.map((k) => {
          const v = r.properties[k] || 0;
          return `<div class="prop-row"><span>${esc(k)}</span><span class="mono">${v}</span><div class="bar-track"><div class="bar-fill ${barClass(v)}" style="width:${v}%"></div></div></div>`;
        }).join("");
        const reds = (r.red_lines || []).map((m) => `<div class="redline">红线（-15）：${esc(m)}</div>`).join("");
        return `
          <div class="card">
            <div class="card-head">
              <h3>#${idx + 1} · ${esc(r.hook)}</h3>
              <span class="pill ${cls}">${r.verdict} 分 · ${esc(r.band)}</span>
            </div>
            ${props}
            ${reds}
            <div class="excerpt">公式：<strong>${esc(r.formula)}</strong> · 最弱项：<strong>${esc(r.weakest)}</strong>（${esc(data.fixes[r.weakest] || "")}）</div>
          </div>`;
      }).join("");
      $("out-hook").innerHTML = html + `<p class="hint" style="margin-top:12px">启发式打分，未在 B站真实数据上校准。低分是回头再看的理由，高分什么也不保证。</p>`;
    } catch (e) {
      renderError("out-hook", e);
    }
  }

  // ---- 3. Humanizer ----
  function runHuman() {
    try {
      const data = callWasm("human", $("input-human").value);
      const r = data.report;
      const cls = r.band === "像人话" ? "good" : r.band === "有点AI味" ? "warn" : "bad";
      const props = data.order.map((k) => {
        const v = r.properties[k] || 0;
        return `<div class="prop-row"><span>${esc(k)}</span><span class="mono">${v}</span><div class="bar-track"><div class="bar-fill ${barClass(v)}" style="width:${v}%"></div></div></div>`;
      }).join("");
      const findings = (r.findings || []).length
        ? r.findings.map((f) => `
            <li class="signal-item">
              <div class="signal-top">
                <span class="tc">${f.line > 0 ? "第 " + f.line + " 行" : "全文"} · ${esc(f.matched)}</span>
                <span class="pill warn">${esc(f.category)}</span>
              </div>
              <div class="excerpt">建议：${esc(f.suggest)}</div>
            </li>`).join("")
        : `<div class="hint" style="margin:8px 0 0">没检出明显的 AI 腔、黑话或过长句子。</div>`;
      $("out-human").innerHTML = `
        <div class="kpis">
          <div class="kpi"><div class="kpi-label">“像人话”得分</div><div class="kpi-val">${r.score}</div><div class="kpi-sub"><span class="pill ${cls}">${esc(r.band)}</span></div></div>
          <div class="kpi"><div class="kpi-label">口播体量</div><div class="kpi-val">${r.spoken_units}</div><div class="kpi-sub">${r.chars} 字 · ${r.sentences} 句 · 约 ${(r.spoken_units / 250).toFixed(1)} 分钟</div></div>
          <div class="kpi"><div class="kpi-label">检出问题 / 隐形字符</div><div class="kpi-val">${(r.findings || []).length} / ${r.invisible_count}</div><div class="kpi-sub">最弱项：${esc(r.weakest)}</div></div>
        </div>
        <div class="card"><h3>五项体检</h3>${props}</div>
        <div class="card"><h3>具体改动点</h3><ul class="signal-list">${findings}</ul></div>`;
    } catch (e) {
      renderError("out-human", e);
    }
  }

  function cleanHuman() {
    try {
      const res = callWasm("humanClean", $("input-human").value);
      $("input-human").value = res.text;
      runHuman();
    } catch (e) {
      renderError("out-human", e);
    }
  }

  // ---- 4. Title + Cover ----
  function runTitle() {
    try {
      const t = $("input-title").value;
      const c = $("input-cover").value;
      const r = callWasm("title", t, c);
      const cls = r.score >= 85 ? "good" : r.score >= 65 ? "warn" : "bad";
      const issues = (r.issues || []).map((it) => `
        <li class="signal-item">
          <div class="signal-top"><span class="tc">${esc(it.kind)}</span><span class="pill bad">需修改</span></div>
          <div class="excerpt">${esc(it.message)}</div>
        </li>`).join("");
      const goods = (r.good || []).map((g) => `<span class="chip">✓ ${esc(g)}</span>`).join("");

      $("out-title").innerHTML = `
        <div class="card">
          <div class="preview-wrap">
            <div>
              <div class="card-head">
                <h2>联检结果</h2>
                <span class="pill ${cls}">${r.score}/100</span>
              </div>
              <p class="hint">${r.chars} 字符 · 显示宽约 ${Math.round(r.width)} 字（手机双列约 24 字处折叠）</p>
              <div class="chips" style="margin-bottom:12px">${goods || ""}</div>
              <ul class="signal-list">${issues || `<li class="signal-item"><div class="excerpt">没有发现明显问题，可以上。</div></li>`}</ul>
            </div>
            <div>
              <div class="field-label" style="margin-top:0">手机双列卡片 + 16:9 安全区预览</div>
              <div class="phone-card">
                <div class="phone-cover-43">
                  <div class="safe-169"><span class="safe-label">16:9 安全区</span></div>
                  <div class="cover-text">${esc(c || "封面大字")}</div>
                </div>
                <div class="phone-body">
                  <div class="phone-title">${esc(t)}</div>
                  <div class="phone-up">UP主预览 · 刚刚</div>
                </div>
              </div>
            </div>
          </div>
        </div>`;
    } catch (e) {
      renderError("out-title", e);
    }
  }

  // ---- 5. Cut & Chapters ----
  async function loadSampleCut() {
    try {
      const tr = await fetch("samples/transcript.srt").then((r) => r.text());
      state.cutRaw = tr;
      state.cutName = "transcript.srt";
      $("file-cut").closest(".dropzone").classList.add("loaded");
      $("name-cut").textContent = "已加载 samples/transcript.srt";
      runCut();
    } catch (e) {
      renderError("out-cut", e);
    }
  }

  function runCut() {
    try {
      const floor = parseFloat($("input-floor").value) || 0.45;
      const fps = parseFloat($("input-fps").value) || 30;
      const target = parseInt($("input-chapters").value, 10) || 6;
      const cutData = callWasm("cut", state.cutRaw, floor, fps, state.cutName || "rough_cut");
      const chapData = callWasm("chapters", state.cutRaw, target);
      state.lastEDL = cutData.edl;
      state.lastMarkers = cutData.markers;
      $("btn-dl-edl").disabled = !state.lastEDL;
      $("btn-dl-markers").disabled = !state.lastMarkers;

      const rep = cutData.report;
      const pct = rep.duration > 0 ? (rep.removed / rep.duration * 100).toFixed(1) : "0.0";
      const kindMap = { DEAD: "停顿", FILLER: "口癖", REPEAT: "重说" };
      const cutRows = (rep.cuts || []).map((c) => `
        <tr>
          <td><span class="pill ${c.kind === "REPEAT" ? "bad" : c.kind === "FILLER" ? "warn" : ""}">${kindMap[c.kind] || c.kind}</span></td>
          <td class="mono">${c.start.toFixed(2)}s → ${c.end.toFixed(2)}s</td>
          <td class="mono">${(c.end - c.start).toFixed(2)}s</td>
          <td>${esc(c.why)}</td>
        </tr>`).join("");

      const chapRows = (chapData.chapters || []).map((ch) => `
        <tr>
          <td class="mono">${esc(ch.label)}</td>
          <td>${esc(ch.draft_title)}</td>
          <td class="mono">${Math.round(ch.seconds)}s</td>
        </tr>`).join("");

      const probs = (chapData.problems || []).map((p) => `<div class="redline">${esc(p)}</div>`).join("");

      $("out-cut").innerHTML = `
        <div class="kpis">
          <div class="kpi"><div class="kpi-label">原时长 → 粗剪后</div><div class="kpi-val">${clock(rep.duration)} → ${clock(rep.out)}</div><div class="kpi-sub">共 ${(rep.cuts || []).length} 处 · 缩短 ${pct}%</div></div>
          <div class="kpi"><div class="kpi-label">分段章节草稿</div><div class="kpi-val">${(chapData.chapters || []).length} 段</div><div class="kpi-sub"><span class="pill ${chapData.valid ? "good" : "warn"}">${chapData.valid ? "符合 B站官方规则" : "改用评论区时间戳"}</span></div></div>
        </div>
        <div class="card">
          <h3>粗剪决策表（支持右上角/左侧导出 EDL 或 PR·达芬奇 Markers CSV）</h3>
          <table class="data-table"><thead><tr><th>类型</th><th>时间区间</th><th>时长</th><th>原因</th></tr></thead><tbody>${cutRows}</tbody></table>
        </div>
        <div class="card">
          <h3>分段章节草稿（发布过审后设置，请按口吻重命名每一段）</h3>
          ${probs}
          <table class="data-table"><thead><tr><th>起点</th><th>话题草稿（待重命名）</th><th>时长</th></tr></thead><tbody>${chapRows}</tbody></table>
        </div>`;
    } catch (e) {
      renderError("out-cut", e);
    }
  }

  // ---- 6. Viral ----
  async function loadSampleViral() {
    try {
      const raw = await fetch("samples/collected.json").then((r) => r.text());
      state.viralRaw = raw;
      $("file-viral").closest(".dropzone").classList.add("loaded");
      $("name-viral").textContent = "已加载 samples/collected.json";
      runViral();
    } catch (e) {
      renderError("out-viral", e);
    }
  }

  function runViral() {
    try {
      const minMult = parseFloat($("input-min-mult").value) || 1.5;
      const rep = callWasm("viral", state.viralRaw, minMult);
      const rows = (rep.outliers || []).map((o) => {
        const ratios = o.ratio_multiples
          ? Object.entries(o.ratio_multiples).map(([k, v]) => `${k}×${v}`).join(" · ")
          : "";
        return `
          <li class="signal-item">
            <div class="signal-top">
              <span class="tc">${o.multiple.toFixed(2)}x · ${esc(o.title)}</span>
              <span class="pill ${o.type ? "pink" : ""}">${esc(o.type || "播放胜出")}</span>
            </div>
            <div class="excerpt">${esc(o.up)} · 播放 ${Math.round(o.view).toLocaleString()}（中位数 ${Math.round(o.median).toLocaleString()}） · 公式：${esc(o.formula)}${ratios ? " · " + esc(ratios) : ""}</div>
          </li>`;
      }).join("");
      const thin = (rep.skipped_thin || []).length
        ? `<p class="hint" style="margin-top:12px">已跳过视频不足 4 条的 UP 主：${rep.skipped_thin.map((t) => `${esc(t.up)}（${t.videos}）`).join("、")}</p>`
        : "";
      $("out-viral").innerHTML = `
        <div class="kpis">
          <div class="kpi"><div class="kpi-label">扫描视频 / UP 主</div><div class="kpi-val">${rep.videos} / ${rep.ups}</div></div>
          <div class="kpi"><div class="kpi-label">超过 ${rep.min}x 爆款</div><div class="kpi-val">${(rep.outliers || []).length}</div></div>
        </div>
        <div class="card">
          <h3>按超出 UP 主自身中位数倍数排序</h3>
          <ul class="signal-list">${rows || `<li class="signal-item">没有达到 ${rep.min}x 的视频，试着调低倍数阈值。</li>`}</ul>
          ${thin}
        </div>`;
    } catch (e) {
      renderError("out-viral", e);
    }
  }

  // Event wiring
  $("btn-demo-dm").addEventListener("click", loadSampleDanmaku);
  $("btn-demo-dm-2").addEventListener("click", loadSampleDanmaku);
  $("btn-run-dm").addEventListener("click", runDanmaku);
  $("btn-dl-html").addEventListener("click", () => {
    if (state.lastHTML) downloadText("bili-report.html", state.lastHTML, "text/html;charset=utf-8");
  });

  $("btn-demo-hook").addEventListener("click", () => {
    $("input-hook").value = [
      "大家好我是小明，今天先点个一键三连，话不多说分享一个超级神器",
      "你白干 3 小时剪的 B站视频，观众前 30 秒为什么划走？弹幕早把原因写在了屏幕上。",
      "我花了 30 天只用 Go 写 B站分析工具，最后把一半功能全删了。"
    ].join("\n");
    runHook();
  });
  $("btn-run-hook").addEventListener("click", runHook);

  $("btn-demo-human").addEventListener("click", () => {
    $("input-human").value =
      "### 深度解析\n\n" +
      "**值得注意的是**，在当今这个短视频竞争激烈的时代，我们需要找准底层逻辑和核心抓手来全方位赋能内容创作。\n" +
      "不仅如此，首先我们要搭建选题闭环，其次要打破传统剪辑维度，最后实现降维打击。\n" +
      "综上所述，显而易见这是一个令人印象深刻的颠覆性方案，希望这期视频对你有所帮助，欢迎在评论区留言讨论。";
    runHuman();
  });
  $("btn-run-human").addEventListener("click", runHuman);
  $("btn-clean-human").addEventListener("click", cleanHuman);

  $("btn-demo-title").addEventListener("click", () => {
    $("input-title").value = "用 Go 写了个 B站弹幕工具，3 秒抓出观众空降点";
    $("input-cover").value = "别再盲剪开头";
    runTitle();
  });
  $("btn-run-title").addEventListener("click", runTitle);
  $("input-title").addEventListener("input", () => { if (state.ready && $("input-title").value.trim()) runTitle(); });
  $("input-cover").addEventListener("input", () => { if (state.ready && $("input-title").value.trim()) runTitle(); });

  $("btn-demo-cut").addEventListener("click", loadSampleCut);
  $("btn-run-cut").addEventListener("click", runCut);
  $("btn-dl-edl").addEventListener("click", () => {
    if (state.lastEDL) downloadText("bili-rough-cut.edl", state.lastEDL, "text/plain;charset=utf-8");
  });
  $("btn-dl-markers").addEventListener("click", () => {
    if (state.lastMarkers) downloadText("bili-markers.csv", state.lastMarkers, "text/csv;charset=utf-8");
  });

  $("btn-demo-viral").addEventListener("click", loadSampleViral);
  $("btn-run-viral").addEventListener("click", runViral);

  // Boot WASM
  async function boot() {
    const status = $("wasm-status");
    try {
      const go = new Go();
      let result;
      if (WebAssembly.instantiateStreaming) {
        result = await WebAssembly.instantiateStreaming(fetch("bili.wasm"), go.importObject);
      } else {
        const buf = await fetch("bili.wasm").then((r) => r.arrayBuffer());
        result = await WebAssembly.instantiate(buf, go.importObject);
      }
      go.run(result.instance);
      state.ready = true;
      status.textContent = `本地引擎已就绪（bili ${window.BiliWasm.version()}）`;
      status.classList.add("ready");

      // Populate 21 hook formulas reference
      const fset = JSON.parse(window.BiliWasm.formulas());
      if (fset && fset.hooks) {
        $("formula-list").innerHTML = fset.hooks.map((f, i) => `
          <div class="formula-item">
            <strong>${i + 1}. ${esc(f.name)}</strong> · ${esc(f.shape)}<br>
            <span style="color:var(--muted)">例：${esc(f.example)}</span>
          </div>`).join("");
      }
    } catch (err) {
      status.textContent = "WASM 加载失败（需通过 HTTP 服务打开）";
      status.classList.add("err");
      console.error(err);
    }
  }

  boot();
})();

// Package report renders a self-contained, zero-dependency offline HTML
// diagnostic report combining Bilibili danmaku signals, audience retention,
// and spoken transcript snippets.
package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"os"
	"strings"

	"github.com/venciallee/bilibili-agent-skill/internal/danmaku"
	"github.com/venciallee/bilibili-agent-skill/internal/retention"
	"github.com/venciallee/bilibili-agent-skill/internal/transcript"
)

// Input bundles whatever signals the creator supplied. At least one of Danmaku
// or Retention should be non-nil.
type Input struct {
	Title      string
	Danmaku    *danmaku.Report
	Retention  *retention.Report
	Curve      *retention.Curve
	Transcript []transcript.Cue
}

type chartData struct {
	Duration   float64        `json:"duration"`
	Bucket     float64        `json:"bucket"`
	Series     []int          `json:"series"`
	Curve      [][2]float64   `json:"curve"`
	Skips      []skipBand     `json:"skips"`
	Confusions []spotItem     `json:"confusions"`
	Peaks      []peakItem     `json:"peaks"`
	Fixes      []spotItem     `json:"fixes"`
	Cliffs     []cliffItem    `json:"cliffs"`
	Subtitles  map[int]string `json:"subtitles"`
}

type skipBand struct {
	From    float64 `json:"from"`
	To      float64 `json:"to"`
	Count   int     `json:"count"`
	Window  string  `json:"window"`
	Label   string  `json:"label"`
	Excerpt string  `json:"excerpt"`
}

type spotItem struct {
	Start   float64  `json:"start"`
	End     float64  `json:"end"`
	Label   string   `json:"label"`
	Count   int      `json:"count"`
	Top     []string `json:"top"`
	Excerpt string   `json:"excerpt"`
}

type peakItem struct {
	Start    float64  `json:"start"`
	End      float64  `json:"end"`
	Label    string   `json:"label"`
	Count    int      `json:"count"`
	Dominant string   `json:"dominant"`
	SharePct int      `json:"share_pct"`
	Top      []string `json:"top"`
	Excerpt  string   `json:"excerpt"`
}

type cliffItem struct {
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Label   string  `json:"label"`
	Lost    float64 `json:"lost"`
	Excerpt string  `json:"excerpt"`
}

type kindBar struct {
	Name  string
	Count int
	Pct   float64
	Color string
}

type viewModel struct {
	Title         string
	DurationLabel string
	TotalDanmaku  int
	HasDanmaku    bool
	HasRetention  bool
	Normalized    bool
	PoolFull      bool
	CoarseCurve   bool
	StartRet      string
	EndRet        string
	HookLeak      string
	HookBand      string
	SlideText     string
	SkipCount     int
	ConfCount     int
	PeakCount     int
	FixCount      int
	Skips         []skipBand
	Confusions    []spotItem
	Peaks         []peakItem
	Fixes         []spotItem
	Cliffs        []cliffItem
	KindBars      []kindBar
	DataJSON      template.JS
}

var kindColors = map[string]string{
	danmaku.Laugh:      "#0D9488",
	danmaku.Hype:       "#FB7299",
	danmaku.Confused:   "#D97706",
	danmaku.Correction: "#EA580C",
	danmaku.Skip:       "#DC2626",
	danmaku.CheckIn:    "#94A3B8",
	danmaku.Support:    "#2563EB",
	danmaku.Other:      "#CBD5E1",
}

// Render returns a complete, offline-ready HTML document.
func Render(in Input) ([]byte, error) {
	vm := buildViewModel(in)
	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, vm); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteFile renders the HTML report and writes it to path.
func WriteFile(path string, in Input) error {
	b, err := Render(in)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func buildViewModel(in Input) viewModel {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "B站视频体检报告"
	}
	dur := 0.0
	if in.Danmaku != nil && in.Danmaku.Duration > dur {
		dur = in.Danmaku.Duration
	}
	if in.Curve != nil && in.Curve.Duration > dur {
		dur = in.Curve.Duration
	}
	if len(in.Transcript) > 0 && transcript.Duration(in.Transcript) > dur {
		dur = transcript.Duration(in.Transcript)
	}
	if dur <= 0 && in.Curve != nil && len(in.Curve.Points) > 0 && !in.Curve.PercentX {
		dur = in.Curve.Points[len(in.Curve.Points)-1].X
	}

	say := func(t float64) string {
		if len(in.Transcript) == 0 {
			return ""
		}
		return transcript.Around(in.Transcript, t, 3, 72)
	}

	vm := viewModel{
		Title:         title,
		DurationLabel: transcript.Clock(dur),
		HasDanmaku:    in.Danmaku != nil,
		HasRetention:  in.Retention != nil,
	}

	cd := chartData{
		Duration:  dur,
		Subtitles: map[int]string{},
	}

	if in.Danmaku != nil {
		d := in.Danmaku
		vm.TotalDanmaku = d.Total
		vm.Normalized = d.Normalized
		vm.PoolFull = d.PoolFull
		cd.Bucket = d.Bucket
		cd.Series = d.Series
		for i := range d.Series {
			if len(in.Transcript) > 0 {
				t := (float64(i) + 0.5) * d.Bucket
				if s := transcript.Around(in.Transcript, t, d.Bucket/2, 56); s != "" {
					cd.Subtitles[i] = s
				}
			}
		}
		for _, sk := range d.Skips {
			sb := skipBand{
				From:    sk.FromMedian,
				To:      sk.Target,
				Count:   sk.Count,
				Window:  fmt.Sprintf("%s–%s", transcript.Clock(sk.FromMin), transcript.Clock(sk.FromMax)),
				Label:   fmt.Sprintf("%s–%s", transcript.Clock(sk.FromMedian), transcript.Clock(sk.Target)),
				Excerpt: say(sk.FromMedian),
			}
			vm.Skips = append(vm.Skips, sb)
			cd.Skips = append(cd.Skips, sb)
		}
		for _, sp := range d.Confusion {
			it := spotItem{
				Start: sp.Start, End: sp.End,
				Label:   fmt.Sprintf("%s–%s", transcript.Clock(sp.Start), transcript.Clock(sp.End)),
				Count:   sp.Count,
				Top:     formatTop(sp.Top),
				Excerpt: say((sp.Start + sp.End) / 2),
			}
			vm.Confusions = append(vm.Confusions, it)
			cd.Confusions = append(cd.Confusions, it)
		}
		for _, pk := range d.Peaks {
			it := peakItem{
				Start: pk.At, End: pk.End,
				Label:    fmt.Sprintf("%s–%s", transcript.Clock(pk.At), transcript.Clock(pk.End)),
				Count:    pk.Count,
				Dominant: pk.Dominant,
				SharePct: int(math.Round(pk.Share * 100)),
				Top:      formatTop(pk.Top),
				Excerpt:  say((pk.At + pk.End) / 2),
			}
			vm.Peaks = append(vm.Peaks, it)
			cd.Peaks = append(cd.Peaks, it)
		}
		for _, fx := range d.Fixes {
			it := spotItem{
				Start: fx.Start, End: fx.End,
				Label:   transcript.Clock(fx.Start),
				Count:   fx.Count,
				Top:     formatTop(fx.Top),
				Excerpt: say(fx.Start),
			}
			vm.Fixes = append(vm.Fixes, it)
			cd.Fixes = append(cd.Fixes, it)
		}
		for _, k := range danmaku.Kinds {
			c := d.Kinds[k]
			if c == 0 {
				continue
			}
			pct := 0.0
			if d.Total > 0 {
				pct = math.Round(float64(c)/float64(d.Total)*1000) / 10
			}
			vm.KindBars = append(vm.KindBars, kindBar{
				Name: k, Count: c, Pct: pct, Color: kindColors[k],
			})
		}
		vm.SkipCount = len(vm.Skips)
		vm.ConfCount = len(vm.Confusions)
		vm.PeakCount = len(vm.Peaks)
		vm.FixCount = len(vm.Fixes)
	}

	if in.Retention != nil {
		r := in.Retention
		vm.StartRet = fmt.Sprintf("%.1f%%", r.Start)
		vm.EndRet = fmt.Sprintf("%.1f%%", r.End)
		vm.HookLeak = fmt.Sprintf("%.1f%%", r.HookLeak)
		vm.HookBand = r.HookBand
		vm.SlideText = fmt.Sprintf("%s %.3f%%", r.SlideUnit, r.SlidePer)
		vm.CoarseCurve = r.Coarse
		if in.Curve != nil {
			for _, pt := range in.Curve.Points {
				sec, ok := in.Curve.Seconds(pt.X)
				if !ok && dur > 0 {
					sec = pt.X / 100.0 * dur
					ok = true
				}
				if ok {
					cd.Curve = append(cd.Curve, [2]float64{math.Round(sec*10) / 10, math.Round(pt.Y*10) / 10})
				}
			}
		}
		for _, cl := range r.Cliffs {
			start, end := cl.From, cl.To
			label := fmt.Sprintf("%.1f%%–%.1f%%", cl.From, cl.To)
			if cl.AtSeconds != nil && in.Curve != nil {
				start = *cl.AtSeconds
				if e, ok := in.Curve.Seconds(cl.To); ok {
					end = e
				} else {
					end = start + 5
				}
				label = fmt.Sprintf("%s–%s", transcript.Clock(start), transcript.Clock(end))
			}
			ci := cliffItem{
				Start:   start,
				End:     end,
				Label:   label,
				Lost:    cl.Lost,
				Excerpt: say((start + end) / 2),
			}
			vm.Cliffs = append(vm.Cliffs, ci)
			cd.Cliffs = append(cd.Cliffs, ci)
		}
	}

	rawJSON, _ := json.Marshal(cd)
	// Prevent closing </script> injection inside inline script.
	safe := strings.ReplaceAll(string(rawJSON), "</", `<\/`)
	vm.DataJSON = template.JS(safe)
	return vm
}

func formatTop(xs []danmaku.TextCount) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, fmt.Sprintf("“%s”×%d", x.Text, x.Count))
	}
	return out
}

var pageTmpl = template.Must(template.New("report").Parse(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · B站体检报告</title>
<style>
  :root {
    --bg: #F7F6F3;
    --surface: #FFFFFF;
    --ink: #14161A;
    --ink-2: #4B5260;
    --muted: #7C8494;
    --line: rgba(20, 22, 26, 0.09);
    --pink: #FB7299;
    --teal: #0D9488;
    --amber: #D97706;
    --red: #DC2626;
    --radius: 14px;
    --mono: "JetBrains Mono", "SF Mono", Menlo, Consolas, monospace;
    --sans: "Inter", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", system-ui, sans-serif;
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    background: var(--bg);
    color: var(--ink);
    font-family: var(--sans);
    line-height: 1.6;
    -webkit-font-smoothing: antialiased;
  }
  .wrap { max-width: 1040px; margin: 0 auto; padding: 36px 24px 64px; }
  header {
    display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between;
    gap: 16px; padding-bottom: 24px; border-bottom: 1px solid var(--line);
  }
  .eyebrow {
    font-family: var(--mono); font-size: 12px; letter-spacing: 0.06em;
    text-transform: uppercase; color: var(--pink); font-weight: 600; margin-bottom: 6px;
  }
  h1 { margin: 0; font-size: 26px; font-weight: 700; letter-spacing: -0.02em; }
  .meta { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 10px; }
  .tag {
    font-size: 12px; padding: 3px 10px; border-radius: 999px;
    background: var(--surface); border: 1px solid var(--line); color: var(--ink-2);
  }
  .tag.warn { background: #FEF3C7; border-color: #FDE68A; color: #92400E; }
  .tag.ok { background: #CCFBF1; border-color: #99F6E4; color: #115E59; }

  .kpis {
    display: grid; grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
    gap: 14px; margin: 24px 0;
  }
  .kpi {
    background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
    padding: 18px 20px; box-shadow: 0 1px 2px rgba(20,22,26,0.03);
  }
  .kpi-label { font-size: 12px; color: var(--muted); }
  .kpi-val {
    font-family: var(--mono); font-size: 26px; font-weight: 700;
    margin-top: 4px; letter-spacing: -0.02em;
  }
  .kpi-sub { font-size: 12px; color: var(--ink-2); margin-top: 4px; }

  .panel {
    background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
    padding: 22px 24px; margin-bottom: 20px; box-shadow: 0 1px 3px rgba(20,22,26,0.03);
  }
  .panel-head {
    display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between;
    gap: 10px; margin-bottom: 14px;
  }
  h2 { margin: 0; font-size: 16px; font-weight: 700; }
  .legend { display: flex; flex-wrap: wrap; gap: 14px; font-size: 12px; color: var(--ink-2); }
  .legend span { display: inline-flex; align-items: center; gap: 6px; }
  .dot { width: 10px; height: 10px; border-radius: 3px; display: inline-block; }

  .chart-wrap { position: relative; width: 100%; }
  svg.timeline { width: 100%; height: auto; display: block; overflow: visible; }
  .tooltip {
    position: absolute; pointer-events: none; opacity: 0; transition: opacity 0.12s ease;
    background: #14161A; color: #F7F6F3; padding: 10px 13px; border-radius: 10px;
    font-size: 12px; max-width: 300px; box-shadow: 0 10px 28px rgba(0,0,0,0.18); z-index: 10;
  }
  .tooltip .tt-time { font-family: var(--mono); font-weight: 700; color: #FCA5A5; margin-bottom: 4px; }
  .tooltip .tt-sub { color: #CBD5E1; margin-top: 4px; line-height: 1.45; }

  .grid-2 { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 18px; }
  .item-list { list-style: none; padding: 0; margin: 0; display: flex; flex-direction: column; gap: 12px; }
  .item {
    padding: 13px 15px; border-radius: 10px; background: var(--bg);
    border: 1px solid rgba(20,22,26,0.05);
  }
  .item-top { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
  .tc { font-family: var(--mono); font-weight: 700; font-size: 13px; }
  .badge { font-family: var(--mono); font-size: 12px; font-weight: 600; }
  .badge.red { color: var(--red); }
  .badge.amber { color: var(--amber); }
  .badge.teal { color: var(--teal); }
  .badge.pink { color: var(--pink); }
  .quote { font-size: 13px; color: var(--ink-2); margin-top: 6px; }
  .chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; }
  .chip {
    font-size: 12px; padding: 2px 8px; border-radius: 6px;
    background: var(--surface); border: 1px solid var(--line); color: var(--ink-2);
  }
  .empty { font-size: 13px; color: var(--muted); padding: 8px 0; }

  .bar-stack {
    display: flex; height: 14px; border-radius: 999px; overflow: hidden;
    background: #E5E7EB; margin: 12px 0 14px;
  }
  .bar-legend { display: flex; flex-wrap: wrap; gap: 12px; font-size: 12px; color: var(--ink-2); }

  footer {
    margin-top: 32px; padding-top: 18px; border-top: 1px solid var(--line);
    font-size: 12px; color: var(--muted); display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px;
  }
  footer a { color: var(--ink-2); text-decoration: none; border-bottom: 1px solid var(--line); }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <div class="eyebrow">bilibili-agent-skill · 本地离线体检报告</div>
      <h1>{{.Title}}</h1>
      <div class="meta">
        <span class="tag">时长 {{.DurationLabel}}</span>
        {{if .HasDanmaku}}<span class="tag">有效弹幕 {{.TotalDanmaku}} 条</span>{{end}}
        {{if .Normalized}}<span class="tag ok">弹幕密度已按留存归一化</span>{{end}}
        {{if .PoolFull}}<span class="tag warn">弹幕池已满：仅含最新一批弹幕</span>{{end}}
        {{if .CoarseCurve}}<span class="tag warn">留存点少于 20 个：断崖位置存在 ±1 采样间隔误差</span>{{end}}
      </div>
    </div>
  </header>

  <section class="kpis">
    {{if .HasRetention}}
    <div class="kpi">
      <div class="kpi-label">开头 30 秒流失</div>
      <div class="kpi-val">{{.HookLeak}}</div>
      <div class="kpi-sub">状态：{{.HookBand}} · 全片 {{.StartRet}} → {{.EndRet}}</div>
    </div>
    <div class="kpi">
      <div class="kpi-label">中段平均滑坡</div>
      <div class="kpi-val" style="font-size:20px">{{.SlideText}}</div>
      <div class="kpi-sub">平稳滑坡靠剪中段，不靠重写</div>
    </div>
    {{end}}
    {{if .HasDanmaku}}
    <div class="kpi">
      <div class="kpi-label">集体空降 / 疑惑聚集</div>
      <div class="kpi-val">{{.SkipCount}} / {{.ConfCount}}</div>
      <div class="kpi-sub">直接指向可剪开头与讲懵段落</div>
    </div>
    <div class="kpi">
      <div class="kpi-label">高能与笑点高峰 / 纠错</div>
      <div class="kpi-val">{{.PeakCount}} / {{.FixCount}}</div>
      <div class="kpi-sub">高峰给 /bili-clip 切片 · 纠错进置顶</div>
    </div>
    {{end}}
  </section>

  <section class="panel">
    <div class="panel-head">
      <h2>时间轴同步视图（悬停查看秒数、弹幕与字幕原话）</h2>
      <div class="legend">
        {{if .HasRetention}}<span><i class="dot" style="background:#14161A"></i>留存曲线</span>{{end}}
        {{if .HasDanmaku}}<span><i class="dot" style="background:#FB7299"></i>弹幕反应密度</span>{{end}}
        <span><i class="dot" style="background:rgba(220,38,38,0.28)"></i>空降跳过段</span>
        <span><i class="dot" style="background:rgba(217,119,6,0.32)"></i>疑惑聚集</span>
        <span><i class="dot" style="background:rgba(13,148,136,0.32)"></i>笑点/高能高峰</span>
      </div>
    </div>
    <div class="chart-wrap">
      <svg id="timeline" class="timeline" viewBox="0 0 960 280" aria-label="时间轴同步诊断图"></svg>
      <div id="tooltip" class="tooltip"></div>
    </div>
  </section>

  <section class="grid-2">
    {{if .HasDanmaku}}
    <div class="panel">
      <div class="panel-head"><h2>空降区间（观众在帮别人跳过）</h2></div>
      {{if .Skips}}
      <ul class="item-list">
        {{range .Skips}}
        <li class="item">
          <div class="item-top"><span class="tc">跳过 {{.Label}}</span><span class="badge red">{{.Count}} 条空降</span></div>
          <div class="quote">在 {{.Window}} 发出{{if .Excerpt}} · 原话：“{{.Excerpt}}”{{end}}</div>
        </li>
        {{end}}
      </ul>
      {{else}}<div class="empty">没有成组的空降弹幕。</div>{{end}}
    </div>

    <div class="panel">
      <div class="panel-head"><h2>疑惑聚集（？与“没懂”扎堆）</h2></div>
      {{if .Confusions}}
      <ul class="item-list">
        {{range .Confusions}}
        <li class="item">
          <div class="item-top"><span class="tc">{{.Label}}</span><span class="badge amber">{{.Count}} 条疑惑</span></div>
          <div class="chips">{{range .Top}}<span class="chip">{{.}}</span>{{end}}</div>
          {{if .Excerpt}}<div class="quote">原话：“{{.Excerpt}}”</div>{{end}}
        </li>
        {{end}}
      </ul>
      {{else}}<div class="empty">没有明显的疑惑聚集。</div>{{end}}
    </div>

    <div class="panel">
      <div class="panel-head"><h2>笑点与高能高峰（切片候选）</h2></div>
      {{if .Peaks}}
      <ul class="item-list">
        {{range .Peaks}}
        <li class="item">
          <div class="item-top"><span class="tc">{{.Label}}</span><span class="badge teal">{{.Dominant}} 占 {{.SharePct}}% · {{.Count}} 条</span></div>
          <div class="chips">{{range .Top}}<span class="chip">{{.}}</span>{{end}}</div>
          {{if .Excerpt}}<div class="quote">原话：“{{.Excerpt}}”</div>{{end}}
        </li>
        {{end}}
      </ul>
      {{else}}<div class="empty">没有明显高于均值的高峰段。</div>{{end}}
    </div>
    {{end}}

    {{if .HasRetention}}
    <div class="panel">
      <div class="panel-head"><h2>留存断崖（观众离开的精确时刻）</h2></div>
      {{if .Cliffs}}
      <ul class="item-list">
        {{range .Cliffs}}
        <li class="item">
          <div class="item-top"><span class="tc">{{.Label}}</span><span class="badge red">-{{printf "%.1f" .Lost}}%</span></div>
          {{if .Excerpt}}<div class="quote">原话：“{{.Excerpt}}”</div>{{end}}
        </li>
        {{end}}
      </ul>
      {{else}}<div class="empty">没有单点陡降，流失主要是平稳滑坡。</div>{{end}}
    </div>
    {{end}}

    {{if .Fixes}}
    <div class="panel">
      <div class="panel-head"><h2>弹幕纠错（放进置顶评论勘误）</h2></div>
      <ul class="item-list">
        {{range .Fixes}}
        <li class="item">
          <div class="item-top"><span class="tc">{{.Label}}</span><span class="badge pink">{{.Count}} 条纠错</span></div>
          <div class="chips">{{range .Top}}<span class="chip">{{.}}</span>{{end}}</div>
          {{if .Excerpt}}<div class="quote">原话：“{{.Excerpt}}”</div>{{end}}
        </li>
        {{end}}
      </ul>
    </div>
    {{end}}
  </section>

  {{if .KindBars}}
  <section class="panel">
    <div class="panel-head"><h2>弹幕构成</h2></div>
    <div class="bar-stack">
      {{range .KindBars}}<div style="width:{{.Pct}}%;background:{{.Color}}" title="{{.Name}} {{.Count}} 条 ({{.Pct}}%)"></div>{{end}}
    </div>
    <div class="bar-legend">
      {{range .KindBars}}<span><i class="dot" style="background:{{.Color}}"></i> {{.Name}} {{.Count}}（{{.Pct}}%）</span>{{end}}
    </div>
  </section>
  {{end}}

  <footer>
    <span>由 bili 本地离线生成 · 不登录、不上传文件、不碰 Cookie · 弹幕分类按字面规则判</span>
    <a href="https://github.com/venciallee/bilibili-agent-skill" target="_blank" rel="noreferrer">github.com/venciallee/bilibili-agent-skill</a>
  </footer>
</div>

<script>
(function() {
  const DATA = {{.DataJSON}};
  const svg = document.getElementById('timeline');
  const tip = document.getElementById('tooltip');
  const NS = 'http://www.w3.org/2000/svg';
  const W = 960, H = 280, padL = 44, padR = 16, padT = 18, padB = 34;
  const plotW = W - padL - padR, plotH = H - padT - padB;
  const dur = Math.max(DATA.duration || 1, 1);

  const el = (tag, attrs) => {
    const n = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs || {})) n.setAttribute(k, v);
    return n;
  };
  const xAt = t => padL + Math.max(0, Math.min(1, t / dur)) * plotW;
  const clock = s => {
    s = Math.max(0, Math.floor(s));
    const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), sec = s % 60;
    const p = v => String(v).padStart(2, '0');
    return h ? h + ':' + p(m) + ':' + p(sec) : m + ':' + p(sec);
  };

  // Horizontal subtle guide lines (0%, 25%, 50%, 75%, 100%)
  for (let p = 0; p <= 100; p += 25) {
    const y = padT + plotH * (1 - p / 100);
    svg.appendChild(el('line', { x1: padL, y1: y, x2: W - padR, y2: y, stroke: 'rgba(20,22,26,0.08)', 'stroke-dasharray': p === 0 ? '' : '3 3' }));
    if (DATA.curve && DATA.curve.length) {
      const tx = el('text', { x: padL - 8, y: y + 4, 'text-anchor': 'end', fill: '#7C8494', 'font-size': '11', 'font-family': 'monospace' });
      tx.textContent = p + '%';
      svg.appendChild(tx);
    }
  }

  // Highlight bands: skips, confusions, peaks
  (DATA.skips || []).forEach(s => {
    svg.appendChild(el('rect', { x: xAt(s.from), y: padT, width: Math.max(4, xAt(s.to) - xAt(s.from)), height: plotH, fill: 'rgba(220,38,38,0.14)' }));
  });
  (DATA.confusions || []).forEach(c => {
    svg.appendChild(el('rect', { x: xAt(c.start), y: padT, width: Math.max(4, xAt(c.end) - xAt(c.start)), height: plotH, fill: 'rgba(217,119,6,0.18)' }));
  });
  (DATA.peaks || []).forEach(p => {
    svg.appendChild(el('rect', { x: xAt(p.start), y: padT, width: Math.max(4, xAt(p.end) - xAt(p.start)), height: plotH, fill: 'rgba(13,148,136,0.16)' }));
  });

  // Danmaku bars
  const series = DATA.series || [];
  const bucket = DATA.bucket || (dur / Math.max(1, series.length));
  const maxD = Math.max(1, ...series);
  series.forEach((v, i) => {
    const bw = Math.max(2, (bucket / dur) * plotW - 1.5);
    const bh = (v / maxD) * (plotH * 0.62);
    svg.appendChild(el('rect', {
      x: xAt(i * bucket), y: padT + plotH - bh, width: bw, height: bh, rx: 2,
      fill: '#FB7299', opacity: '0.78'
    }));
  });

  // Retention curve
  const curve = DATA.curve || [];
  if (curve.length >= 2) {
    const d = curve.map((pt, i) => (i === 0 ? 'M' : 'L') + xAt(pt[0]).toFixed(1) + ',' + (padT + plotH * (1 - pt[1] / 100)).toFixed(1)).join(' ');
    svg.appendChild(el('path', { d, fill: 'none', stroke: '#14161A', 'stroke-width': '2.4', 'stroke-linejoin': 'round' }));
  }

  // Time axis ticks
  const steps = 6;
  for (let i = 0; i <= steps; i++) {
    const t = dur * i / steps;
    const tx = el('text', { x: xAt(t), y: H - 10, 'text-anchor': i === 0 ? 'start' : (i === steps ? 'end' : 'middle'), fill: '#7C8494', 'font-size': '11', 'font-family': 'monospace' });
    tx.textContent = clock(t);
    svg.appendChild(tx);
  }

  // Hover crosshair
  const cross = el('line', { x1: padL, y1: padT, x2: padL, y2: padT + plotH, stroke: '#14161A', 'stroke-width': '1', 'stroke-dasharray': '3 3', opacity: '0' });
  svg.appendChild(cross);

  const retAt = t => {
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

  const overlay = el('rect', { x: padL, y: padT, width: plotW, height: plotH, fill: 'transparent', style: 'cursor:crosshair' });
  overlay.addEventListener('mousemove', e => {
    const rect = svg.getBoundingClientRect();
    const rx = ((e.clientX - rect.left) / rect.width) * W;
    const t = Math.max(0, Math.min(dur, ((rx - padL) / plotW) * dur));
    cross.setAttribute('x1', xAt(t)); cross.setAttribute('x2', xAt(t)); cross.setAttribute('opacity', '0.7');
    const idx = Math.min(series.length - 1, Math.max(0, Math.floor(t / bucket)));
    const lines = [];
    const r = retAt(t);
    if (r !== null) lines.push('留存：' + r.toFixed(1) + '%');
    if (series.length) lines.push('该格反应弹幕：' + series[idx] + ' 条');
    const sub = DATA.subtitles && DATA.subtitles[idx];
    tip.innerHTML = '<div class="tt-time">' + clock(t) + '</div><div>' + lines.join(' · ') + '</div>' + (sub ? '<div class="tt-sub">“' + sub.replace(/</g, '&lt;') + '”</div>' : '');
    tip.style.opacity = '1';
    const px = e.clientX - rect.left;
    tip.style.left = (px > rect.width * 0.65 ? Math.max(8, px - 270) : px + 14) + 'px';
    tip.style.top = '14px';
  });
  overlay.addEventListener('mouseleave', () => { cross.setAttribute('opacity', '0'); tip.style.opacity = '0'; });
  svg.appendChild(overlay);
})();
</script>
</body>
</html>
`))

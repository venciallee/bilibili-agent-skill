//go:build js && wasm

// Command bili-wasm exposes the bili toolbox directly inside the browser via
// WebAssembly. All parsing and scoring runs 100% locally in memory; no file
// leaves the user's device.
package main

import (
	"encoding/json"
	"math"
	"strings"
	"syscall/js"
	"time"

	"github.com/venciallee/bilibili-agent-skill/internal/chapters"
	"github.com/venciallee/bilibili-agent-skill/internal/cut"
	"github.com/venciallee/bilibili-agent-skill/internal/danmaku"
	"github.com/venciallee/bilibili-agent-skill/internal/formula"
	"github.com/venciallee/bilibili-agent-skill/internal/hook"
	"github.com/venciallee/bilibili-agent-skill/internal/human"
	"github.com/venciallee/bilibili-agent-skill/internal/report"
	"github.com/venciallee/bilibili-agent-skill/internal/retention"
	"github.com/venciallee/bilibili-agent-skill/internal/title"
	"github.com/venciallee/bilibili-agent-skill/internal/transcript"
	"github.com/venciallee/bilibili-agent-skill/internal/viral"
)

var version = "1.1.0"

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return errJSON(err.Error())
	}
	return string(b)
}

func errJSON(msg string) string {
	b, _ := json.Marshal(map[string]string{"error": msg})
	return string(b)
}

func argStr(args []js.Value, i int) string {
	if i >= len(args) || args[i].IsUndefined() || args[i].IsNull() {
		return ""
	}
	return args[i].String()
}

func argFloat(args []js.Value, i int, def float64) float64 {
	if i >= len(args) || args[i].IsUndefined() || args[i].IsNull() {
		return def
	}
	f := args[i].Float()
	if math.IsNaN(f) {
		return def
	}
	return f
}

func main() {
	set, _ := formula.Builtin()
	lex, _ := human.Builtin()

	api := map[string]any{
		"version": js.FuncOf(func(_ js.Value, _ []js.Value) any {
			return version
		}),

		"formulas": js.FuncOf(func(_ js.Value, _ []js.Value) any {
			return mustJSON(set)
		}),

		"hook": js.FuncOf(func(_ js.Value, args []js.Value) any {
			raw := argStr(args, 0)
			var lines []string
			for _, l := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
				if strings.TrimSpace(l) != "" {
					lines = append(lines, strings.TrimSpace(l))
				}
			}
			if len(lines) == 0 {
				return errJSON("请输入至少一句开头")
			}
			return mustJSON(map[string]any{
				"results": hook.Rank(lines, set),
				"fixes":   hook.Fix,
				"order":   hook.Order,
			})
		}),

		"human": js.FuncOf(func(_ js.Value, args []js.Value) any {
			raw := argStr(args, 0)
			if strings.TrimSpace(raw) == "" {
				return errJSON("请输入口播文案")
			}
			return mustJSON(map[string]any{
				"report": human.Check(raw, lex),
				"order":  human.Order,
			})
		}),

		"humanClean": js.FuncOf(func(_ js.Value, args []js.Value) any {
			return mustJSON(human.Clean(argStr(args, 0)))
		}),

		"title": js.FuncOf(func(_ js.Value, args []js.Value) any {
			t := argStr(args, 0)
			c := argStr(args, 1)
			if strings.TrimSpace(t) == "" {
				return errJSON("请输入标题")
			}
			return mustJSON(title.Check(t, c, title.Default))
		}),

		"danmaku": js.FuncOf(func(_ js.Value, args []js.Value) any {
			dmRaw := argStr(args, 0)
			trRaw := argStr(args, 1)
			retRaw := argStr(args, 2)
			durArg := argFloat(args, 3, 0)
			label := argStr(args, 4)

			var cues []transcript.Cue
			if strings.TrimSpace(trRaw) != "" {
				var err error
				cues, err = transcript.Parse([]byte(trRaw))
				if err != nil {
					return errJSON("字幕解析失败：" + err.Error())
				}
			}

			var dmRep *danmaku.Report
			var dmFile *danmaku.File
			if strings.TrimSpace(dmRaw) != "" {
				var err error
				dmFile, err = danmaku.Parse([]byte(dmRaw))
				if err != nil {
					return errJSON("弹幕解析失败：" + err.Error())
				}
				if len(dmFile.Items) == 0 {
					return errJSON("文件里没有可分析的弹幕")
				}
			}

			dur := durArg
			if dur <= 0 && len(cues) > 0 {
				dur = transcript.Duration(cues)
			}

			var retCurve *retention.Curve
			var retRep *retention.Report
			if strings.TrimSpace(retRaw) != "" {
				c, err := retention.ParseCSV([]byte(retRaw))
				if err != nil {
					return errJSON("留存 CSV 解析失败：" + err.Error())
				}
				c.Duration = dur
				retCurve = c
				rr := retention.Analyze(c)
				retRep = &rr
			}

			if dmFile == nil && retRep == nil {
				return errJSON("请至少上传弹幕 XML 或留存 CSV")
			}

			if dmFile != nil {
				opt := danmaku.Options{Duration: dur}
				if retCurve != nil {
					if opt.Duration <= 0 && !retCurve.PercentX && len(retCurve.Points) > 0 {
						opt.Duration = retCurve.Points[len(retCurve.Points)-1].X
					}
					retCurve.Duration = opt.Duration
					opt.Retained = retCurve.At
				}
				dr := danmaku.Analyze(dmFile, opt)
				dmRep = &dr
				if retCurve != nil && retCurve.Duration <= 0 {
					retCurve.Duration = dr.Duration
					rr := retention.Analyze(retCurve)
					retRep = &rr
				}
			}

			subtitles := map[int]string{}
			if dmRep != nil && len(cues) > 0 {
				for i := range dmRep.Series {
					t := (float64(i) + 0.5) * dmRep.Bucket
					if s := transcript.Around(cues, t, dmRep.Bucket/2, 56); s != "" {
						subtitles[i] = s
					}
				}
			}

			var curvePts [][2]float64
			if retCurve != nil {
				totalDur := retCurve.Duration
				if totalDur <= 0 && dmRep != nil {
					totalDur = dmRep.Duration
				}
				for _, pt := range retCurve.Points {
					sec, ok := retCurve.Seconds(pt.X)
					if !ok && totalDur > 0 {
						sec = pt.X / 100.0 * totalDur
						ok = true
					}
					if ok {
						curvePts = append(curvePts, [2]float64{math.Round(sec*10) / 10, math.Round(pt.Y*10) / 10})
					}
				}
			}

			skipExcerpts := map[int]string{}
			confExcerpts := map[int]string{}
			peakExcerpts := map[int]string{}
			fixExcerpts := map[int]string{}
			cliffExcerpts := map[int]string{}
			if len(cues) > 0 {
				if dmRep != nil {
					for i, sk := range dmRep.Skips {
						skipExcerpts[i] = transcript.Around(cues, sk.FromMedian, 3, 64)
					}
					for i, sp := range dmRep.Confusion {
						confExcerpts[i] = transcript.Around(cues, (sp.Start+sp.End)/2, 3, 64)
					}
					for i, pk := range dmRep.Peaks {
						peakExcerpts[i] = transcript.Around(cues, (pk.At+pk.End)/2, 3, 64)
					}
					for i, fx := range dmRep.Fixes {
						fixExcerpts[i] = transcript.Around(cues, fx.Start, 3, 64)
					}
				}
				if retRep != nil && retCurve != nil {
					for i, cl := range retRep.Cliffs {
						if cl.AtSeconds != nil {
							end, _ := retCurve.Seconds(cl.To)
							cliffExcerpts[i] = transcript.Around(cues, (*cl.AtSeconds+end)/2, (end-*cl.AtSeconds)/2+2, 64)
						}
					}
				}
			}

			htmlBytes, _ := report.Render(report.Input{
				Title:      label,
				Danmaku:    dmRep,
				Retention:  retRep,
				Curve:      retCurve,
				Transcript: cues,
			})

			return mustJSON(map[string]any{
				"danmaku":        dmRep,
				"retention":      retRep,
				"curve":          curvePts,
				"subtitles":      subtitles,
				"skip_excerpts":  skipExcerpts,
				"conf_excerpts":  confExcerpts,
				"peak_excerpts":  peakExcerpts,
				"fix_excerpts":   fixExcerpts,
				"cliff_excerpts": cliffExcerpts,
				"html":           string(htmlBytes),
			})
		}),

		"cut": js.FuncOf(func(_ js.Value, args []js.Value) any {
			trRaw := argStr(args, 0)
			floor := argFloat(args, 1, 0.45)
			fps := argFloat(args, 2, 30)
			name := argStr(args, 3)
			if strings.TrimSpace(trRaw) == "" {
				return errJSON("请提供字幕文件（SRT / VTT / Whisper JSON / B站 BCC JSON）")
			}
			cues, err := transcript.Parse([]byte(trRaw))
			if err != nil {
				return errJSON("字幕解析失败：" + err.Error())
			}
			if len(cues) == 0 {
				return errJSON("没读到任何字幕行")
			}
			rep := cut.Build(cues, floor)
			rep.Source = name
			return mustJSON(map[string]any{
				"report":  rep,
				"edl":     cut.FormatEDL(rep, name, fps),
				"markers": cut.FormatMarkersCSV(rep, fps),
			})
		}),

		"chapters": js.FuncOf(func(_ js.Value, args []js.Value) any {
			trRaw := argStr(args, 0)
			target := int(argFloat(args, 1, 6))
			if strings.TrimSpace(trRaw) == "" {
				return errJSON("请提供字幕文件")
			}
			cues, err := transcript.Parse([]byte(trRaw))
			if err != nil {
				return errJSON("字幕解析失败：" + err.Error())
			}
			if len(cues) < 6 {
				return errJSON("字幕太短，无法分章节")
			}
			return mustJSON(chapters.Make(cues, target, 30, chapters.Bilibili))
		}),

		"viral": js.FuncOf(func(_ js.Value, args []js.Value) any {
			raw := argStr(args, 0)
			minMult := argFloat(args, 1, 1.5)
			if strings.TrimSpace(raw) == "" {
				return errJSON("请提供 JSON 或 JSONL 视频数据")
			}
			vs, err := viral.Parse([]byte(raw))
			if err != nil {
				return errJSON("数据解析失败：" + err.Error())
			}
			return mustJSON(viral.Rank(vs, minMult, set, time.Now()))
		}),
	}

	js.Global().Set("BiliWasm", js.ValueOf(api))
	select {}
}

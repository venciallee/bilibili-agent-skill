package report

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/venciallee/bilibili-agent-skill/internal/danmaku"
	"github.com/venciallee/bilibili-agent-skill/internal/retention"
	"github.com/venciallee/bilibili-agent-skill/internal/transcript"
)

func TestRenderOfflineHTMLReport(t *testing.T) {
	dmFile, err := danmaku.Load(filepath.Join("..", "..", "testdata", "danmaku.xml"))
	if err != nil {
		t.Fatal(err)
	}
	cues, err := transcript.Load(filepath.Join("..", "..", "testdata", "transcript.srt"))
	if err != nil {
		t.Fatal(err)
	}
	curve, err := retention.LoadCSV(filepath.Join("..", "..", "testdata", "retention.csv"))
	if err != nil {
		t.Fatal(err)
	}
	curve.Duration = transcript.Duration(cues)

	dmRep := danmaku.Analyze(dmFile, danmaku.Options{Duration: curve.Duration, Retained: curve.At})
	retRep := retention.Analyze(curve)

	htmlBytes, err := Render(Input{
		Title:      "示例视频体检",
		Danmaku:    &dmRep,
		Retention:  &retRep,
		Curve:      curve,
		Transcript: cues,
	})
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	html := string(htmlBytes)
	for _, want := range []string{"<!DOCTYPE html>", "示例视频体检", "时间轴同步视图", "空降区间", "留存断崖", "弹幕构成"} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
	// Ensure zero external CDN dependencies
	if strings.Contains(html, "https://cdn.") || strings.Contains(html, "unpkg.com") {
		t.Error("offline HTML report must not reference external CDNs")
	}
}

package hook

import (
	"testing"

	"github.com/venciallee/bilibili-agent-skill/internal/formula"
)

func TestEvaluateComputesAUC(t *testing.T) {
	fs, err := formula.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	tr, fa := true, false
	samples := []EvalSample{
		{Hook: "你白干 3 小时剪的视频，为什么前 30 秒掉了一半人？", Hit: &tr},
		{Hook: "我测了 5 款百元麦克风，200 元以内其实只有一款不翻车。", Hit: &tr},
		{Hook: "千万别再用默认导出参数了，你的码率白白亏了一半。", Hit: &tr},
		{Hook: "大家好我是小明，今天先点个一键三连，话不多说看神器。", Hit: &fa},
		{Hook: "欢迎来到我的频道，今天我们随便聊聊剪辑。", Hit: &fa},
		{Hook: "今天给大家分享一个超级厉害的宝藏工具。", Hit: &fa},
	}
	rep, err := Evaluate(samples, fs)
	if err != nil {
		t.Fatalf("Evaluate() error: %v", err)
	}
	if rep.Total != 6 || rep.Hits != 3 || rep.Misses != 3 {
		t.Fatalf("unexpected counts: %+v", rep)
	}
	if rep.AUC < 0.9 {
		t.Errorf("expected AUC >= 0.9 on clear separation, got %.3f", rep.AUC)
	}
	if rep.HitMean <= rep.MissMean {
		t.Errorf("HitMean %.1f should exceed MissMean %.1f", rep.HitMean, rep.MissMean)
	}
}

func TestParseEvalSamplesJSONLAndRatioInference(t *testing.T) {
	raw := []byte(`
{"hook":"你每天少睡 1 小时，三年会亏掉多少注意力？","views":200000,"median":50000}
{"hook":"大家好我是阿明，先三连再看。","views":30000,"median":50000}
`)
	samples, err := ParseEvalSamples(raw)
	if err != nil {
		t.Fatal(err)
	}
	fs, _ := formula.Builtin()
	rep, err := Evaluate(samples, fs)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Hits != 1 || rep.Misses != 1 {
		t.Fatalf("expected 1 hit + 1 miss from views/median ratio, got %+v", rep)
	}
}

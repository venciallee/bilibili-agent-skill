package human

import (
	"strings"
	"testing"
)

func TestBuiltinLexiconLoads(t *testing.T) {
	lex, err := Builtin()
	if err != nil {
		t.Fatalf("Builtin() error: %v", err)
	}
	if len(lex.Terms) < 40 {
		t.Fatalf("expected >= 40 terms in slop.json, got %d", len(lex.Terms))
	}
}

func TestAISlopScoresLowerThanNaturalSpoken(t *testing.T) {
	lex, err := Builtin()
	if err != nil {
		t.Fatal(err)
	}

	ai := "### 深度解析\n\n" +
		"**值得注意的是**，在当今这个信息爆炸的时代，我们需要找准底层逻辑和核心抓手来全方位赋能创作者。\u200b\n" +
		"不仅如此，首先我们要构建内容闭环，其次要打破传统维度，最后实现降维打击。\n" +
		"综上所述，显而易见这是一个令人印象深刻的颠覆性方案，希望这期视频对你有所帮助，欢迎在评论区留言讨论。"

	natural := "我上周改了三期视频的开头，完播率从 28% 涨到了 41%。\n" +
		"改动其实很小。\n" +
		"以前我总爱一上来先做二十秒自我介绍，再讲背景，结果后台留存曲线前三十秒直接掉下去一大块。\n" +
		"后来我把前三句话全删了，第一秒直接亮结果。弹幕里叫人空降的明显少了。\n" +
		"你可以先拿自己播放最低的那一期试一次，看看前十五秒到底留不留得住人。"

	rAI := Check(ai, lex)
	rNat := Check(natural, lex)

	if rAI.Band != "明显AI腔" {
		t.Errorf("AI script band = %q (score %d), want 明显AI腔", rAI.Band, rAI.Score)
	}
	if rNat.Band != "像人话" {
		t.Errorf("natural script band = %q (score %d), want 像人话; findings=%+v", rNat.Band, rNat.Score, rNat.Findings)
	}
	if rNat.Score-rAI.Score < 40 {
		t.Errorf("expected wide separation, got natural=%d ai=%d", rNat.Score, rAI.Score)
	}
	if rAI.InvisibleCount != 1 {
		t.Errorf("InvisibleCount = %d, want 1", rAI.InvisibleCount)
	}
}

func TestCleanStripsInvisibleAndMarkdown(t *testing.T) {
	in := "\ufeff### 标题\n- **重点**内容\u200b -- 用 `bili` 检查"
	res := Clean(in)
	if res.InvisibleRemoved != 2 {
		t.Errorf("InvisibleRemoved = %d, want 2", res.InvisibleRemoved)
	}
	if res.MarkdownStripped < 4 {
		t.Errorf("MarkdownStripped = %d, want >= 4", res.MarkdownStripped)
	}
	if strings.ContainsAny(res.Text, "*`#") || strings.Contains(res.Text, "\u200b") {
		t.Errorf("cleaned text still has artifacts: %q", res.Text)
	}
}

func TestLongUnbreathableSentenceFlagged(t *testing.T) {
	lex, _ := Builtin()
	long := "如果你每天晚上加班到十一点才回到出租屋打开剪映面对着两个小时没有整理的素材不知道从哪里下手的话那今天这个方法能省你一半时间。"
	rep := Check(long, lex)
	if rep.Properties[Speakable] >= 90 {
		t.Errorf("expected Speakable penalty for long sentence, got %d", rep.Properties[Speakable])
	}
}

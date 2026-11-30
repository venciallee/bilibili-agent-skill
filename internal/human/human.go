// Package human checks a Chinese spoken script for AI fingerprints, written
// transitions, corporate buzzwords, invisible Unicode characters, and
// unbreathable sentences that sound stiff when read out loud on camera.
package human

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"

	assets "github.com/venciallee/bilibili-agent-skill"
	"github.com/venciallee/bilibili-agent-skill/internal/textx"
)

// Property names in display order.
const (
	Cleanliness = "隐形与格式"
	Transitions = "去套话"
	Buzzwords   = "去黑话"
	Speakable   = "可念性"
	Rhythm      = "节奏自然"
)

// Order is the display order of the five humanizer properties.
var Order = []string{Cleanliness, Transitions, Buzzwords, Speakable, Rhythm}

// Term is one entry in slop.json.
type Term struct {
	Term     string `json:"term"`
	Category string `json:"category"`
	Replace  string `json:"replace"`
}

// Lexicon holds the loaded AI-slop word list.
type Lexicon struct {
	Description string `json:"description"`
	Terms       []Term `json:"terms"`
}

// Builtin loads the embedded skills/bili-human/slop.json lexicon.
func Builtin() (*Lexicon, error) {
	var lex Lexicon
	if err := json.Unmarshal(assets.SlopJSON, &lex); err != nil {
		return nil, fmt.Errorf("slop.json: %w", err)
	}
	return &lex, nil
}

// Finding is one actionable issue found in the script.
type Finding struct {
	Line     int    `json:"line"`
	Category string `json:"category"`
	Matched  string `json:"matched"`
	Suggest  string `json:"suggest"`
}

// Report is the full five-property audit of a script.
type Report struct {
	Chars          int            `json:"chars"`
	SpokenUnits    int            `json:"spoken_units"`
	Sentences      int            `json:"sentences"`
	InvisibleCount int            `json:"invisible_count"`
	Properties     map[string]int `json:"properties"`
	Score          int            `json:"score"`
	Band           string         `json:"band"`
	Weakest        string         `json:"weakest"`
	Findings       []Finding      `json:"findings"`
}

// CleanResult is the output of mechanical cleanup (no meaning rewritten).
type CleanResult struct {
	Text             string `json:"text"`
	InvisibleRemoved int    `json:"invisible_removed"`
	MarkdownStripped int    `json:"markdown_stripped"`
	PunctNormalized  int    `json:"punct_normalized"`
}

var (
	mdHeading  = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`)
	mdBullet   = regexp.MustCompile(`(?m)^\s*[-*+]\s+`)
	mdBold     = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__`)
	mdCode     = regexp.MustCompile("`([^`]+)`")
	mdDashSpam = regexp.MustCompile(`\s*--\s*`)
	emDash     = regexp.MustCompile(`—{1,2}`)
	sentSplit  = regexp.MustCompile(`[。！？!?；;\n]+`)
	listEnum   = regexp.MustCompile(`(首先|其次|最后|第一[，,、]|第二[，,、]|第三[，,、]|一方面|另一方面)`)
)

// isInvisible reports whether r is a zero-width, BOM, or formatting control
// rune that survives copy-paste from AI chat interfaces.
func isInvisible(r rune) bool {
	switch r {
	case '\u200b', '\u200c', '\u200d', '\u200e', '\u200f',
		'\u202a', '\u202b', '\u202c', '\u202d', '\u202e',
		'\u2060', '\u2061', '\u2062', '\u2063', '\u2064',
		'\ufeff', '\u00ad':
		return true
	}
	return r >= 0xE0000 && r <= 0xE007F // Unicode tag characters
}

// Clean strips invisible Unicode markers, Markdown syntax left over from chat
// output, and noisy punctuation without changing the author's wording.
func Clean(s string) CleanResult {
	var b strings.Builder
	res := CleanResult{}
	for _, r := range s {
		if isInvisible(r) {
			res.InvisibleRemoved++
			continue
		}
		if r == '\u00a0' || r == '\u202f' {
			res.PunctNormalized++
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()

	// Count and strip markdown artifacts line-by-line / inline.
	strip := func(re *regexp.Regexp, repl string) {
		matches := re.FindAllString(out, -1)
		res.MarkdownStripped += len(matches)
		out = re.ReplaceAllString(out, repl)
	}
	strip(mdHeading, "")
	strip(mdBullet, "")
	strip(mdBold, "$1$2")
	strip(mdCode, "$1")

	if m := mdDashSpam.FindAllString(out, -1); len(m) > 0 {
		res.PunctNormalized += len(m)
		out = mdDashSpam.ReplaceAllString(out, "，")
	}
	res.Text = strings.TrimSpace(out)
	return res
}

func clamp(v float64) int { return int(math.Max(0, math.Min(100, math.Round(v)))) }

// Band labels a human-likeness score.
func Band(score int) string {
	switch {
	case score >= 75:
		return "像人话"
	case score >= 50:
		return "有点AI味"
	default:
		return "明显AI腔"
	}
}

// Check audits text against lex and returns a 5-property report.
func Check(text string, lex *Lexicon) Report {
	rawLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	inv := 0
	for _, r := range text {
		if isInvisible(r) {
			inv++
		}
	}

	var findings []Finding
	if inv > 0 {
		findings = append(findings, Finding{
			Line: 0, Category: Cleanliness,
			Matched: fmt.Sprintf("%d 个隐形 Unicode 字符", inv),
			Suggest: "运行 bili human --clean 清除零宽空格 / BOM",
		})
	}

	mdHits := len(mdHeading.FindAllString(text, -1)) +
		len(mdBullet.FindAllString(text, -1)) +
		len(mdBold.FindAllString(text, -1))
	if mdHits > 0 {
		findings = append(findings, Finding{
			Line: 0, Category: Cleanliness,
			Matched: fmt.Sprintf("%d 处 Markdown 符号（** / ### / 列表）", mdHits),
			Suggest: "提词器口播应为纯段落，用 --clean 去掉排版符号",
		})
	}

	dashCount := len(emDash.FindAllString(text, -1)) + len(mdDashSpam.FindAllString(text, -1))
	spoken := textx.SpokenLen(text)
	if dashCount >= 3 && float64(dashCount)/math.Max(1, float64(spoken)/100.0) > 1.2 {
		findings = append(findings, Finding{
			Line: 0, Category: Cleanliness,
			Matched: fmt.Sprintf("%d 处破折号", dashCount),
			Suggest: "AI 极爱连续用破折号，口播直接断成两句",
		})
	}

	// Sort lexicon longest-first so longer phrases match before shorter substrings.
	var terms []Term
	if lex != nil {
		terms = append([]Term(nil), lex.Terms...)
		sort.SliceStable(terms, func(i, j int) bool {
			return len([]rune(terms[i].Term)) > len([]rune(terms[j].Term))
		})
	}

	transitionHits := 0
	buzzHits := 0
	longSentCount := 0
	deStackCount := 0
	enumHits := 0

	for idx, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lineNo := idx + 1
		scan := trimmed
		for _, t := range terms {
			if strings.Contains(scan, t.Term) {
				c := strings.Count(scan, t.Term)
				scan = strings.ReplaceAll(scan, t.Term, " ")
				if t.Category == "空洞黑话" {
					buzzHits += c
				} else {
					transitionHits += c
				}
				findings = append(findings, Finding{
					Line:     lineNo,
					Category: t.Category,
					Matched:  t.Term,
					Suggest:  t.Replace,
				})
			}
		}

		if m := listEnum.FindAllString(trimmed, -1); len(m) > 0 {
			enumHits += len(m)
		}

		for _, seg := range sentSplit.Split(trimmed, -1) {
			seg = strings.TrimSpace(seg)
			if seg == "" {
				continue
			}
			// Check long unbreathable clauses (separated by commas too? No, check full sentences > 38 and clauses > 28).
			n := textx.SpokenLen(seg)
			if n > 38 {
				longSentCount++
				findings = append(findings, Finding{
					Line:     lineNo,
					Category: Speakable,
					Matched:  fmt.Sprintf("长句（%d 字）“%s”", n, clipRunes(seg, 24)),
					Suggest:  "拆成两句，一口气超过 35 字对着镜头念容易喘不上气",
				})
			}
			// Heavy "的" stacking inside a single sentence reads like translated prose.
			if strings.Count(seg, "的") >= 4 && n <= 45 {
				deStackCount++
				findings = append(findings, Finding{
					Line:     lineNo,
					Category: Speakable,
					Matched:  fmt.Sprintf("一句连用 %d 个“的”：“%s”", strings.Count(seg, "的"), clipRunes(seg, 22)),
					Suggest:  "把多层定语拆成短主谓句",
				})
			}
		}
	}

	// Sentence-length variance for rhythm naturalness.
	var lens []float64
	for _, seg := range sentSplit.Split(text, -1) {
		if n := textx.SpokenLen(seg); n >= 2 {
			lens = append(lens, float64(n))
		}
	}
	monotonePenalty := 0.0
	if len(lens) >= 5 {
		sd := stdDev(lens)
		if sd < 3.5 {
			monotonePenalty = 22
			findings = append(findings, Finding{
				Line:     0,
				Category: Rhythm,
				Matched:  fmt.Sprintf("句长几乎一致（标准差 %.1f 字）", sd),
				Suggest:  "长短句混排：短句砸结论，长句补细节",
			})
		}
	}
	if enumHits >= 3 {
		findings = append(findings, Finding{
			Line:     0,
			Category: Rhythm,
			Matched:  fmt.Sprintf("模板化序号/过渡词出现 %d 次（首先/其次/第一/第二…）", enumHits),
			Suggest:  "去掉总分总模板，直接按观众最关心的顺序往下推",
		})
	}

	// Normalize hit counts per 200 spoken units so a 1500-word script isn't
	// unfairly crushed by one stray word, while a short paragraph still flags clearly.
	scale := math.Max(1.0, float64(spoken)/200.0)
	cleanScore := clamp(100 - float64(inv)*18 - float64(mdHits)*12 - math.Max(0, float64(dashCount-2))*6)
	transScore := clamp(100 - float64(transitionHits)/scale*22)
	buzzScore := clamp(100 - float64(buzzHits)/scale*25)
	speakScore := clamp(100 - float64(longSentCount)/scale*20 - float64(deStackCount)/scale*16)
	rhythmScore := clamp(100 - math.Max(0, float64(enumHits-1))*15 - monotonePenalty)

	props := map[string]int{
		Cleanliness: cleanScore,
		Transitions: transScore,
		Buzzwords:   buzzScore,
		Speakable:   speakScore,
		Rhythm:      rhythmScore,
	}

	sum, lo, weakest := 0, 101, ""
	for _, k := range Order {
		sum += props[k]
		if props[k] < lo {
			lo, weakest = props[k], k
		}
	}
	// Weakest-link weighting (65% mean + 35% weakest) matches hook scoring philosophy.
	score := clamp(0.65*float64(sum)/float64(len(Order)) + 0.35*float64(lo))

	return Report{
		Chars:          countVisibleRunes(text),
		SpokenUnits:    spoken,
		Sentences:      len(lens),
		InvisibleCount: inv,
		Properties:     props,
		Score:          score,
		Band:           Band(score),
		Weakest:        weakest,
		Findings:       findings,
	}
}

func countVisibleRunes(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.IsSpace(r) && !isInvisible(r) {
			n++
		}
	}
	return n
}

func stdDev(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	m := 0.0
	for _, x := range xs {
		m += x
	}
	m /= float64(len(xs))
	v := 0.0
	for _, x := range xs {
		v += (x - m) * (x - m)
	}
	return math.Sqrt(v / float64(len(xs)))
}

func clipRunes(s string, max int) string {
	r := []rune(s)
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}

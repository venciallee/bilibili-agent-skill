package hook

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/venciallee/bilibili-agent-skill/internal/formula"
)

// EvalSample is one labelled real opening used to calibrate hook scoring.
// Supply either Hit directly, or Views + Median (Hit is inferred when
// Views/Median >= 1.5).
type EvalSample struct {
	Hook   string  `json:"hook"`
	Hit    *bool   `json:"hit,omitempty"`
	Views  float64 `json:"views,omitempty"`
	Median float64 `json:"median,omitempty"`
	Label  string  `json:"label,omitempty"`
}

// PropEval reports how well a single property separates hits from misses.
type PropEval struct {
	HitMean  float64 `json:"hit_mean"`
	MissMean float64 `json:"miss_mean"`
	AUC      float64 `json:"auc"`
}

// EvalReport summarizes an empirical evaluation of Score against real samples.
type EvalReport struct {
	Total      int                 `json:"total"`
	Hits       int                 `json:"hits"`
	Misses     int                 `json:"misses"`
	HitMean    float64             `json:"hit_mean"`
	MissMean   float64             `json:"miss_mean"`
	AUC        float64             `json:"auc"`
	BestCut    int                 `json:"best_cut"`
	BestAcc    float64             `json:"best_acc"`
	Properties map[string]PropEval `json:"properties"`
}

// LoadEvalSamples reads a JSON array or JSON Lines file of EvalSample records.
func LoadEvalSamples(path string) ([]EvalSample, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseEvalSamples(raw)
}

// ParseEvalSamples parses a JSON array or JSON Lines payload of EvalSample.
func ParseEvalSamples(raw []byte) ([]EvalSample, error) {
	trim := bytes.TrimSpace(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf")))
	if len(trim) == 0 {
		return nil, fmt.Errorf("评估样本为空")
	}
	var out []EvalSample
	if trim[0] == '[' {
		if err := json.Unmarshal(trim, &out); err != nil {
			return nil, fmt.Errorf("评估样本 JSON: %w", err)
		}
		return out, nil
	}
	sc := bufio.NewScanner(bytes.NewReader(trim))
	sc.Buffer(make([]byte, 256*1024), 16*1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var s EvalSample
		if err := json.Unmarshal(line, &s); err != nil {
			return nil, fmt.Errorf("第 %d 行不是合法 JSON: %w", n, err)
		}
		out = append(out, s)
	}
	return out, sc.Err()
}

// Evaluate scores every labelled sample and computes ROC-AUC (Mann-Whitney U)
// and optimal threshold accuracy overall and per property.
func Evaluate(samples []EvalSample, fs *formula.Set) (EvalReport, error) {
	type scored struct {
		hit bool
		res Result
	}
	var rows []scored
	for _, s := range samples {
		if s.Hook == "" {
			continue
		}
		var hit bool
		switch {
		case s.Hit != nil:
			hit = *s.Hit
		case s.Median > 0 && s.Views > 0:
			hit = s.Views/s.Median >= 1.5
		default:
			continue
		}
		rows = append(rows, scored{hit: hit, res: Score(s.Hook, fs)})
	}
	var hitV, missV []float64
	propHits := map[string][]float64{}
	propMiss := map[string][]float64{}
	for _, r := range rows {
		if r.hit {
			hitV = append(hitV, float64(r.res.Verdict))
			for _, k := range Order {
				propHits[k] = append(propHits[k], float64(r.res.Properties[k]))
			}
		} else {
			missV = append(missV, float64(r.res.Verdict))
			for _, k := range Order {
				propMiss[k] = append(propMiss[k], float64(r.res.Properties[k]))
			}
		}
	}
	if len(hitV) == 0 || len(missV) == 0 {
		return EvalReport{}, fmt.Errorf("需要同时包含正例（hit=true）和负例（hit=false），当前正例 %d、负例 %d", len(hitV), len(missV))
	}

	bestCut, bestAcc := 50, 0.0
	for cut := 10; cut <= 90; cut++ {
		correct := 0
		for _, v := range hitV {
			if v >= float64(cut) {
				correct++
			}
		}
		for _, v := range missV {
			if v < float64(cut) {
				correct++
			}
		}
		acc := float64(correct) / float64(len(hitV)+len(missV))
		if acc > bestAcc {
			bestAcc, bestCut = acc, cut
		}
	}

	props := map[string]PropEval{}
	for _, k := range Order {
		props[k] = PropEval{
			HitMean:  r1(mean(propHits[k])),
			MissMean: r1(mean(propMiss[k])),
			AUC:      r3(rocAUC(propHits[k], propMiss[k])),
		}
	}

	return EvalReport{
		Total:      len(rows),
		Hits:       len(hitV),
		Misses:     len(missV),
		HitMean:    r1(mean(hitV)),
		MissMean:   r1(mean(missV)),
		AUC:        r3(rocAUC(hitV, missV)),
		BestCut:    bestCut,
		BestAcc:    r3(bestAcc),
		Properties: props,
	}, nil
}

// rocAUC computes exact Mann-Whitney U ROC-AUC with 0.5 tie credit.
func rocAUC(hits, misses []float64) float64 {
	if len(hits) == 0 || len(misses) == 0 {
		return 0.5
	}
	sortedMiss := append([]float64(nil), misses...)
	sort.Float64s(sortedMiss)
	wins := 0.0
	for _, h := range hits {
		// Count strictly less + 0.5 * equal
		lo := sort.SearchFloat64s(sortedMiss, h)
		hi := lo
		for hi < len(sortedMiss) && sortedMiss[hi] == h {
			hi++
		}
		wins += float64(lo) + 0.5*float64(hi-lo)
	}
	return wins / float64(len(hits)*len(misses))
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func r1(v float64) float64 { return math.Round(v*10) / 10 }
func r3(v float64) float64 { return math.Round(v*1000) / 1000 }

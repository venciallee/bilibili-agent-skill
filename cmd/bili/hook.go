package main

import (
	"flag"
	"fmt"

	"github.com/venciallee/bilibili-agent-skill/internal/formula"
	"github.com/venciallee/bilibili-agent-skill/internal/hook"
)

func cmdHook(args []string) error {
	fs := flag.NewFlagSet("hook", flag.ContinueOnError)
	one := fs.String("hook", "", "给单独一句钩子打分")
	evalPath := fs.String("eval", "", "用真实标注样本（JSON/JSONL）评估打分器 ROC-AUC 与最优分档线")
	asJSON := fs.Bool("json", false, "输出 JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	set, err := formula.Builtin()
	if err != nil {
		return err
	}
	if *evalPath != "" {
		samples, err := hook.LoadEvalSamples(*evalPath)
		if err != nil {
			return err
		}
		ev, err := hook.Evaluate(samples, set)
		if err != nil {
			return err
		}
		if *asJSON {
			return emitJSON(ev)
		}
		fmt.Printf("\n  真实样本校准报告   %s\n  ────────────────────\n", *evalPath)
		fmt.Printf("    样本数    %d（正例 %d · 负例 %d）\n", ev.Total, ev.Hits, ev.Misses)
		fmt.Printf("    均值对比  正例 %.1f  vs  负例 %.1f\n", ev.HitMean, ev.MissMean)
		fmt.Printf("    ROC-AUC   %.3f（0.500 = 瞎猜，0.70+ = 有区分度）\n", ev.AUC)
		fmt.Printf("    最优分界  %d 分（准确率 %.1f%%）\n\n", ev.BestCut, ev.BestAcc*100)
		fmt.Println("  分项表现")
		for _, k := range hook.Order {
			p := ev.Properties[k]
			fmt.Printf("    %s   正例 %5.1f  vs  负例 %5.1f   AUC %.3f\n", k, p.HitMean, p.MissMean, p.AUC)
		}
		fmt.Println("\n  如果单维度 AUC 接近 0.50，说明该项在你的真实样本里没有区分力，值得调权或重写词表。")
		fmt.Println()
		return nil
	}
	var in []string
	if *one != "" {
		in = []string{*one}
	} else {
		p, err := needFile(pos, "钩子文件（每行一个）或 --hook \"一句话\"")
		if err != nil {
			return err
		}
		if in, err = lines(p); err != nil {
			return err
		}
	}
	res := hook.Rank(in, set)
	if *asJSON {
		return emitJSON(res)
	}
	for _, r := range res {
		fmt.Printf("\n  %s\n  %s\n", r.Hook, "────────────────────")
		for _, k := range hook.Order {
			fmt.Printf("    %s  %3d  %s\n", k, r.Properties[k], bar(r.Properties[k]))
		}
		fmt.Printf("    总分  %3d  %s\n", r.Verdict, r.Band)
		if r.Matched > 0 {
			fmt.Printf("    公式  %s（命中 %d 条）\n", r.Formula, r.Matched)
		} else {
			fmt.Printf("    公式  未归类——通常说明这是一句摘要，不是钩子\n")
		}
		for _, rl := range r.RedLines {
			fmt.Printf("    红线  %s（-15）\n", rl)
		}
		fmt.Printf("    最弱  %s —— %s\n", r.Weakest, hook.Fix[r.Weakest])
	}
	if len(res) > 1 {
		fmt.Printf("\n  胜出：%s（%d，%s）\n", res[0].Hook, res[0].Verdict, res[0].Band)
	}
	fmt.Println("\n  启发式打分，未在 B站真实数据上校准。低分是回头再看的理由，高分什么也不保证。")
	return nil
}

func cmdFormulas(args []string) error {
	fs := flag.NewFlagSet("formulas", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "输出 JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	set, err := formula.Builtin()
	if err != nil {
		return err
	}
	if *asJSON {
		return emitJSON(set)
	}
	fmt.Println()
	for i, f := range set.Hooks {
		fmt.Printf("  %2d. %s  [%s]\n      结构：%s\n      示例：%s\n      失效：%s\n\n", i+1, f.Name, f.ID, f.Shape, f.Example, f.FailsWhen)
	}
	fmt.Println("  通用规则")
	for _, r := range set.Rules {
		fmt.Println("    -", r)
	}
	fmt.Println()
	return nil
}

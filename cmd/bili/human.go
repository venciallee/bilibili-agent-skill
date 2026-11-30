package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/venciallee/bilibili-agent-skill/internal/human"
)

func cmdHuman(args []string) error {
	fs := flag.NewFlagSet("human", flag.ContinueOnError)
	textFlag := fs.String("text", "", "直接检查一段口播文案")
	doClean := fs.Bool("clean", false, "清理隐形字符、Markdown 符号与异常破折号并输出纯文本")
	asJSON := fs.Bool("json", false, "输出 JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}

	var src string
	if *textFlag != "" {
		src = *textFlag
	} else {
		p, err := needFile(pos, "口播稿文件或 --text \"文案\"")
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		src = string(b)
	}

	if *doClean {
		res := human.Clean(src)
		if *asJSON {
			return emitJSON(res)
		}
		fmt.Println(res.Text)
		fmt.Fprintf(os.Stderr, "\n  已清理：隐形字符 %d · Markdown 符号 %d · 标点规范 %d\n",
			res.InvisibleRemoved, res.MarkdownStripped, res.PunctNormalized)
		return nil
	}

	lex, err := human.Builtin()
	if err != nil {
		return err
	}
	rep := human.Check(src, lex)
	if *asJSON {
		return emitJSON(rep)
	}

	fmt.Printf("\n  口播去 AI 味体检   %d 字（约 %d 音节，%d 句）\n  ────────────────────\n", rep.Chars, rep.SpokenUnits, rep.Sentences)
	for _, k := range human.Order {
		fmt.Printf("    %s  %3d  %s\n", padCN(k, 5), rep.Properties[k], bar(rep.Properties[k]))
	}
	fmt.Printf("    %s  %3d  %s\n", padCN("总分", 5), rep.Score, rep.Band)
	fmt.Printf("    %s  %s\n", padCN("最弱", 5), rep.Weakest)

	if len(rep.Findings) == 0 {
		fmt.Println("\n  没检出明显的 AI 腔、黑话或过长句子。")
	} else {
		fmt.Printf("\n  检出 %d 处（按原文行号）：\n", len(rep.Findings))
		for _, f := range rep.Findings {
			loc := "全文"
			if f.Line > 0 {
				loc = fmt.Sprintf("L%d", f.Line)
			}
			fmt.Printf("    [%-4s] %s  %s\n           → %s\n", loc, padCN(f.Category, 5), f.Matched, f.Suggest)
		}
	}
	fmt.Println("\n  规则检查帮你找出“念不出口”的地方，但最终以 voice.md 里你真实的说话方式为准。")
	fmt.Println()
	return nil
}

func padCN(s string, runes int) string {
	n := len([]rune(s))
	if n >= runes {
		return s
	}
	return s + string(makeFullSpaces(runes-n))
}

func makeFullSpaces(n int) []rune {
	out := make([]rune, n)
	for i := range out {
		out[i] = '　'
	}
	return out
}

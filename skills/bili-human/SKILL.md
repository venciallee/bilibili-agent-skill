---
name: bili-human
description: >-
  把 AI 写的或带书面腔、翻译腔、黑话的 B站口播稿改成真正能对着镜头念出来的人话：清理隐形字符和 Markdown 残留，找出书面套话、空洞黑话、不换气长句和排比模板，按五项评分并改写。用户说“去 AI 味”、“太书面了”、“念不出口”、“改口语化”、“像公众号”或在录视频前过稿时使用。Use to humanize Chinese Bilibili spoken scripts.
---

# bili-human

口播稿不是拿来读的，是拿来**对着镜头一口气念出来**的。AI 写完的稿子哪怕信息全对，只要带翻译腔、书面连接词、三十五个字不换气的定语长句，观众三秒就会听出“你在念 AI”。

```bash
bili human script.txt                 # 五项“像人话”体检 + 逐行标出 AI 腔与替代词
bili human --text "值得注意的是..."    # 直接检一段文字
bili human script.txt --clean         # 清理隐形字符、Markdown 符号与异常破折号
```

工具是这个仓库的 `bili` 命令（Go 写的，零依赖，只读本地文件，不登录、不调 B站接口）。没装的话，直接下载预编译二进制（无需装 Go）：

```bash
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh
# Windows (PowerShell): irm https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.ps1 | iex
# 或已有 Go 1.22+：go install github.com/venciallee/bilibili-agent-skill/cmd/bili@latest
```

暂时装不了工具时，按下面的规则手工检查，并在输出里写明“这次没有跑工具”。

## 动笔之前

1. 如果 `~/.claude/bilibili/voice.md` 存在，先读它。口语化不是统一改成同一种“网红腔”，而是改成**这位 UP 主自己的说话方式**。如果 `voice.md` 里记着他本来就会用某个词，保留它，不要机械删掉。
2. 保留原稿里的每一个真实数字、专有名词和结论。**去 AI 味只改说法，不删信息，也不编新数字。**

## 五项体检

先跑一遍 `bili human`（对照 [slop.json](slop.json)）：

1. **隐形与格式**：零宽空格、BOM、残留的 `**加粗**` / `###` 标题 / 列表符号、英文破折号堆叠。这些复制粘贴进提词器会打断节奏。
2. **去套话**：书面连接词（“值得注意的是”“不仅如此”“总而言之”“综上所述”“然而”“因此”）和翻译腔（“让我们深入探讨”“扮演着重要角色”“这是一把双刃剑”）。全部拆成短句或直接删掉。
3. **去黑话**：“赋能”“抓手”“底层逻辑”“闭环”“降维打击”“干货满满”。换成具体动作或数字。
4. **可念性**：超过 35 个音节不换气的长句、一句里连用三个以上“的”的定语堆叠——直接一刀切两句，把定语拆成主谓句。
5. **节奏自然**：“首先…其次…最后…”“第一…第二…第三…”这类模板化排比，以及句子长度全都一样长（听起来像播音腔机器人）。打散长短句，短句停顿，长句解释。

## 改完再跑一遍

改写完成后，把新稿子再过一遍 `bili human`，把改前 / 改后两份分数和变动摘要一起交给用户。目标是总分进入「像人话」（≥75），并且大声读一遍不会卡壳。

## 闸门

这里什么都不会发布。skill 只负责写，投稿由你来点。每次输出都以一个可以直接复制的块结尾，最后一句永远是：**就这么发，还是改？**

# B站 Agent Skill

[![CI](https://github.com/venciallee/bilibili-agent-skill/actions/workflows/ci.yml/badge.svg)](https://github.com/venciallee/bilibili-agent-skill/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/venciallee/bilibili-agent-skill?label=bili)](https://github.com/venciallee/bilibili-agent-skill/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[English](README_EN.md) · [浏览器本地试用（零安装 WASM）](https://venciallee.github.io/bilibili-agent-skill/) · [3 分钟实操演示](docs/demo.md) · [数据采集说明](docs/collect.md) · [真实数据校准](docs/calibration.md)

帮你运营 B站账号的 13 个 Claude skill，外加一个零依赖 Go 命令行工具箱 `bili` 和一个纯浏览器本地运行的 WebAssembly 工作台。免费，MIT，不用注册，不用 API key，不用连任何账号。

其中一个按 21 个钩子公式写口播稿，并且在你开机录之前先给开头打分。一个专门把 AI 写的书面腔、翻译腔和黑话挑出来改成能对着镜头念出来的人话（`/bili-human`）。一个把标题和封面大字当成一组来检查，因为分开写，正是一半点击面积在说重复话的原因。一个读你的留存曲线，告诉你观众在哪一秒走的、走的时候你在说什么。一个读弹幕，找出观众在哪里笑了、懵了、叫别人“空降”跳过你的开头——这是 YouTube 没有、只有 B站才有的反馈，还能一键输出离线 HTML 可视化体检图。一个把字幕变成粗剪决策表，并导出 Premiere / DaVinci 可导入的 EDL 和 Markers CSV。一个去找你这个领域真正跑出来的视频，按它超出自己 UP 主中位数多少倍来排，而不是按账号多大来排，并且告诉你它赢在收藏、投币还是讨论。

**什么都不会替你发布。** skill 只负责写，投稿由你来点。

设计参考了 [Jakeschincariol/youtube-agent-skill](https://github.com/Jakeschincariol/youtube-agent-skill)，按 B站的规则、中文口播和弹幕文化重新做了一遍，工具用 Go 重写。区别见[下面](#和-youtube-版有什么不同)。

## 零安装先试用

不想折腾终端？直接打开 **[浏览器本地工作台（WebAssembly）](https://venciallee.github.io/bilibili-agent-skill/)**——点「加载合成样例」即可 3 秒看弹幕空降/疑惑图、钩子打分、口播去 AI 味、手机双列标题封面预览与 EDL 导出；拖入你自己的 `danmaku.xml` / `.srt` / `retention.csv` 也完全在浏览器内存里本地计算，文件绝不上传服务器。

## 安装

### 方式一：直接贴给 Claude（最省事）

把这段贴给 Claude Code：

```
https://github.com/venciallee/bilibili-agent-skill

帮我安装这个仓库里的 skill 和 bili 工具箱（用 scripts/install.sh 或 install.ps1 装预编译版），装完确认 /bili-script 和 bili version 能用。
```

### 方式二：一行命令安装（无需装 Go，支持国内镜像）

从 [GitHub Releases](https://github.com/venciallee/bilibili-agent-skill/releases/latest) 自动下载对应平台的预编译单文件并校验 SHA256（支持 macOS Apple Silicon / Intel、Linux、Windows）：

```bash
# macOS / Linux：同时安装 bili 工具箱 + 13 个 Claude skill
curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh -s -- --skills

# 只装 bili 工具箱（如果 skill 打算用插件装，跑这行即可）
curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh

# 国内访问 GitHub 慢时，可指定下载镜像前缀（示例）：
BILI_MIRROR="https://你的镜像前缀/" curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh -s -- --skills
```

Windows（PowerShell，无需管理员权限）：

```powershell
# 同时安装 bili.exe + 13 个 Claude skill
$env:BILI_INSTALL_SKILLS = "1"; irm https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.ps1 | iex

# 只装 bili.exe（国内网络受限可先设 $env:BILI_MIRROR = "https://你的镜像前缀/"）
irm https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.ps1 | iex
```

不习惯用终端：
- 直接到 [Releases 页面](https://github.com/venciallee/bilibili-agent-skill/releases/latest) 下载压缩包解压；
- 用 Claude 网页版 / Desktop：直接下载 Release 里的 `bilibili-agent-skills.zip` 上传即可。

### 方式三：作为 Claude Code 插件，或源码安装

```
/plugin marketplace add venciallee/bilibili-agent-skill
/plugin install bilibili-agent
```

已有 Go 1.22+ 的开发者也可以直接从源码装：

```bash
git clone https://github.com/venciallee/bilibili-agent-skill.git
cp -r bilibili-agent-skill/skills/bili-* ~/.claude/skills/
go install github.com/venciallee/bilibili-agent-skill/cmd/bili@latest
```

只想装在某个项目里：把 `skills/bili-*` 复制到项目的 `.claude/skills/`。用 Codex：在 `install.sh` 后加 `--codex`，或手动复制到 `~/.codex/skills/`。完全不用 Claude Code：把任意一个 `SKILL.md` 贴在对话开头，它就会作为一个模式运行——只是没有 `bili` 工具，而 `/bili-script`、`/bili-human`、`/bili-danmaku`、`/bili-retention` 的大半价值都在工具里。

然后花十分钟填 [`templates/voice.md`](templates/voice.md)。复制到 `~/.claude/bilibili/voice.md` 填好，或者把三个你自己的视频发给 Claude，说“照这几个帮我写 voice.md”。每个 skill 都会先读它。在这里它比在任何地方都重要，因为你得对着镜头把这些字念出来。

## 十三项 skill

| 命令 | 做什么 |
| --- | --- |
| `/bili-script` | 一个想法变成口播稿。按 [21 个公式](skills/bili-script/hooks.json)写五个开头、打分，再写带画面标注和弹幕位的完整口播。 |
| `/bili-human` | 口播去 AI 味：清理隐形字符与 Markdown 残留，对照 [slop.json](skills/bili-human/slop.json) 抓出书面套话、翻译腔、黑话与超过 35 字不换气长句。 |
| `/bili-package` | 标题和封面大字作为一组：80 字上限、手机双列约 24 字折叠、封面复述标题、空话和绝对化用语、4:3 封面安全区。 |
| `/bili-cut` | 字幕变成粗剪决策表：长停顿、口癖（嗯、啊、那个）、重说，支持导出 PR / 达芬奇 `.edl` 和 `markers.csv`。 |
| `/bili-chapters` | 字幕变成分段章节草稿，按 B站规则校验（过审、超过 5 分钟、2–10 段、每段 ≥5 秒、标题 <16 字）。 |
| `/bili-retention` | 读留存曲线：开头流失、断崖、滑坡，对照字幕和弹幕说清断崖原因，支持 `--html` 离线可视化报告。 |
| `/bili-danmaku` | 读弹幕：空降区间、疑惑点、笑点和高能、纠错、沉默区，按留存归一化，支持 `--html` 离线可视化报告。 |
| `/bili-viral` | 你这个领域里什么在跑，按超出 UP 主自己中位数的倍数排，并判断赢在收藏、投币还是讨论。 |
| `/bili-clip` | 找出长视频里能独立成立的竖屏切片，为每条写新的第一句。 |
| `/bili-seo` | 简介、标签、分区、话题，以及这期应该赢下的三个搜索词。 |
| `/bili-comment` | 评论区分成四堆，用你的口吻回复，并说该置顶哪一条。 |
| `/bili-plan` | 一个塞得进你真实时间的一周：一个主视频、一个便宜的、两三条切片，给审核留时间。 |
| `/bili-audit` | 整个账号体检，最后只给**一个**修改，而不是二十个。 |

## `bili` 工具箱

一个二进制，八个核心分析子命令，只用 Go 标准库。它们是这些 skill 不只是提示词的原因。

```bash
bili hook --hook "一句话"                                          # 钩子五项打分 + B站红线
bili hook --eval samples.jsonl                                     # 用真实样本算 ROC-AUC 与分档校准
bili human script.txt                                              # 口播去 AI 味五项体检（--clean 清理格式）
bili title --title "..." --cover "封面大字"                         # 标题 + 封面联检
bili cut transcript.srt --format edl|markers --fps 30              # 粗剪表 + PR/达芬奇 EDL / Markers CSV
bili chapters transcript.srt                                       # 分段章节草稿 + 规则校验
bili retention retention.csv --transcript t.srt --danmaku dm.xml --html report.html   # 留存诊断 + 离线图表
bili danmaku danmaku.xml --transcript t.srt --retention r.csv --html report.html      # 弹幕五信号 + 离线图表
bili viral collected.json --min 2.0                                # 按自己中位数倍数排的爆款
bili formulas                                                      # 21 个钩子公式
```

字幕支持 SRT、WebVTT、whisper JSON 和 B站 BCC 字幕 JSON。每个子命令都有 `--json`。每样输入怎么拿到手，见 [docs/collect.md](docs/collect.md)。

用仓库自带的合成样例试一下（完整 5 步演示见 [docs/demo.md](docs/demo.md)）：

```bash
cd testdata
bili danmaku danmaku.xml --transcript transcript.srt --retention retention.csv --html report.html
```

```
  反应密度（不含打卡、三连、空降）
    ▁▂▂▁▂▁▂▃▁▂▁▁▂▁▁▁▂▂▁▁▆▇▂▂▂▅▂▁▁▁▂▂▁▁▁▁▂▁▁▂▂█▂▂▁▂▂▂▂
    0:00    1:20    2:40    4:00    5:20    6:40    8:00

  空降（观众在帮别人跳过）
    16 条在 0:19–0:37 之间发出，叫人空降到 2:39
      → 观众认为大约 0:30–2:39 这一段可以跳过。这里在说：“这里有一个空降，观众在帮别人跳过我的开头。…”

  疑惑（？和“没懂”集中的地方）
    4:10–4:30   32 条   “看不懂了”×8 “啥意思”×7 “？？？”×7

  高峰（反应远高于这条视频自己的平均）
    6:50–7:00   51 条   高能 占 86%   “太强了”×11 “好家伙”×8 “前方高能”×7
    3:20–3:40   79 条   笑 占 89%   “哈哈哈”×19 “2333”×15 “笑死”×15
```

## 细则

大多数技能包不写的部分。

**它不发布。** 每个 skill 都以一个可复制的块和一个问题结尾：就这么发，还是改？任何声称能无人值守替你运营账号的东西，都值得带着这个区别去看。

**它不登录，也不碰 B站接口。** 所有工具（含浏览器 WASM 工作台）只读你本地的文件，数据怎么拿由你决定（创作中心、yt-dlp、手抄）。这是有意的：2026 年 1 月，收集 B站接口文档的 bilibili-API-collect 收到 B站委托律所的律师函后关停。这个包不封装任何接口、不做请求签名、不教人绕风控，也从不碰你的 cookie。

**`bili hook` 是启发式，不是预测器，而且尚未用真实数据校准。** YouTube 版的打分对照过 74 个真实开头；这个中文版没有——五项指标和词表是按中文口播手工设计的，再加上 B站特有的红线（开场自我介绍、开头求三连各扣 15 分）。分档线（55 / 35）只对着两组手写参照定过：21 个公式示例，和 12 个故意写坏的开头（`internal/hook/testdata_bad.txt`）。我们内置了 `bili hook --eval samples.jsonl`（说明见 [docs/calibration.md](docs/calibration.md)），欢迎用你自己账号的真实数据跑一次 ROC-AUC 校准并提 PR。

**公式分类说的是字，不是结果。** `/bili-viral` 说某个标题用了“我亲自试了”，那是对你能看到的标题的判断，不是在解释它为什么火。

**弹幕分类按字面判。** “哈哈”算笑、“？”算疑惑。弹幕 XML 只有弹幕池里最新的一批，开头被“来了”“前排”抬高，结尾被“三连”抬高——报告会把这些偏差直接写出来，不替你藏。

**平台规则会变，阈值都能改。** 标题 80 字上限、手机首页约 24 字折叠、封面 4:3、分段章节的 5 分钟 / 2–10 段 / 5 秒 / 16 字，都是 2026 年 11 月核对过的，写在代码注释里，并且都有参数可以覆盖。“手机首页约 24 字折叠”“开头 30 秒流失 25% 以内算健康”是经验值，不是官方数字，输出里也是这么写的。

**标签是归类工具，不是流量开关。** 最多 10 个，用来消歧。这个包会直说，而不是卖给你一个标签生成器。

**什么都不编数字。** skill 想要一个它没有的数字时，会问你要，或者不用数字写。

**样例数据是合成的。** `testdata/` 里的字幕、弹幕、留存和视频数据都是为测试生成的，UP 主名字是“示例UP·甲”这样的占位符，数字不代表任何真实账号。

## 和 YouTube 版有什么不同

| | youtube-agent-skill | bilibili-agent-skill |
| --- | --- | --- |
| 工具与运行方式 | 6 个 Python 脚本 | 1 个 Go 单二进制（8 个分析命令，零依赖带单测）+ **浏览器本地 WASM 工作台** |
| 钩子公式与校准 | 21 个英文公式，对照 74 个真实开头 | 21 个中文公式 + B站红线；内置 `--eval` 真实样本 ROC-AUC 校准工具 |
| 口播去 AI 味 | —（仅 IG / LinkedIn 兄弟仓有） | 新增 `/bili-human` + `bili human`：隐形字符/Markdown 清洗 + 中文 AI 腔词库 + 不换气长句检出 |
| 标题与封面 | 桌面 60 / 手机 40 字符，16:9 最多 3 词 | 80 字上限、双列 24 字折叠、前 12 字、【】前缀、广告法绝对化词、4:3 封面 + 16:9 安全区、中文二元组查重 |
| 粗剪与章节 | 文本 EDL；YouTube 描述时间戳 | 新增 **CMX 3600 `.edl` 与 PR/达芬奇 `markers.csv` 导出**；B站官方分段章节校验（>5 分钟 / 2–10 段 / <16 字） |
| 留存与弹幕 | Studio CSV 导出，无弹幕 | 新增 `/bili-danmaku` 五信号，留存曲线与弹幕交叉印证，支持 `--html` 单文件离线交互图表 |
| 爆款研究 | 按自己频道中位数的倍数 | 同上，再加收藏 / 投币 / 讨论 / 点赞率相对中位数倍数，判断赢在哪 |
| 短视频 | `/yt-shorts` | `/bili-clip` 竖屏切片（结合弹幕高峰），只切自己的或有授权的 |

## 开发与发版

```bash
go vet ./...
go test ./...
go build -o bili ./cmd/bili
GOOS=js GOARCH=wasm go build -o web/bili.wasm ./cmd/bili-wasm   # 本地编译浏览器 WASM 引擎
```

推送 `v*` 标签（例如 `git tag v1.1.0 && git push origin v1.1.0`）会触发 [release workflow](.github/workflows/release.yml)，自动交叉编译 6 平台预编译包、生成给网页版 Claude 用的 `bilibili-agent-skills.zip` 和 `checksums.txt` 并发布 GitHub Release；合并到 `main` 会触发 [pages workflow](.github/workflows/pages.yml) 自动更新浏览器 WASM 工作台。

钩子公式与 AI 腔词表都只维护一份（`skills/bili-script/hooks.json`、`skills/bili-human/slop.json`），通过 `go:embed` 编译进二进制与 WASM，skill 与工具永远一致。

```
cmd/bili/            CLI 入口与各子命令输出
cmd/bili-wasm/       浏览器 WebAssembly 桥接入口
web/                 零安装纯本地浏览器工作台（GitHub Pages）
internal/textx/      中文文本：字宽、音节数、二元组、数字
internal/transcript/ SRT / VTT / whisper / BCC 字幕解析
internal/formula/    21 个公式加载与归类
internal/hook/       钩子打分与 --eval 真实样本 ROC-AUC 校准
internal/human/      中文口播去 AI 味检查与格式清洗
internal/title/      标题 + 封面联检
internal/cut/        粗剪决策表与 EDL / Markers CSV 导出
internal/chapters/   分段章节草稿与规则校验
internal/retention/  留存曲线分析
internal/danmaku/    弹幕解析与五信号
internal/report/     单文件离线 HTML 同步可视化体检报告
internal/viral/      爆款倍数与互动类型
skills/              十三个 skill（含 hooks.json / slop.json）
scripts/             macOS / Linux / Windows 一键安装脚本（支持国内镜像）
docs/                数据采集（collect.md）、3 分钟演示（demo.md）、校准指南（calibration.md）
testdata/            合成样例，expected.json 记录了每个信号埋在哪
```

## 许可

MIT。拿去用、改、发。结构和方法来自 Jake Schincariol 的 youtube-agent-skill（MIT），见 [NOTICE.md](NOTICE.md)。

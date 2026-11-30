# Bilibili Agent Skill

[![CI](https://github.com/venciallee/bilibili-agent-skill/actions/workflows/ci.yml/badge.svg)](https://github.com/venciallee/bilibili-agent-skill/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/venciallee/bilibili-agent-skill?label=bili)](https://github.com/venciallee/bilibili-agent-skill/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[中文文档](README.md) · [Browser Playground (WebAssembly, Zero Install)](https://venciallee.github.io/bilibili-agent-skill/) · [3-Min Demo](docs/demo.md)

**13 Claude skills for Bilibili creators**, backed by a zero-dependency Go CLI (`bili`) and a 100% local browser WebAssembly workbench. Free, MIT, no signup, no API key, no cookies, nothing to connect.

**Nothing ever publishes automatically.** The skills write and analyze local files; you stay in full control of uploading.

Inspired by [Jakeschincariol/youtube-agent-skill](https://github.com/Jakeschincariol/youtube-agent-skill), rebuilt from the ground up in Go for Bilibili's rules, Chinese spoken voiceovers, and bullet-comment (`danmaku`) culture.

## Try in Your Browser (Zero Install)

Open the **[WebAssembly Workbench](https://venciallee.github.io/bilibili-agent-skill/)** — drag and drop a Bilibili `danmaku.xml`, `.srt` / BCC transcript, or `retention.csv` (or click "加载合成样例" to test immediately). All Go code runs locally inside your browser; no file leaves your device.

## Install

### Option 1: One-Line Prebuilt Binary (No Go Required)

```bash
# macOS / Linux: install bili CLI + all 13 Claude skills
curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh -s -- --skills

# CLI only
curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh
```

Windows (PowerShell):

```powershell
$env:BILI_INSTALL_SKILLS = "1"; irm https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.ps1 | iex
```

### Option 2: Claude Code Plugin Marketplace

```text
/plugin marketplace add venciallee/bilibili-agent-skill
/plugin install bilibili-agent
```

### Option 3: Claude Web / Desktop ZIP or Go Source

- Download `bilibili-agent-skills.zip` from [GitHub Releases](https://github.com/venciallee/bilibili-agent-skill/releases/latest) to upload into Claude Desktop / Web.
- Developers with Go 1.22+: `go install github.com/venciallee/bilibili-agent-skill/cmd/bili@latest`

## The 13 Skills

| Command | What it does |
| --- | --- |
| `/bili-script` | Idea → 5 scored Chinese hooks off 21 formulas + full spoken script with `[画面：…]` visual cues and danmaku beats. |
| `/bili-human` | Strips invisible Unicode/Markdown, catches Chinese AI-slop transitions, corporate buzzwords, and unbreathable sentences. |
| `/bili-package` | Title + cover text linted as one pairing: 80-char hard limit, ~24-char mobile dual-column fold, bigram dedup, 4:3 + 16:9 safe zone. |
| `/bili-cut` | Transcript (SRT / VTT / Whisper / Bilibili BCC JSON) → EDL cut list + Premiere/DaVinci `.edl` & `markers.csv` export. |
| `/bili-chapters` | Validated Bilibili official chapters (>5 min, 2–10 segments, ≥5s, <16 Han chars) + clickable comment timestamps fallback. |
| `/bili-retention` | Retention curve diagnosis (30s/5s hook leak, merged cliffs, slide) cross-referenced with transcript & danmaku + `--html` visual report. |
| `/bili-danmaku` | **Bilibili-only**: detects `空降` skip ranges, confusion clusters (`？`/`没懂`), laugh/hype peaks, corrections, and silences, normalized by retention + `--html` visual report. |
| `/bili-viral` | Ranks niche videos by multiple over each creator's own median, then classifies win type (favorites / coins / discussion / likes). |
| `/bili-clip` | Finds self-contained vertical clips inside long videos (using danmaku peaks) and writes fresh opening lines. |
| `/bili-seo` | Above-the-fold description, ≤10 disambiguation tags, category selection, and 3 target Bilibili search queries. |
| `/bili-comment` | Triages comments into 4 buckets (questions, corrections, praise, bait/trolls) and drafts replies in your `voice.md` tone. |
| `/bili-plan` | Realistic weekly upload calendar factoring in review time and fallback cuts. |
| `/bili-audit` | Full channel audit ending in **one** highest-leverage fix instead of twenty. |

## Why Rewrite Instead of Translating `youtube-agent-skill`?

- **Native CJK text engine (`internal/textx`)**: English regexes score Chinese text as empty. `bili` implements visual display width, spoken syllable count, function-character-aware Chinese bigrams, and Chinese numeral extraction with zero third-party dependencies.
- **Danmaku intelligence (`/bili-danmaku`)**: Retention tells you *when* viewers left; danmaku tells you *why* (`空降` skips, `？？？` confusion, `口误` corrections, laugh/hype spikes).
- **Offline visual reports & NLE export**: `--html` renders a single-file synced SVG report; `bili cut --format edl|markers` exports directly for Premiere Pro and DaVinci Resolve; `bili hook --eval` lets creators compute ROC-AUC on real datasets.
- **Strict local-only privacy**: Never logs in, never touches cookies, never wraps private Bilibili APIs.

## License

MIT. Structure and analytical methods adapted from Jake Schincariol's `youtube-agent-skill` (MIT); see [NOTICE.md](NOTICE.md).

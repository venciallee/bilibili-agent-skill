package cut

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"sort"
	"strings"
)

type span struct{ start, end float64 }

// mergeCuts collapses overlapping or touching cuts into sorted disjoint spans.
func mergeCuts(cuts []Cut) []span {
	if len(cuts) == 0 {
		return nil
	}
	s := append([]Cut(nil), cuts...)
	sort.Slice(s, func(i, j int) bool { return s[i].Start < s[j].Start })
	out := []span{{s[0].Start, s[0].End}}
	for _, c := range s[1:] {
		last := &out[len(out)-1]
		if c.Start <= last.end {
			if c.End > last.end {
				last.end = c.End
			}
			continue
		}
		out = append(out, span{c.Start, c.End})
	}
	return out
}

// KeepSegments returns the timeline intervals remaining after all cuts are
// removed. Tiny slivers under 0.05s are dropped.
func KeepSegments(rep Report) []span {
	if rep.Duration <= 0 {
		return nil
	}
	merged := mergeCuts(rep.Cuts)
	var keep []span
	cur := 0.0
	for _, c := range merged {
		if c.start > cur+0.05 {
			keep = append(keep, span{cur, c.start})
		}
		if c.end > cur {
			cur = c.end
		}
	}
	if rep.Duration > cur+0.05 {
		keep = append(keep, span{cur, rep.Duration})
	}
	return keep
}

// SMPTE formats seconds as HH:MM:SS:FF (non-drop-frame) at fps.
func SMPTE(sec, fps float64) string {
	if fps <= 0 {
		fps = 30
	}
	if sec < 0 {
		sec = 0
	}
	fInt := int(math.Round(fps))
	if fInt < 1 {
		fInt = 30
	}
	totalFrames := int(math.Round(sec * float64(fInt)))
	ff := totalFrames % fInt
	totalSec := totalFrames / fInt
	ss := totalSec % 60
	mm := (totalSec / 60) % 60
	hh := totalSec / 3600
	return fmt.Sprintf("%02d:%02d:%02d:%02d", hh, mm, ss, ff)
}

// FormatEDL renders a standard CMX 3600 Edit Decision List containing the kept
// segments, ready to import into DaVinci Resolve or Premiere Pro.
func FormatEDL(rep Report, title string, fps float64) string {
	if strings.TrimSpace(title) == "" {
		title = "BILI_ROUGH_CUT"
	}
	if fps <= 0 {
		fps = 30
	}
	var b strings.Builder
	fmt.Fprintf(&b, "TITLE: %s\n", title)
	fmt.Fprintf(&b, "FCM: NON-DROP FRAME\n\n")
	recCur := 0.0
	for i, seg := range KeepSegments(rep) {
		dur := seg.end - seg.start
		fmt.Fprintf(&b, "%03d  AX       AA/V  C        %s %s %s %s\n",
			i+1,
			SMPTE(seg.start, fps), SMPTE(seg.end, fps),
			SMPTE(recCur, fps), SMPTE(recCur+dur, fps),
		)
		recCur += dur
	}
	return b.String()
}

var markerColor = map[string]string{
	"REPEAT": "Red",
	"FILLER": "Yellow",
	"DEAD":   "Blue",
}

var markerLabel = map[string]string{
	"REPEAT": "重说（剪前一遍）",
	"FILLER": "口癖",
	"DEAD":   "长停顿",
}

// FormatMarkersCSV renders a Premiere Pro / DaVinci Resolve compatible markers
// CSV so editors can review every proposed cut on the timeline before deleting.
func FormatMarkersCSV(rep Report, fps float64) string {
	if fps <= 0 {
		fps = 30
	}
	var buf bytes.Buffer
	// Write UTF-8 BOM so Excel / Chinese Premiere / Resolve read Chinese notes cleanly.
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Marker Name", "Description", "In", "Out", "Duration", "Marker Color", "Type"})
	for _, c := range rep.Cuts {
		name := markerLabel[c.Kind]
		if name == "" {
			name = c.Kind
		}
		color := markerColor[c.Kind]
		if color == "" {
			color = "Cyan"
		}
		_ = w.Write([]string{
			name,
			c.Why,
			SMPTE(c.Start, fps),
			SMPTE(c.End, fps),
			SMPTE(c.End-c.Start, fps),
			color,
			"Comment",
		})
	}
	w.Flush()
	return buf.String()
}

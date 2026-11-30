package cut

import (
	"strings"
	"testing"
)

func TestFormatEDLAndMarkers(t *testing.T) {
	rep := Report{
		Duration: 12.0,
		Cuts: []Cut{
			{Kind: "FILLER", Start: 2.0, End: 3.0, Why: "嗯"},
			{Kind: "DEAD", Start: 6.0, End: 8.5, Why: "停顿 3.00 秒"},
			{Kind: "REPEAT", Start: 9.0, End: 10.0, Why: "重说了“今天我们”"},
		},
	}

	edl := FormatEDL(rep, "DEMO", 30)
	if !strings.Contains(edl, "TITLE: DEMO") || !strings.Contains(edl, "FCM: NON-DROP FRAME") {
		t.Fatalf("missing EDL header:\n%s", edl)
	}
	if !strings.Contains(edl, "001  AX       AA/V  C        00:00:00:00 00:00:02:00 00:00:00:00 00:00:02:00") {
		t.Errorf("unexpected first kept event:\n%s", edl)
	}
	if !strings.Contains(edl, "004  AX       AA/V  C        00:00:10:00 00:00:12:00 00:00:05:15 00:00:07:15") {
		t.Errorf("unexpected final kept event:\n%s", edl)
	}

	csvOut := FormatMarkersCSV(rep, 30)
	if !strings.HasPrefix(csvOut, "\xef\xbb\xbfMarker Name,Description,In,Out,Duration,Marker Color,Type") {
		t.Errorf("unexpected markers CSV header: %q", csvOut[:60])
	}
	if !strings.Contains(csvOut, "Red") || !strings.Contains(csvOut, "Yellow") || !strings.Contains(csvOut, "Blue") {
		t.Errorf("missing expected marker colors:\n%s", csvOut)
	}
}

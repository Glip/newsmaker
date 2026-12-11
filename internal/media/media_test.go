package media

import "testing"

func TestParseFFMPEGProbe(t *testing.T) {
	sample := `Input #0, mov,mp4,m4a,3gp,3g2,mj2, from 'clip.mp4':
  Duration: 00:01:30.50, start: 0.000000, bitrate: 1600 kb/s
  Stream #0:0: Video: h264
  Stream #0:1(und): Audio: aac (LC)`
	got, err := parseFFMPEGProbe(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got.Duration < 90.49 || got.Duration > 90.51 {
		t.Fatalf("duration = %v", got.Duration)
	}
	if !got.HasAudio {
		t.Fatal("expected audio")
	}
}

func TestVideoLimitReport(t *testing.T) {
	const size = 36_049_836
	for _, platform := range []string{"discord", "telegram"} {
		lim := DefaultLimits(platform)
		bps, ok := fitVideoBitrate(lim.VideoMaxBytes, 60, videoAudioBitrate)
		if !ok {
			t.Fatalf("%s: expected a minute-long video to fit, bps=%d", platform, bps)
		}
		bits := float64(bps+videoAudioBitrate) * 60
		if bits/8 > float64(lim.VideoMaxBytes) {
			t.Fatalf("%s: bitrate budget exceeds cap", platform)
		}
	}
	report := VideoLimitReport(size, 60, true)
	if len(report) != 2 || report[0].Platform != "discord" || report[1].Platform != "lolka" {
		t.Fatalf("report = %+v", report)
	}
	for _, row := range report {
		if !row.Over || !row.CanFit {
			t.Fatalf("expected compression to fit: %+v", row)
		}
	}
	if VideoLimitReport(size, 900, true)[0].CanFit || !VideoLimitReport(size, 900, false)[0].CanFit {
		t.Fatal("expected the Discord bitrate budget for 15 minutes to fit only without audio")
	}
}

func TestVideoWidthStepsDown(t *testing.T) {
	if w := videoWidth(1280, 2_000_000); w != 1280 {
		t.Fatalf("high bitrate width = %d", w)
	}
	if w := videoWidth(1280, 200_000); w != 480 {
		t.Fatalf("low bitrate width = %d", w)
	}
}

func TestVideoLimitError(t *testing.T) {
	err := videoLimitError("discord", 8<<20)
	if err == nil || err.Error() != "Discord: видео больше лимита 8 МиБ даже после сжатия. Укоротите ролик" {
		t.Fatal(err)
	}
}

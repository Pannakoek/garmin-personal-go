package garmin

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
)

// fakeActivityZIP builds a FIT activity file with the given heart rates, one
// per second (0 = no reading), and wraps it in a ZIP like Garmin's download.
func fakeActivityZIP(t *testing.T, start time.Time, heartRates []uint8) []byte {
	t.Helper()
	activity := filedef.NewActivity()
	activity.FileId.
		SetType(typedef.FileActivity).
		SetManufacturer(typedef.ManufacturerGarmin).
		SetTimeCreated(start)
	for i, hr := range heartRates {
		record := mesgdef.NewRecord(nil).SetTimestamp(start.Add(time.Duration(i) * time.Second))
		if hr != 0 {
			record.SetHeartRate(hr)
		}
		activity.Records = append(activity.Records, record)
	}

	var fitFile bytes.Buffer
	fit := activity.ToFIT(nil)
	if err := encoder.New(&fitFile).Encode(&fit); err != nil {
		t.Fatal(err)
	}

	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	w, err := zw.Create("25248983640_ACTIVITY.fit")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(fitFile.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestHeartRateSamples(t *testing.T) {
	start := time.Date(2026, 12, 5, 7, 12, 3, 0, time.UTC)
	archive := fakeActivityZIP(t, start, []uint8{98, 104, 0, 121})
	server := fakeAPI(t, map[string]route{
		"/download-service/files/activity/42": {contentType: "application/x-zip-compressed", body: string(archive)},
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	samples, err := client.HeartRateSamples(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	want := []HeartRateSample{
		{Time: start, BPM: 98},
		{Time: start.Add(1 * time.Second), BPM: 104},
		// second 2 had no reading and is left out
		{Time: start.Add(3 * time.Second), BPM: 121},
	}
	if len(samples) != len(want) {
		t.Fatalf("got %d samples, want %d: %+v", len(samples), len(want), samples)
	}
	for i := range want {
		if !samples[i].Time.Equal(want[i].Time) || samples[i].BPM != want[i].BPM {
			t.Errorf("sample %d = %+v, want %+v", i, samples[i], want[i])
		}
	}
}

func TestHeartRateSamplesWithoutFITFile(t *testing.T) {
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	w, _ := zw.Create("activity.gpx")
	w.Write([]byte("<gpx/>"))
	zw.Close()

	server := fakeAPI(t, map[string]route{
		"/download-service/files/activity/42": {contentType: "application/x-zip-compressed", body: archive.String()},
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	if _, err := client.HeartRateSamples(context.Background(), 42); err == nil {
		t.Error("expected an error for a download without a .fit file")
	}
}

func TestActivitySummary(t *testing.T) {
	server := fakeAPI(t, map[string]route{
		"/activity-service/activity/42": jsonRoute(`{"activityId": 42, "summaryDTO": {"averageHR": 142.0, "maxHR": 171.0}}`),
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	summary, err := client.Activity(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if summary.SummaryDTO == nil || *summary.SummaryDTO.AverageHR != 142 || *summary.SummaryDTO.MaxHR != 171 {
		t.Errorf("got %+v", summary.SummaryDTO)
	}
}

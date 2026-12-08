package garmin

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/filedef"
)

// HeartRateSample is one heart rate reading during an activity.
type HeartRateSample struct {
	Time time.Time // when the watch recorded it
	BPM  int       // beats per minute
}

// HeartRateSamples returns every heart rate reading of an activity, taken from
// the activity's original FIT file. Watches record about once per second, or
// less often when Smart Recording is on.
//
// Garmin's JSON endpoints only give summaries such as the average heart rate;
// the second-by-second data exists only in the FIT file.
func (c *Client) HeartRateSamples(ctx context.Context, activityID int64) ([]HeartRateSample, error) {
	archive, err := c.DownloadActivity(ctx, activityID)
	if err != nil {
		return nil, err
	}
	fitFile, err := firstFITFile(archive)
	if err != nil {
		return nil, err
	}

	fit, err := decoder.New(bytes.NewReader(fitFile)).Decode()
	if err != nil {
		return nil, fmt.Errorf("garmin: reading the FIT file: %w", err)
	}
	activity := filedef.NewActivity(fit.Messages...)

	samples := make([]HeartRateSample, 0, len(activity.Records))
	for _, record := range activity.Records {
		// A record without a heart rate holds the "invalid" value 255:
		// the sensor had no reading at that moment.
		if record.HeartRate == basetype.Uint8Invalid {
			continue
		}
		samples = append(samples, HeartRateSample{Time: record.Timestamp, BPM: int(record.HeartRate)})
	}
	return samples, nil
}

// firstFITFile returns the contents of the first .fit file in a ZIP archive.
func firstFITFile(archive []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("garmin: the activity download is not a ZIP file: %w", err)
	}
	for _, f := range zr.File {
		if !strings.EqualFold(path.Ext(f.Name), ".fit") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}
	return nil, errors.New("garmin: no .fit file in the activity download; it may have been uploaded as GPX or TCX")
}

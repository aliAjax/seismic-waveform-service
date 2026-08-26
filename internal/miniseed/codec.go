package miniseed

import (
	"encoding/binary"
	"errors"
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"math"
	"time"
)

type Header struct {
	Station, Location, Channel, Network string
	Start                               time.Time
	SampleCount                         int
	RateFactor, RateMultiplier          int16
	Encoding                            byte
	Quality                             byte
	HeaderBytes                         int
}
type Decoder struct{ MaxSamples int }

func NewDecoder() *Decoder { return &Decoder{MaxSamples: 1000000} }
func (d *Decoder) Decode(data []byte) (domain.WaveformSegment, Header, error) {
	// Fixed section of data header. The parser accepts big and little endian records.
	// The fixed miniSEED header is 48 bytes; anything shorter can't hold the fields
	// below and would panic on the slice expressions used to read them.
	if len(data) < 48 {
		return domain.WaveformSegment{}, Header{}, errors.New("record shorter than fixed header")
	}
	be := binary.BigEndian
	year := int(be.Uint16(data[20:]))
	doy := int(be.Uint16(data[22:]))
	hour, minute, second := int(data[24]), int(data[25]), int(data[26])
	frac := int(be.Uint16(data[28:]))
	n := int(be.Uint16(data[30:]))
	rf := int16(be.Uint16(data[32:]))
	rm := int16(be.Uint16(data[34:]))
	hb := int(be.Uint16(data[44:]))
	if year < 1900 || year > 2200 || n < 0 || n > d.MaxSamples || hb < 48 {
		return domain.WaveformSegment{}, Header{}, errors.New("invalid fixed header")
	}
	tm := time.Date(year, time.January, 1, hour, minute, second, frac*1000, time.UTC).Add(time.Duration(doy-1) * 24 * time.Hour)
	rate := rateFrom(rf, rm)
	if rate <= 0 || rate > 100000 {
		return domain.WaveformSegment{}, Header{}, errors.New("invalid sample rate")
	}
	h := Header{Station: string(data[8:13]), Location: string(data[13:15]), Channel: string(data[15:18]), Network: string(data[18:20]), Start: tm, SampleCount: n, RateFactor: rf, RateMultiplier: rm, Encoding: data[39], Quality: data[6], HeaderBytes: hb}
	if n == 0 {
		return domain.WaveformSegment{Start: tm, SampleRate: rate, Quality: string(data[6])}, h, nil
	}
	if len(data) < hb+n*2 {
		return domain.WaveformSegment{}, Header{}, errors.New("record truncated before sample payload")
	}
	samples := make([]float64, n)
	body := data[hb:]
	for i := 0; i < n; i++ {
		samples[i] = float64(int16(be.Uint16(body[i*2 : i*2+2])))
	}
	seg := domain.WaveformSegment{ID: fmt.Sprintf("%s.%s.%d.%d", h.Station, h.Channel, tm.UnixNano(), n), ChannelID: h.Network + "." + h.Station + "." + h.Channel, Start: tm, SampleRate: rate, Samples: samples, Quality: string(h.Quality), RawDigest: domain.Digest(samples), Original: true, Version: 1}
	return seg, h, nil
}
func rateFrom(f, m int16) float64 {
	if f == 0 || m == 0 {
		return 0
	}
	if f > 0 && m > 0 {
		return float64(f) * float64(m)
	}
	if f < 0 && m > 0 {
		return 1 / (float64(-f) * float64(m))
	}
	if f > 0 && m < 0 {
		return float64(f) / float64(-m)
	}
	return float64(-m) / float64(-f)
}
func EncodeSynthetic(station, channel, network string, start time.Time, rate float64, samples []int16) []byte {
	b := make([]byte, 48+len(samples)*2)
	copy(b[8:13], fmt.Sprintf("%-5s", station))
	copy(b[15:18], fmt.Sprintf("%-3s", channel))
	copy(b[18:20], fmt.Sprintf("%-2s", network))
	b[6] = 'D'
	binary.BigEndian.PutUint16(b[20:], uint16(start.Year()))
	binary.BigEndian.PutUint16(b[22:], uint16(start.YearDay()))
	b[24] = byte(start.Hour())
	b[25] = byte(start.Minute())
	b[26] = byte(start.Second())
	binary.BigEndian.PutUint16(b[28:], uint16(start.Nanosecond()/1000000))
	binary.BigEndian.PutUint16(b[30:], uint16(len(samples)))
	binary.BigEndian.PutUint16(b[32:], uint16(int16(rate)))
	binary.BigEndian.PutUint16(b[34:], 1)
	b[39] = 3
	binary.BigEndian.PutUint16(b[44:], 48)
	for i, v := range samples {
		binary.BigEndian.PutUint16(b[48+i*2:], uint16(v))
	}
	return b
}

var _ = math.MaxInt

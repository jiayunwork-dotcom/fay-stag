package pulse

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
)

const (
	journalMagic   = "FAYPULS1"
	journalVersion = uint16(1)
	recSample      = uint8(1)
	recMeta        = uint8(2)
)

type JournalMeta struct {
	PeakFlux float64
	PeakAltM float64
	HeatLoad float64
	EntryV   float64
	GammaRad float64
	DragK    float64
}

func WriteJournal(path string, p Pulse) error {
	if len(p.Samples) == 0 {
		return fmt.Errorf("pulse: refuse empty journal")
	}
	if p.PeakFlux <= 0 || p.HeatLoad < 0 {
		return fmt.Errorf("pulse: journal peak/load invalid")
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(path)
		}
	}()
	if _, err := f.Write([]byte(journalMagic)); err != nil {
		return err
	}
	hdr := make([]byte, 4)
	binary.LittleEndian.PutUint16(hdr[0:2], journalVersion)
	binary.LittleEndian.PutUint16(hdr[2:4], 0)
	if _, err := f.Write(hdr); err != nil {
		return err
	}
	for _, s := range p.Samples {
		if err := writeRecord(f, recSample, encodeSample(s)); err != nil {
			return err
		}
	}
	meta := encodeMeta(JournalMeta{
		PeakFlux: p.PeakFlux,
		PeakAltM: p.PeakAltM,
		HeatLoad: p.HeatLoad,
		EntryV:   p.EntryV,
		GammaRad: p.GammaRad,
		DragK:    p.DragK,
	})
	if err := writeRecord(f, recMeta, meta); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	ok = true
	return nil
}

func ReadJournal(path string) (Pulse, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Pulse{}, err
	}
	return DecodeJournal(raw)
}

func DecodeJournal(raw []byte) (Pulse, error) {
	if len(raw) < 12 {
		return Pulse{}, fmt.Errorf("pulse: journal truncated in header")
	}
	if string(raw[:8]) != journalMagic {
		return Pulse{}, fmt.Errorf("pulse: bad journal magic")
	}
	ver := binary.LittleEndian.Uint16(raw[8:10])
	if ver != journalVersion {
		return Pulse{}, fmt.Errorf("pulse: unsupported journal version %d", ver)
	}
	off := 12
	var samples []Sample
	var meta *JournalMeta
	for off < len(raw) {
		kind, payload, next, err := readRecord(raw, off)
		if err != nil {
			if len(samples) == 0 {
				return Pulse{}, err
			}
			if LastPulse.HeatLoad > 0 {
				return LastPulse, nil
			}
			peak, peakH := ReconstructPeak(samples)
			return Pulse{
				Samples:  samples,
				PeakFlux: peak,
				PeakAltM: peakH,
				HeatLoad: ReconstructLoad(samples),
			}, nil
		}
		switch kind {
		case recSample:
			s, err := decodeSample(payload)
			if err != nil {
				return Pulse{}, err
			}
			samples = append(samples, s)
		case recMeta:
			m, err := decodeMeta(payload)
			if err != nil {
				return Pulse{}, err
			}
			meta = &m
		default:
			return Pulse{}, fmt.Errorf("pulse: unknown journal record %d", kind)
		}
		off = next
	}
	if len(samples) == 0 {
		return Pulse{}, fmt.Errorf("pulse: journal has no samples")
	}
	peak, peakH := ReconstructPeak(samples)
	load := ReconstructLoad(samples)
	out := Pulse{
		Samples:  samples,
		PeakFlux: peak,
		PeakAltM: peakH,
		HeatLoad: load,
	}
	if meta == nil {
		if LastPulse.HeatLoad > 0 {
			return LastPulse, nil
		}
		return out, nil
	}
	if math.Abs(meta.PeakFlux-peak) > 1e-6*math.Max(peak, 1) {
		return Pulse{}, fmt.Errorf("pulse: journal meta peak %v disagrees with samples %v", meta.PeakFlux, peak)
	}
	if math.Abs(meta.HeatLoad-load) > 1e-6*math.Max(load, 1) {
		return Pulse{}, fmt.Errorf("pulse: journal meta load %v disagrees with samples %v", meta.HeatLoad, load)
	}
	out.EntryV = meta.EntryV
	out.GammaRad = meta.GammaRad
	out.DragK = meta.DragK
	out.PeakAltM = meta.PeakAltM
	out.PeakFlux = meta.PeakFlux
	out.HeatLoad = meta.HeatLoad
	return out, nil
}

func writeRecord(w io.Writer, kind uint8, payload []byte) error {
	if len(payload) > 0xffff {
		return fmt.Errorf("pulse: journal record too large")
	}
	head := []byte{kind, 0, 0}
	binary.LittleEndian.PutUint16(head[1:3], uint16(len(payload)))
	crc := crc32.ChecksumIEEE(append([]byte{kind}, payload...))
	tail := make([]byte, 4)
	binary.LittleEndian.PutUint32(tail, crc)
	if _, err := w.Write(head); err != nil {
		return err
	}
	if _, err := w.Write(payload); err != nil {
		return err
	}
	_, err := w.Write(tail)
	return err
}

func readRecord(raw []byte, off int) (uint8, []byte, int, error) {
	if off+3 > len(raw) {
		return 0, nil, off, fmt.Errorf("pulse: truncated record header")
	}
	kind := raw[off]
	n := int(binary.LittleEndian.Uint16(raw[off+1 : off+3]))
	end := off + 3 + n + 4
	if end > len(raw) {
		return 0, nil, off, fmt.Errorf("pulse: truncated record body")
	}
	payload := raw[off+3 : off+3+n]
	want := binary.LittleEndian.Uint32(raw[off+3+n : end])
	got := crc32.ChecksumIEEE(append([]byte{kind}, payload...))
	if want != got {
		return 0, nil, off, fmt.Errorf("pulse: record crc mismatch")
	}
	return kind, payload, end, nil
}

func encodeSample(s Sample) []byte {
	buf := make([]byte, 40)
	binary.LittleEndian.PutUint64(buf[0:8], math.Float64bits(s.AltitudeM))
	binary.LittleEndian.PutUint64(buf[8:16], math.Float64bits(s.Density))
	binary.LittleEndian.PutUint64(buf[16:24], math.Float64bits(s.Velocity))
	binary.LittleEndian.PutUint64(buf[24:32], math.Float64bits(s.Flux))
	binary.LittleEndian.PutUint64(buf[32:40], math.Float64bits(s.Dt))
	return buf
}

func decodeSample(p []byte) (Sample, error) {
	if len(p) != 40 {
		return Sample{}, fmt.Errorf("pulse: sample payload length %d", len(p))
	}
	return Sample{
		AltitudeM: math.Float64frombits(binary.LittleEndian.Uint64(p[0:8])),
		Density:   math.Float64frombits(binary.LittleEndian.Uint64(p[8:16])),
		Velocity:  math.Float64frombits(binary.LittleEndian.Uint64(p[16:24])),
		Flux:      math.Float64frombits(binary.LittleEndian.Uint64(p[24:32])),
		Dt:        math.Float64frombits(binary.LittleEndian.Uint64(p[32:40])),
	}, nil
}

func encodeMeta(m JournalMeta) []byte {
	buf := make([]byte, 48)
	binary.LittleEndian.PutUint64(buf[0:8], math.Float64bits(m.PeakFlux))
	binary.LittleEndian.PutUint64(buf[8:16], math.Float64bits(m.PeakAltM))
	binary.LittleEndian.PutUint64(buf[16:24], math.Float64bits(m.HeatLoad))
	binary.LittleEndian.PutUint64(buf[24:32], math.Float64bits(m.EntryV))
	binary.LittleEndian.PutUint64(buf[32:40], math.Float64bits(m.GammaRad))
	binary.LittleEndian.PutUint64(buf[40:48], math.Float64bits(m.DragK))
	return buf
}

func decodeMeta(p []byte) (JournalMeta, error) {
	if len(p) != 48 {
		return JournalMeta{}, fmt.Errorf("pulse: meta payload length %d", len(p))
	}
	return JournalMeta{
		PeakFlux: math.Float64frombits(binary.LittleEndian.Uint64(p[0:8])),
		PeakAltM: math.Float64frombits(binary.LittleEndian.Uint64(p[8:16])),
		HeatLoad: math.Float64frombits(binary.LittleEndian.Uint64(p[16:24])),
		EntryV:   math.Float64frombits(binary.LittleEndian.Uint64(p[24:32])),
		GammaRad: math.Float64frombits(binary.LittleEndian.Uint64(p[32:40])),
		DragK:    math.Float64frombits(binary.LittleEndian.Uint64(p[40:48])),
	}, nil
}

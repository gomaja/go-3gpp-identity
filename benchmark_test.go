package identity_test

import (
	"runtime"
	"testing"

	identity "github.com/gomaja/go-3gpp-identity"
)

func TestHotPathAllocations(t *testing.T) {
	raw := [3]byte{0x00, 0x51, 0x20}
	short := [3]byte{0x00, 0xf1, 0x52}
	bad := [3]byte{0x00, 0xe1, 0x20}
	badMCC := [3]byte{0x0a, 0x51, 0x20}
	var p identity.PLMN
	var err error
	var encoded [3]byte
	for _, tc := range []struct {
		name string
		run  func()
	}{
		{"ValidateIMSI", func() { err = identity.ValidateIMSI("001025123456789") }},
		{"SplitIMSI", func() { _, _, _, err = identity.SplitIMSI("001025123456789", 3) }},
		{"ValidateIMEI", func() { err = identity.ValidateIMEI("260531793113837") }},
		{"IMEICheckDigit", func() { _, err = identity.IMEICheckDigit("26053179311383") }},
		{"VerifyIMEICheckDigit", func() { err = identity.VerifyIMEICheckDigit("260531793113837") }},
		{"ValidateIMEISpareDigit", func() { err = identity.ValidateIMEISpareDigit("260531793113830") }},
		{"ValidateIMEISV", func() { err = identity.ValidateIMEISV("2605317931138398") }},
		{"ValidateSentIMEISV", func() { err = identity.ValidateSentIMEISV("2605317931138398") }},
		{"NewPLMN", func() { p, err = identity.NewPLMN("001", "025") }},
		{"ValidatePLMNIdentity", func() { err = identity.ValidatePLMNIdentity(raw[:]) }},
		{"DecodePLMN/025", func() { p, err = identity.DecodePLMN(raw[:]) }},
		{"DecodePLMN/25", func() { p, err = identity.DecodePLMN(short[:]) }},
		{"DecodeInvalidBCD", func() { p, err = identity.DecodePLMN(bad[:]) }},
		{"DecodeInvalidMCC", func() { p, err = identity.DecodePLMN(badMCC[:]) }},
		{"Bytes", func() { encoded = (identity.PLMN{MCC: "001", MNC: "025"}).Bytes() }},
		{"InvalidBytes", func() { encoded = (identity.PLMN{MCC: "001", MNC: "02x"}).Bytes() }},
	} {
		if got := testing.AllocsPerRun(1000, tc.run); got != 0 {
			t.Errorf("%s allocated %v times per call", tc.name, got)
		}
	}
	runtime.KeepAlive(p)
	runtime.KeepAlive(err)
	runtime.KeepAlive(encoded)
}

func BenchmarkSplitIMSI(b *testing.B) {
	for b.Loop() {
		_, _, _, _ = identity.SplitIMSI("001025123456789", 3)
	}
}

func BenchmarkIMEICheckDigit(b *testing.B) {
	for b.Loop() {
		_, _ = identity.IMEICheckDigit("26053179311383")
	}
}

func BenchmarkVerifyIMEICheckDigit(b *testing.B) {
	for b.Loop() {
		_ = identity.VerifyIMEICheckDigit("260531793113837")
	}
}

func BenchmarkPLMN(b *testing.B) {
	for _, tc := range []struct {
		name string
		p    identity.PLMN
		raw  [3]byte
	}{
		{"25", identity.PLMN{MCC: "001", MNC: "25"}, [3]byte{0x00, 0xf1, 0x52}},
		{"025", identity.PLMN{MCC: "001", MNC: "025"}, [3]byte{0x00, 0x51, 0x20}},
		{"Invalid", identity.PLMN{MCC: "001", MNC: "02x"}, [3]byte{0x00, 0xe1, 0x20}},
	} {
		b.Run("Validate/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				_ = identity.ValidatePLMNIdentity(tc.raw[:])
			}
		})
		b.Run("Decode/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				_, _ = identity.DecodePLMN(tc.raw[:])
			}
		})
		b.Run("Bytes/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				tc.p.Bytes()
			}
		})
	}
}

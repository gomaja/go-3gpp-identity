package identity

import "fmt"

// There are only 35 invalid combinations of digit position and nibble.
// Build their wrapped errors once, in MCC1..3, MNC1..3 order.
var plmnDigitErrors = func() [6][6]error {
	var errs [6][6]error
	for i, octet := range [...]int{1, 1, 2, 3, 3, 2} {
		field := "MCC"
		if i >= 3 {
			field = "MNC"
		}
		for d := 10; d <= 15; d++ {
			if i == 5 && d == 15 {
				continue // MNC3 filler
			}
			errs[i][d-10] = fmt.Errorf("%w: %s digit %d in octet %d is %#x", ErrPLMNIdentityDigits, field, i%3+1, octet, d)
		}
	}
	return errs
}()

// ValidatePLMNIdentity checks a three-octet PLMN-Id per 3GPP TS 29.002
// V19.1.0 §17.7.8 (also used in §17.7.13). Low/high nibbles contain
// MCC1/MCC2, MCC3/MNC3 and MNC1/MNC2 respectively. All digits are decimal;
// only MNC3 may be 1111, indicating a two-digit MNC. The same layout is
// used in TS 24.008 §10.5.1.3 and TS 24.501 §§9.11.3.4, 9.11.3.85.
func ValidatePLMNIdentity(octets []byte) error {
	if len(octets) != 3 {
		return fmt.Errorf("%w (got %d octets)", ErrPLMNIdentityLength, len(octets))
	}
	for i, d := range [3]byte{octets[0] & 0xf, octets[0] >> 4, octets[1] & 0xf} {
		if d > 9 {
			return plmnDigitErrors[i][d-10]
		}
	}
	for i, d := range [3]byte{octets[2] & 0xf, octets[2] >> 4, octets[1] >> 4} {
		if d > 9 && (i != 2 || d != 0xf) {
			return plmnDigitErrors[i+3][d-10]
		}
	}
	return nil
}

// PLMN holds decimal MCC and MNC strings, preserving leading zeros and the
// MNC length (3GPP TS 23.003 V20.2.0 §§2.2, 12.1). Use NewPLMN to validate
// a value; Bytes also checks values constructed directly.
type PLMN struct{ MCC, MNC string }

// NewPLMN checks a three-digit MCC followed by a two- or three-digit MNC
// per 3GPP TS 23.003 V20.2.0 §2.2. On failure it returns the zero PLMN.
func NewPLMN(mcc, mnc string) (PLMN, error) {
	if err := checkPLMNField(mcc, "MCC", identity{min: 3, max: 3, err: ErrMCCLength}); err != nil {
		return PLMN{}, err
	}
	if err := checkPLMNField(mnc, "MNC", identity{min: 2, max: 3, err: ErrMNCLength}); err != nil {
		return PLMN{}, err
	}
	return PLMN{MCC: mcc, MNC: mnc}, nil
}

func checkPLMNField(digits, field string, id identity) error {
	if digits == "" {
		return fmt.Errorf("%w (got an empty %s)", ErrEmpty, field)
	}
	if i := firstNonDigit(digits); i >= 0 {
		return fmt.Errorf("%w: %q at index %d of the %s", ErrNotDigits, digits[i], i, field)
	}
	if len(digits) < id.min || len(digits) > id.max {
		return fmt.Errorf("%w (got %d %s digits)", id.err, len(digits), field)
	}
	return nil
}

// All MCCs and MNCs can share substrings of one immutable 3000-byte string.
// A two-digit MNC uses the last two characters of its zero-padded triplet.
var decimalTriplets = func() string {
	var digits [3 * 1000]byte
	for i := range 1000 {
		digits[3*i] = '0' + byte(i/100)
		digits[3*i+1] = '0' + byte(i/10%10)
		digits[3*i+2] = '0' + byte(i%10)
	}
	return string(digits[:])
}()

func triplet(a, b, c byte) string {
	start := 3 * (100*int(a) + 10*int(b) + int(c))
	return decimalTriplets[start : start+3]
}

// DecodePLMN reads exactly three octets per 3GPP TS 29.002 V19.1.0
// §17.7.8 (also used in §17.7.13). It applies ValidatePLMNIdentity first,
// preserving a two-digit MNC when MNC digit 3 is filler. On failure it
// returns the zero PLMN.
func DecodePLMN(b []byte) (PLMN, error) {
	if err := ValidatePLMNIdentity(b); err != nil {
		return PLMN{}, err
	}
	mcc := triplet(b[0]&0xf, b[0]>>4, b[1]&0xf)
	first, second, third := b[2]&0xf, b[2]>>4, b[1]>>4
	if third == 0xf {
		return PLMN{MCC: mcc, MNC: triplet(0, first, second)[1:]}, nil
	}
	return PLMN{MCC: mcc, MNC: triplet(first, second, third)}, nil
}

// Bytes encodes p per 3GPP TS 29.002 V19.1.0 §17.7.8, using filler in
// MNC digit 3 for a two-digit MNC. If NewPLMN rejects p, Bytes returns
// [3]byte{0xff, 0xff, 0xff}, which DecodePLMN rejects. It never panics.
func (p PLMN) Bytes() [3]byte {
	// No diagnostic is returned here. Reject bad lengths before scanning.
	if len(p.MCC) != 3 || (len(p.MNC) != 2 && len(p.MNC) != 3) ||
		firstNonDigit(p.MCC) >= 0 || firstNonDigit(p.MNC) >= 0 {
		return [3]byte{0xff, 0xff, 0xff}
	}
	third := byte(0xf)
	if len(p.MNC) == 3 {
		third = p.MNC[2] - '0'
	}
	return [3]byte{(p.MCC[0] - '0') | (p.MCC[1]-'0')<<4, (p.MCC[2] - '0') | third<<4, (p.MNC[0] - '0') | (p.MNC[1]-'0')<<4}
}

// String returns p.MCC + "-" + p.MNC, including for an invalid PLMN.
func (p PLMN) String() string { return p.MCC + "-" + p.MNC }

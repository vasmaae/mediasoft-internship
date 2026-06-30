package roman

import "testing"

func TestToArabic(t *testing.T) {
	tests := map[string]int{
		"I":         1,
		"IV":        4,
		"IX":        9,
		"XLII":      42,
		"MCMXCIV":   1994,
		"MMMCMXCIX": 3999,
		" mcm ":     1900,
	}

	for input, want := range tests {
		got, err := ToArabic(input)
		if err != nil {
			t.Fatalf("ToArabic(%q) returned error: %v", input, err)
		}
		if got != want {
			t.Fatalf("ToArabic(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestToArabicRejectsInvalidInput(t *testing.T) {
	tests := []string{"", "ABC", "IIII", "VV", "IL", "IC", "XM"}

	for _, input := range tests {
		if _, err := ToArabic(input); err == nil {
			t.Fatalf("ToArabic(%q) expected error", input)
		}
	}
}

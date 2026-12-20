package landing

import "testing"

// Tags that stand elsewhere than last, and other tag spellings, fold too; two
// experimental ids with different numbers stay two.
func TestMoreModelTagSpellingsFoldToOneModel(t *testing.T) {
	for _, row := range [][2]string{
		{"gemini-2.5-flash-preview-04-17-thinking", "gemini-2.5-flash"},
		{"gemini-2.5-flash-preview-04-17-thinking", "gemini-2.5-flash-preview-05-20"},
		{"gemini-2.5-pro@default", "gemini-2.5-pro"},
		{"gemini-2.5-pro@latest", "gemini-2.5-pro"},
		{"gemini-2.5-pro:free", "gemini-2.5-pro"},
		{"gemini-2.5-pro-rc", "gemini-2.5-pro"},
		{"gemini-2.5-pro-rc1", "gemini-2.5-pro"},
		{"gemini-2.5-pro-alpha", "gemini-2.5-pro"},
		{"gemini-2.5-pro-2025-06", "gemini-2.5-pro"},
		{"gemini-2.5-pro-preview-2025-06", "gemini-2.5-pro"},
	} {
		if a, b := normalModel(row[0]), normalModel(row[1]); a != b {
			t.Errorf("%q folds to %q, %q to %q: one model read as two", row[0], a, row[1], b)
		}
	}
	for _, row := range [][2]string{
		{"gemini-exp-1206", "gemini-exp-1121"},
		{"gemini-2.5-pro:free", "gemini-2.5-flash"},
	} {
		if normalModel(row[0]) == normalModel(row[1]) {
			t.Errorf("%q and %q are two models but fold to one", row[0], row[1])
		}
	}
}

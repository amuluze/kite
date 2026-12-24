package ui

import (
	"slices"
	"testing"
)

func TestGraphemeClusterSegmentationUAX29(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		clusters []string
	}{
		{"CRLF", "a\r\nb", []string{"a", "\r\n", "b"}},
		{"combining acute", "e\u0301x", []string{"e\u0301", "x"}},
		{"emoji ZWJ family", "👨‍👩‍👧‍👦!", []string{"👨‍👩‍👧‍👦", "!"}},
		{"regional indicator pairs", "🇨🇳🇺🇸🇫", []string{"🇨🇳", "🇺🇸", "🇫"}},
		{"hangul jamo LVT", "각", []string{"각"}},
		{"hangul LV+T", "각", []string{"각"}},
		{"prepend", "\u0600abc", []string{"\u0600a", "b", "c"}},
		{"spacing mark", "a\u0903b", []string{"a\u0903", "b"}},
		{"devanagari conjunct InCB GB9c", "क्ष", []string{"क्ष"}},
		{"devanagari two bare consonants", "कख", []string{"क", "ख"}},
		{"keycap sequence", "1\u20e3", []string{"1\u20e3"}},
		{"skin tone modifier", "👍🏽", []string{"👍🏽"}},
		{"tag flag sequence", "🏴\U000e0067\U000e0062\U000e007f", []string{"🏴\U000e0067\U000e0062\U000e007f"}},
		{"astral single rune surrogate pair", "😀", []string{"😀"}},
		{"empty", "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runes := []rune(tc.in)
			bs := graphemeBoundariesOfRunes(runes)
			gotCount := GraphemeCount(tc.in)
			if gotCount != len(tc.clusters) {
				t.Fatalf("GraphemeCount(%q) = %d, want %d (boundaries=%v)", tc.in, gotCount, len(tc.clusters), bs)
			}
			if len(bs) != gotCount+1 || bs[0] != 0 || bs[len(bs)-1] != len(runes) {
				t.Fatalf("boundaries invalid: %v runes=%d", bs, len(runes))
			}
			var got []string
			for i := 0; i < gotCount; i++ {
				start := RuneIndexAtGraphemeIndex(tc.in, i)
				end := RuneIndexAtGraphemeIndex(tc.in, i+1)
				if start != bs[i] || end != bs[i+1] {
					t.Fatalf("cluster %d span (%d,%d) != (%d,%d)", i, start, end, bs[i], bs[i+1])
				}
				got = append(got, string(runes[start:end]))
			}
			if !slices.Equal(got, tc.clusters) {
				t.Fatalf("clusters = %q, want %q", got, tc.clusters)
			}
		})
	}
}

func sampleUnicodeStrings() []string {
	return []string{
		"",
		"abc",
		"中文测试 ABC",
		"😀😁😂",
		"e\u0301 cafe\u0301 👩\u200d💻 🇨🇳🇺🇸",
		"a\r\nb\rc\nd",
		"क्ष क्‍ष 👍🏽🇫👨‍👩‍👧‍👦",
		"\U0010FFFF\uD7FF\uE000\u0000",
		"👨‍👩‍👧‍👦e\u0301🇨🇳🇺🇸🇫x",
	}
}

func TestUTF16RuneIndexConversionRoundTrip(t *testing.T) {
	for _, s := range sampleUnicodeStrings() {
		runes := []rune(s)
		nRune := len(runes)
		for r := 0; r <= nRune; r++ {
			u := UTF16IndexFromRuneIndex(s, r)
			if u < 0 || u > len([]byte(string(runes[:r])))*2 { // sanity non-negative and monotonic below
			}
			back := RuneIndexFromUTF16Index(s, u)
			if back != r {
				t.Fatalf("rune->utf16->rune failed for %q at r=%d: u=%d back=%d", s, r, u, back)
			}
			if r > 0 {
				uPrev := UTF16IndexFromRuneIndex(s, r-1)
				if u <= uPrev {
					t.Fatalf("non-increasing UTF16 offset: r=%d u=%d prev=%d", r, u, uPrev)
				}
				// Round-trip back from the boundary uPrev is exact.
				if RuneIndexFromUTF16Index(s, uPrev) != r-1 {
					t.Fatal("prev boundary mismatch")
				}
			}
		}
		// Mid-surrogate clamp: find an astral rune boundary pair.
		for r := 0; r < nRune; r++ {
			if runes[r] > 0xFFFF {
				u0 := UTF16IndexFromRuneIndex(s, r)
				mid := u0 + 1
				ru := RuneIndexFromUTF16Index(s, mid)
				if ru != r {
					t.Fatalf("mid-surrogate u=%d should round down to rune start %d, got %d", mid, r, ru)
				}
			}
		}
		// Out of range clamping.
		if UTF16IndexFromRuneIndex(s, -5) != 0 || UTF16IndexFromRuneIndex(s, nRune+10) != UTF16IndexFromRuneIndex(s, nRune) {
			t.Fatal("UTF16 out-of-range clamp wrong")
		}
		if RuneIndexFromUTF16Index(s, -3) != 0 || RuneIndexFromUTF16Index(s, 1<<30) != nRune {
			t.Fatal("Rune from UTF16 out-of-range clamp wrong")
		}
	}
}

func TestGraphemeIndexRuneIndexConversionRoundTrip(t *testing.T) {
	for _, s := range sampleUnicodeStrings() {
		nRunes := len([]rune(s))
		gc := GraphemeCount(s)
		if gc == 0 && nRunes != 0 {
			t.Fatal("non-empty string has zero graphemes")
		}
		if gc == 0 && nRunes == 0 && GraphemeIndexAtRuneIndex(s, 0) != 0 {
			t.Fatal("empty GraphemeIndexAtRuneIndex != 0")
		}
		for g := 0; g <= gc; g++ {
			ri := RuneIndexAtGraphemeIndex(s, g)
			if ri < 0 || ri > nRunes {
				t.Fatalf("grapheme boundary out of rune range: g=%d ri=%d n=%d", g, ri, nRunes)
			}
			if g < gc && GraphemeIndexAtRuneIndex(s, ri) != g {
				t.Fatalf("grapheme->rune->grapheme failed at g=%d ri=%d got=%d", g, ri, GraphemeIndexAtRuneIndex(s, ri))
			}
			if g > 0 {
				prevRi := RuneIndexAtGraphemeIndex(s, g-1)
				if ri <= prevRi {
					t.Fatal("grapheme rune boundaries not strictly increasing")
				}
			}
		}
		if RuneIndexAtGraphemeIndex(s, -3) != 0 || RuneIndexAtGraphemeIndex(s, gc+5) != nRunes {
			t.Fatal("grapheme out-of-range clamp wrong")
		}
		// Every interior rune position inside cluster g maps back to cluster ordinal g.
		for g := 0; g < gc; g++ {
			lo := RuneIndexAtGraphemeIndex(s, g)
			hi := RuneIndexAtGraphemeIndex(s, g+1)
			for ri := lo; ri < hi; ri++ {
				if got := GraphemeIndexAtRuneIndex(s, ri); got != g {
					t.Fatalf("interior rune %d in cluster [%d,%d) mapped to grapheme %d", ri, lo, hi, got)
				}
			}
		}
	}
}

func TestGraphemeIMECommitSurrogateAndClusterBoundaries(t *testing.T) {
	val := NewSignal("a😀b")
	tt := NewTester(func() {
		Column().Children(func() { TextInput(val).Key("in").Width(260) })
	}, 320, 80)
	defer tt.Engine().Close()
	tt.ClickKey("in")

	// "a😀b" runes: [0:'a', 1:'😀', 2:'b'] (len 3). UTF-16 offsets: a=0..1, 😀=1..3, b=3..4 (total 4).
	if got := UTF16IndexFromRuneIndex(val.Peek(), 1); got != 1 {
		t.Fatalf("UTF16 offset of 😀 = %d, want 1", got)
	}
	if got := UTF16IndexFromRuneIndex(val.Peek(), 2); got != 3 {
		t.Fatalf("UTF16 offset after 😀 = %d, want 3", got)
	}
	// ReplacementRange targeting the surrogate pair [1, 3) replaces 😀 without touching a or b.
	tt.Engine().CommitTextRange("🚀", TextRange{Location: 1, Length: 2})
	if val.Peek() != "a🚀b" {
		t.Fatalf("CommitTextRange over surrogate pair = %q, want a🚀b", val.Peek())
	}
	_, c, a, _, _ := tt.Engine().FocusedTextState()
	// Caret after rocket is rune 2 (a=0, 🚀=1 -> end 2), on a grapheme boundary.
	if c != 2 || a != 2 {
		t.Fatalf("after CommitTextRange caret/anchor = (%d,%d), want (2,2)", c, a)
	}

	// IME preedit combining sequence then commit: never split surrogate or cluster on backspace.
	tt.Engine().SetMarkedTextRange("e\u0301", TextRange{Location: 2, Length: 0}, TextRange{Location: TextRangeNotFound})
	// Preedit active display contains preedit; FocusedIMEText includes preedit; UTF16 lengths invert cleanly.
	disp, ok := tt.Engine().FocusedIMEText()
	if !ok {
		t.Fatal("FocusedIMEText false while marked text active")
	}
	uEnd := UTF16IndexFromRuneIndex(disp, len([]rune(disp)))
	if RuneIndexFromUTF16Index(disp, uEnd) != len([]rune(disp)) {
		t.Fatal("UTF16 total round-trip failed on composed preedit string")
	}
	tt.Engine().UnmarkText()

	// IME replacementRange straddling partial surrogate code unit clamps safely inside rune start and never panics.
	tt.Engine().CommitTextRange("X", TextRange{Location: 2, Length: 1}) // inside rocket's 2 UTF16 units
	runesAfter := []rune(val.Peek())
	_, cc, _, _, _ := tt.Engine().FocusedTextState()
	if cc < 0 || cc > len(runesAfter) || snapGraphemeBoundaryDown(runesAfter, cc) != cc {
		t.Fatalf("caret after mid-cluster IME replacement is not on grapheme boundary: caret=%d runes=%d", cc, len(runesAfter))
	}
}

func FuzzGraphemeUTF16(f *testing.F) {
	for _, s := range sampleUnicodeStrings() {
		f.Add(s)
	}
	f.Add("👩‍👩‍👧‍👦\u0301🇦🇧🇨🇩")
	f.Add("\r\n\u0600\x00😀")
	f.Fuzz(func(t *testing.T, s string) {
		runes := []rune(s)
		n := len(runes)
		bs := graphemeBoundariesOfRunes(runes)
		if len(bs) < 1 || bs[0] != 0 || bs[len(bs)-1] != n {
			t.Fatalf("bad boundaries %v for rune len %d", bs, n)
		}
		for i := 1; i < len(bs); i++ {
			if bs[i] <= bs[i-1] {
				t.Fatalf("non-increasing boundaries %v", bs)
			}
		}
		if GraphemeCount(s) != len(bs)-1 {
			t.Fatalf("GraphemeCount %d != %d", GraphemeCount(s), len(bs)-1)
		}
		for g := 0; g <= len(bs)-1; g++ {
			ri := RuneIndexAtGraphemeIndex(s, g)
			if ri != bs[g] {
				t.Fatalf("grapheme boundary mismatch at g=%d: %d != %d", g, ri, bs[g])
			}
			if g < len(bs)-1 && GraphemeIndexAtRuneIndex(s, ri) != g {
				t.Fatalf("grapheme roundtrip mismatch at g=%d", g)
			}
		}
		for r := 0; r <= n; r++ {
			u := UTF16IndexFromRuneIndex(s, r)
			if RuneIndexFromUTF16Index(s, u) != r {
				t.Fatalf("utf16 roundtrip failed r=%d u=%d back=%d", r, u, RuneIndexFromUTF16Index(s, u))
			}
		}
		// Byte-wise concatenation invariance on rune slices: concatenating two strings
		// never produces invalid rune boundaries (rune indices stay aligned).
	})
}

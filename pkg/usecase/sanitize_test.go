package usecase

import "testing"

func TestSanitizeText(t *testing.T) {
	tests := map[string]struct{ in, want string }{
		"HTML タグを取り除く": {"<b>これは</b>第1話です。", "これは第1話です。"},
		"文字参照を取り除く":    {"A&amp;B", "AB"},
		"制御文字を取り除く":    {"a\tb\nc", "abc"},
		"連続する空白をまとめる":  {"a   b", "a b"},
		"普通の文章は変えない":   {"これは作品0999のシーズン1の第1話です。", "これは作品0999のシーズン1の第1話です。"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := sanitizeText(tt.in); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

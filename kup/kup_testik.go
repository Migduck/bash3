package kup

import (
	"bytes"
	"testing"
)

func TestWriteUniqueLines(t *testing.T) {
	tests := []struct {
		name   string
		lines  []string
		opts   Options
		expect string
	}{
		{
			name:   "без параметров",
			lines:  []string{"a", "a", "b", "a"},
			opts:   Options{},
			expect: "a\nb\n",
		},
		{
			name:   "-c количество строк",
			lines:  []string{"a", "a", "b"},
			opts:   Options{Count: true},
			expect: "2 a\n1 b\n",
		},
		{
			name:   "-d только дубликаты",
			lines:  []string{"x", "y", "x", "z", "y"},
			opts:   Options{Dup: true},
			expect: "x\ny\n",
		},
		{
			name:   "-u только уникальные",
			lines:  []string{"a", "b", "a", "c"},
			opts:   Options{Uniq: true},
			expect: "b\nc\n",
		},
		{
			name:   "-f пропуск полей",
			lines:  []string{"aboba apple", "labuba apple", "hubabuba banana"},
			opts:   Options{NumFields: 1, Dup: true},
			expect: "aboba apple\n",
		},
		{
			name:   "-s пропуск символов",
			lines:  []string{"SVOabcXYZ", "abcQQQ", "ZOVabcXYZ"},
			opts:   Options{NumChars: 3, Dup: true},
			expect: "SVOabcXYZ\n",
		},
		{
			name:   "-i игнорировать регистр",
			lines:  []string{"Aa", "aA", "b"},
			opts:   Options{IgnoreCase: true, Dup: true},
			expect: "Aa\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			WriteUniqueLines(&buf, tt.lines, tt.opts)
			got := buf.String()
			if got != tt.expect {
				t.Fatalf("Тест %q не прошёл\nожидалось:\n%q\nполучено:\n%q\n", tt.name, tt.expect, got)
			}
		})
	}
}

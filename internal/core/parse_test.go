package core

import "testing"

func TestParseOutputLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want Entry
		ok   bool
	}{
		{
			name: "valid",
			line: "Алёна:2",
			want: Entry{Name: "Алёна", Count: 2},
			ok:   true,
		},
		{
			name: "missing colon",
			line: "Алёна",
			ok:   false,
		},
		{
			name: "invalid count",
			line: "Алёна:two",
			ok:   false,
		},
		{
			name: "empty",
			line: "",
			ok:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseOutputLine(tt.line)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if got != tt.want {
				t.Fatalf("entry = %#v, want %#v", got, tt.want)
			}
		})
	}
}

package main

import (
	"strings"
	"testing"
)

const procMeminfo = `MemTotal:       33552644 kB
MemFree:         1234567 kB
MemAvailable:   29835171 kB
Buffers:          123456 kB
Cached:         25000000 kB
SwapCached:            0 kB
Active:         20000000 kB
Inactive:       10000000 kB
HugePages_Total:       0
Hugepagesize:       2048 kB
`

func TestParseMeminfo(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    MemInfo
		wantErr bool
	}{
		{
			name:  "typical /proc/meminfo",
			input: procMeminfo,
			want: MemInfo{
				Total: 33552644 * 1024,
				Avail: 29835171 * 1024,
				Used:  (33552644 - 29835171) * 1024,
			},
		},
		{
			name:  "MemAvailable zero is valid",
			input: "MemTotal: 100 kB\nMemAvailable: 0 kB\n",
			want:  MemInfo{Total: 102400, Avail: 0, Used: 102400},
		},
		{
			name:  "keys without colon or unit are ignored",
			input: "MemTotalX: 5 kB\nMemTotal 7 kB\nMemAvailable: 0 kB\nMemTotal: 100 kB\n",
			want:  MemInfo{Total: 102400, Avail: 0, Used: 102400},
		},
		{
			name:    "missing MemTotal",
			input:   "MemFree: 1 kB\nMemAvailable: 1 kB\n",
			wantErr: true,
		},
		{
			name:    "missing MemAvailable",
			input:   "MemTotal: 1 kB\nMemFree: 1 kB\n",
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "garbage only",
			input:   "Hello\nWorld 42\n",
			wantErr: true,
		},
		{
			name:    "non-numeric MemTotal",
			input:   "MemTotal: foo kB\nMemAvailable: 1 kB\n",
			wantErr: true,
		},
		{
			name:    "missing kB unit",
			input:   "MemTotal: 1\nMemAvailable: 1 kB\n",
			wantErr: true,
		},
		{
			name:    "MemTotal beyond int range",
			input:   "MemTotal: 18446744073709551615 kB\nMemAvailable: 0 kB\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMeminfo(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseMeminfo() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if *got != tt.want {
				t.Errorf("parseMeminfo() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestResolvePort(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "empty falls back to default", raw: "", want: defaultPort},
		{name: "explicit port", raw: "1127", want: "1127"},
		{name: "canonicalized", raw: "+080", want: "80"},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "out of range", raw: "65536", wantErr: true},
		{name: "not a number", raw: "abc", wantErr: true},
		{name: "trailing space", raw: "1027 ", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolvePort(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolvePort(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got != tt.want {
				t.Errorf("resolvePort(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

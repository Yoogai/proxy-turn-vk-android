package main

import "testing"

func TestParseMaxGeneratedPasswords(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int
		wantErr bool
	}{
		{name: "default", value: "", want: defaultMaxGeneratedPasswords},
		{name: "whitespace default", value: "   ", want: defaultMaxGeneratedPasswords},
		{name: "minimum", value: "1", want: 1},
		{name: "configured fifty", value: "50", want: 50},
		{name: "upper bound", value: "256", want: 256},
		{name: "trimmed", value: " 50 ", want: 50},
		{name: "zero", value: "0", wantErr: true},
		{name: "negative", value: "-1", wantErr: true},
		{name: "above upper bound", value: "257", wantErr: true},
		{name: "not a number", value: "fifty", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMaxGeneratedPasswords(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseMaxGeneratedPasswords(%q) expected error, got %d", tt.value, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseMaxGeneratedPasswords(%q) unexpected error: %v", tt.value, err)
			}
			if got != tt.want {
				t.Fatalf("parseMaxGeneratedPasswords(%q) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}

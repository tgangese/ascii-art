package main

import (
	"reflect"
	"testing"
)

func TestSplitInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "Standard split",
			input: "Hello\\nThere",
			want:  []string{"Hello", "There"},
		},
		{
			name:  "Multiple delimiters",
			input: "Hello\\n\\nThere",
			want:  []string{"Hello", "", "There"},
		},
		{
			name:  "Leading delimiter",
			input: "\\nHello",
			want:  []string{"", "Hello"},
		},
		{
			name:  "No delimiter",
			input: "Hello",
			want:  []string{"Hello"},
		},
		{
			name:  "Empty string",
			input: "",
			want:  []string{""},
		},
		{
			name:  "Trailing delimiter",
			input: "End\\n",
			want:  []string{"End", ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitInput(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitInput(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
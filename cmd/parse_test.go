package cmd

import (
	"maps"
	"slices"
	"testing"
)

func Test_parseFlags(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		args []string
		want map[string]string
	}{
		{
			name: "No flags",
			args: make([]string, 0),
			want: make(map[string]string, 0),
		},
		{
			name: "Single flag",
			args: []string{"--lang", "tsx"},
			want: map[string]string{"lang": "tsx"},
		},
		{
			name: "Single flag (no value)",
			args: []string{"--help"},
			want: map[string]string{"help": ""},
		},
		{
			name: "Single flag (no value, shorthand)",
			args: []string{"-o"},
			want: map[string]string{"override": ""},
		},
		{
			name: "Multiple flags",
			args: []string{"--lang", "tsx", "--style", "css"},
			want: map[string]string{"lang": "tsx", "style": "css"},
		},
		{
			name: "Mixed flags",
			args: []string{"--override", "--style", "css"},
			want: map[string]string{"override": "", "style": "css"},
		},
	}
	flagShorthands := map[string]string{
		"o": "override",
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseFlags(tt.args, flagShorthands)

			if !maps.Equal(got, tt.want) {
				t.Errorf("parseFlags() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseNonFlags(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		args []string
		want []string
	}{
		{
			name: "No args",
			args: []string{},
			want: []string{""},
		},
		{
			name: "Single non-flag arg",
			args: []string{"MyComponent"},
			want: []string{"MyComponent"},
		},
		{
			name: "Multiple non-flag args",
			args: []string{"./src/components", "MyComponent"},
			want: []string{"./src/components", "MyComponent"},
		},
		{
			name: "Only flags",
			args: []string{"--lang", "tsx"},
			want: []string{""},
		},
		{
			name: "Non-flags with value flag",
			args: []string{"./src", "MyComponent", "--lang", "tsx"},
			want: []string{"./src", "MyComponent"},
		},
		{
			name: "Non-flags with boolean flag",
			args: []string{"--override", "MyComponent"},
			want: []string{"MyComponent"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseNonFlags(tt.args)
			if !slices.Equal(got, tt.want) {
				t.Errorf("parseNonFlags() = %v, want %v", got, tt.want)
			}
		})
	}
}

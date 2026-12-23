package cmd

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestRemoveCmd_Structure(t *testing.T) {
	if removeCmd.Use != "remove [pattern...]" {
		t.Errorf("removeCmd.Use = %q, want %q", removeCmd.Use, "remove [pattern...]")
	}
	if removeCmd.RunE == nil {
		t.Error("removeCmd.RunE should not be nil")
	}
}

func TestResolveExactMatches(t *testing.T) {
	table := map[string][]string{
		"a":   {"alpha"},
		"al":  {"alpha"}, // resolves to the same item as "a"
		"b":   {"beta"},
		"dup": {"m1", "m2"},
	}
	matchFn := func(p string) ([]string, error) {
		return table[p], nil
	}
	keyFn := func(s string) string { return s }

	tests := []struct {
		name      string
		patterns  []string
		want      []string
		wantErr   bool
		errSubstr string
	}{
		{
			name:     "AllSingleMatch",
			patterns: []string{"a", "b"},
			want:     []string{"alpha", "beta"},
		},
		{
			name:     "SingleMatchOnly",
			patterns: []string{"a"},
			want:     []string{"alpha"},
		},
		{
			name:     "DeduplicatesSameTarget",
			patterns: []string{"a", "al"},
			want:     []string{"alpha"},
		},
		{
			name:      "ZeroMatchFails",
			patterns:  []string{"a", "ghost"},
			wantErr:   true,
			errSubstr: "ghost",
		},
		{
			name:      "ZeroMatchFailsRegardlessOfOrder",
			patterns:  []string{"ghost", "a"},
			wantErr:   true,
			errSubstr: "ghost",
		},
		{
			name:      "MultipleMatchFails",
			patterns:  []string{"a", "dup"},
			wantErr:   true,
			errSubstr: "dup",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveExactMatches(tt.patterns, matchFn, keyFn)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result=%v)", got)
				}
				if tt.errSubstr != "" && !strings.Contains(err.Error(), tt.errSubstr) {
					t.Errorf("error %q does not mention pattern %q", err.Error(), tt.errSubstr)
				}
				if got != nil {
					t.Errorf("expected nil result on error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolveExactMatches_PropagatesMatchFnError(t *testing.T) {
	wantErr := fmt.Errorf("boom")
	matchFn := func(p string) ([]string, error) {
		return nil, wantErr
	}
	keyFn := func(s string) string { return s }

	_, err := resolveExactMatches([]string{"a"}, matchFn, keyFn)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error %q does not wrap matchFn error", err.Error())
	}
}

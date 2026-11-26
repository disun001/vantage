package chat

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want Status
		ok   bool
	}{
		{"claude:waiting", Status{"claude", Waiting}, true},
		{"claude:working", Status{"claude", Working}, true},
		{"claude:finished", Status{"claude", Finished}, true},
		{"claude:error", Status{"claude", Error}, true},
		{"claude:idle", Status{"claude", Idle}, true},
		{"", Status{}, false},
		{"claude", Status{}, false},
		{"claude:bogus", Status{}, false},
		{":idle", Status{}, false},
		{"Cl aude:idle", Status{}, false},
	}
	for _, tt := range tests {
		got, ok := Parse(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("Parse(%q) = %v, %v; want %v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestFormatRoundTrip(t *testing.T) {
	s := Status{"claude", Waiting}
	if got, ok := Parse(s.String()); !ok || got != s {
		t.Fatalf("round trip: %v %v", got, ok)
	}
}

func TestWorstFirst(t *testing.T) {
	in := []State{Idle, Working, Error, Finished, Waiting, Working}
	got := WorstFirst(in)
	want := []State{Error, Waiting, Finished, Working, Working, Idle}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if in[0] != Idle {
		t.Error("input was modified")
	}
}

func TestSeen(t *testing.T) {
	if got := Finished.Seen(); got != Idle {
		t.Errorf("Finished.Seen() = %v", got)
	}
	for _, s := range []State{Working, Waiting, Error, Idle} {
		if s.Seen() != s {
			t.Errorf("%v.Seen() changed it", s)
		}
	}
}

func TestAlive(t *testing.T) {
	for cmd, want := range map[string]bool{"claude": true, "node": true, "2.1.332": true, "zsh": false, "ssh": false, "": false} {
		if got := Alive("claude", cmd); got != want {
			t.Errorf("Alive(claude, %q) = %v", cmd, got)
		}
	}
	if Alive("other", "claude") {
		t.Error("unknown provider is never alive")
	}
}

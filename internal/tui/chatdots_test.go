package tui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/disun001/vantage/internal/chat"
	"github.com/disun001/vantage/internal/tmux"
)

func TestDotRunCapsAtThree(t *testing.T) {
	five := []chat.State{chat.Error, chat.Idle, chat.Working, chat.Waiting, chat.Idle}
	d := newDotRun(five)
	if len(d.states) != 3 || d.extra != 2 || d.width() != 5+3 {
		t.Fatalf("run = %+v width %d", d, d.width())
	}
	if newDotRun(nil).width() != 0 {
		t.Error("no chats must take no room")
	}
	if w := newDotRun(five[:2]).width(); w != 3 {
		t.Errorf("two dots take %d, want 3", w)
	}
}

func TestMergeRowsCollectsChatsPerWindowAndDropsStale(t *testing.T) {
	live := []tmux.Session{{ID: "$1", Name: "s", Windows: 2}}
	wins := []tmux.Window{{SessionID: "$1", Index: 1, Name: "a", Panes: 3}, {SessionID: "$1", Index: 2, Name: "b", Panes: 1}}
	panes := []tmux.PaneRef{
		{Session: "s", Window: 1, Chat: "claude:waiting", Command: "claude"},
		{Session: "s", Window: 1, Chat: "claude:working", Command: "2.1.332"},
		{Session: "s", Window: 1, Chat: "claude:working", Command: "zsh"}, // chat is gone
		{Session: "s", Window: 2, Chat: "garbage", Command: "claude"},
	}
	rows := mergeRows(live, wins, panes, nil)
	if got, want := rows[0].Wins[0].Chats, []chat.State{chat.Waiting, chat.Working}; !reflect.DeepEqual(got, want) {
		t.Errorf("window 1 chats = %v, want %v", got, want)
	}
	if rows[0].Wins[1].Chats != nil {
		t.Errorf("window 2 chats = %v", rows[0].Wins[1].Chats)
	}
}

func chatRow() row {
	return row{Name: "api", Live: true, Windows: 2, Panes: 4, Wins: []win{
		{Index: 1, Name: "main", Panes: 3, Active: true, Chats: []chat.State{chat.Finished, chat.Waiting}},
		{Index: 2, Name: "logs", Panes: 1, Chats: []chat.State{chat.Error}},
	}}
}

func TestWindowLineShowsDotsBeforePaneCount(t *testing.T) {
	m := model{focus: focusSidebar, current: "other"}
	r := chatRow()
	got := ansi.Strip(m.winLine(r, 0, false))
	if ansi.StringWidth(got) != sidebarW {
		t.Errorf("width %d: %q", ansi.StringWidth(got), got)
	}
	if !strings.Contains(got, "● ● 3p") {
		t.Errorf("want dots before the count: %q", got)
	}
	if plain := ansi.Strip(m.winLine(row{Wins: []win{{Index: 1, Name: "x", Panes: 2}}}, 0, false)); strings.ContainsAny(plain, "●○") {
		t.Errorf("a window without chats shows dots: %q", plain)
	}
}

func TestFinishedReadsIdleWhenWindowIsOnScreen(t *testing.T) {
	r := chatRow()
	onScreen := model{current: "api"}
	if got := onScreen.chatStates(r, r.Wins[0]); got[0] != chat.Idle || got[1] != chat.Waiting {
		t.Errorf("on screen: %v", got)
	}
	elsewhere := model{current: "other"}
	if got := elsewhere.chatStates(r, r.Wins[0]); got[0] != chat.Finished {
		t.Errorf("not on screen: %v", got)
	}
	r.Wins[0].Active = false // another window of the shown session is current
	if got := onScreen.chatStates(r, r.Wins[0]); got[0] != chat.Finished {
		t.Errorf("inactive window: %v", got)
	}
}

func TestFoldedSessionShowsWorstChatsFirst(t *testing.T) {
	m := model{focus: focusSidebar, current: "other", folded: map[string]bool{"api": true}}
	line := ansi.Strip(m.rowLine(chatRow(), false))
	if ansi.StringWidth(line) != sidebarW {
		t.Errorf("width %d: %q", ansi.StringWidth(line), line)
	}
	if !strings.Contains(line, "● ● ● 2w 4p") {
		t.Errorf("folded session should list its chats before the counts: %q", line)
	}
	m.folded = nil
	if open := ansi.Strip(m.rowLine(chatRow(), false)); strings.Contains(open, "●") {
		t.Errorf("an unfolded session must not repeat its windows' dots: %q", open)
	}
	got := m.foldedChats(chatRow())
	if want := []chat.State{chat.Error, chat.Waiting, chat.Finished}; !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestSeenPanesFindsFinishedChatsInTheShownWindow(t *testing.T) {
	live := []tmux.Session{{ID: "$1", Name: "api"}, {ID: "$2", Name: "web"}}
	wins := []tmux.Window{
		{SessionID: "$1", Index: 1, Active: true},
		{SessionID: "$1", Index: 2},
		{SessionID: "$2", Index: 1, Active: true},
	}
	panes := []tmux.PaneRef{
		{Session: "api", Window: 1, Pane: "%1", Chat: "claude:finished", Command: "claude"},
		{Session: "api", Window: 1, Pane: "%2", Chat: "claude:waiting", Command: "claude"},
		{Session: "api", Window: 1, Pane: "%3", Chat: "claude:finished", Command: "zsh"}, // stale
		{Session: "api", Window: 2, Pane: "%4", Chat: "claude:finished", Command: "claude"},
		{Session: "web", Window: 1, Pane: "%5", Chat: "claude:finished", Command: "claude"},
	}
	got := seenPanes(live, wins, panes, "api")
	if want := []string{"%1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("seenPanes = %v, want %v", got, want)
	}
	if got := seenPanes(live, wins, panes, ""); got != nil {
		t.Errorf("nothing on screen: %v", got)
	}
}

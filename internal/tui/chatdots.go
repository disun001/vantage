package tui

import (
	"strconv"

	"github.com/disun001/vantage/internal/chat"
	"github.com/disun001/vantage/internal/tmux"
)

// maxDots is how many chat dots a line shows before it counts the rest.
const maxDots = 3

// dotRun is the chat dots of one line: up to maxDots states, then "+N" for
// the ones that did not fit.
type dotRun struct {
	states []chat.State
	extra  int
}

func newDotRun(states []chat.State) dotRun {
	if len(states) <= maxDots {
		return dotRun{states: states}
	}
	return dotRun{states: states[:maxDots], extra: len(states) - maxDots}
}

// width is the cells the run takes, 0 when there is nothing to draw.
func (d dotRun) width() int {
	if len(d.states) == 0 {
		return 0
	}
	w := len(d.states)*2 - 1
	if d.extra > 0 {
		w += 1 + len("+"+strconv.Itoa(d.extra))
	}
	return w
}

// spaced is the cells the run takes with the one that sets it apart from what
// follows, 0 when there is nothing to draw.
func (d dotRun) spaced() int {
	if w := d.width(); w > 0 {
		return w + 1
	}
	return 0
}

// chatLook is how each state is drawn: a ring for a resting chat, a colored
// dot for any other. Read only.
var chatLook = map[chat.State]struct{ glyph, color string }{
	chat.Idle:     {iconRing, mocOverlay},
	chat.Working:  {iconDot, mocBlue},
	chat.Finished: {iconDot, mocGreen},
	chat.Waiting:  {iconDot, mocPeach},
	chat.Error:    {iconDot, mocRed},
}

// addDots draws the run: dots separated by a space, then the overflow count.
func (l *lineBuf) addDots(d dotRun) {
	for i, s := range d.states {
		if i > 0 {
			l.add(mocText, "", false, " ")
		}
		l.add(chatLook[s].color, "", false, chatLook[s].glyph)
	}
	if d.extra > 0 {
		l.add(mocOverlay2, "", false, " +"+strconv.Itoa(d.extra))
	}
}

// chatStates are a window's chats as the user should see them: a finished
// chat in the window on screen counts as seen, so it reads idle.
func (m model) chatStates(r row, w win) []chat.State {
	if len(w.Chats) == 0 {
		return nil
	}
	out := append([]chat.State(nil), w.Chats...)
	if w.Active && r.Name == m.current {
		for i, s := range out {
			out[i] = s.Seen()
		}
	}
	return out
}

// foldedChats are all of a session's chats, most urgent first: what its line
// shows while its windows are hidden.
func (m model) foldedChats(r row) []chat.State {
	var all []chat.State
	for _, w := range r.Wins {
		all = append(all, m.chatStates(r, w)...)
	}
	return chat.WorstFirst(all)
}

// seenPanes are the panes whose finished chat the user is looking at: those
// in the active window of the session on screen. The sidebar writes idle to
// them so the dot stays idle after the user moves on.
func seenPanes(live []tmux.Session, wins []tmux.Window, panes []tmux.PaneRef, current string) []string {
	if current == "" {
		return nil
	}
	shown := -1
	for _, s := range live {
		if s.Name != current {
			continue
		}
		for _, w := range wins {
			if w.SessionID == s.ID && w.Active {
				shown = w.Index
			}
		}
	}
	var out []string
	for _, p := range panes {
		if p.Session != current || p.Window != shown {
			continue
		}
		if st, ok := chat.Parse(p.Chat); ok && st.State == chat.Finished && chat.Alive(st.Provider, p.Command) {
			out = append(out, p.Pane)
		}
	}
	return out
}

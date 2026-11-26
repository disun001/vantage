package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/x/ansi"
)

// entry is one top-level line of any list: a session, a host or a project.
// All three share the layout: a fold sign, the name, then on the right a plain
// dim note and a status dot. The cursor line is tinted.
type entry struct {
	name     string
	nameFG   string
	fold     string // "+", "-" or " "
	meta     string // right-hand note, plain text
	dot      string // status glyph, empty for none
	dotFG    string
	chats    dotRun // chat dots, left of the note
	cursor   bool   // the cursor is on this line
	onScreen bool   // the session shown in the terminal: mauve, bold
}

// foldW is the fold sign before a name: " - ".
const foldW = 3

// winIndent is what a window line carries before its title: " ├ ".
const winIndent = 4

// cursorBG is the tint of the line under the cursor, brighter while the
// sidebar has the focus.
func (m model) cursorBG(on bool) string {
	switch {
	case !on:
		return ""
	case m.focus == focusSidebar:
		return mocSurf1
	}
	return mocSurf0
}

func (m model) entryLine(e entry) string {
	l := lineBuf{bg: m.cursorBG(e.cursor)}
	l.add(mocText, "", false, " ")
	l.add(mocOverlay, "", false, e.fold+" ")
	fg, bold := e.nameFG, e.cursor
	if e.onScreen {
		fg, bold = mocMauve, true
	}
	room := max(sidebarW-foldW-plainTailW(e.meta, e.dot, e.chats)-1, 1)
	l.add(fg, "", bold, ansi.Truncate(e.name, room, "…"))
	l.plainTail(e.meta, e.dot, e.dotFG, e.chats)
	return l.String()
}

// plainTailW is the width of what plainTail draws.
func plainTailW(meta, dot string, chats dotRun) int {
	w := 1 // the margin
	if cw := chats.width(); cw > 0 {
		w += cw
		if meta == "" { // else the note's own leading space separates them
			w++
		}
	}
	if meta != "" {
		w += lineWidth(meta) + 1
	}
	if dot != "" {
		w += 2
	}
	return w
}

// plainTail draws the right edge: a dim note, the status dot, a margin.
func (l *lineBuf) plainTail(meta, dot, dotFG string, chats dotRun) {
	l.padTo(sidebarW - plainTailW(meta, dot, chats))
	if chats.width() > 0 {
		l.addDots(chats)
		if meta == "" {
			l.add(mocText, "", false, " ")
		}
	}
	if meta != "" {
		l.add(mocOverlay2, "", false, " "+meta)
	}
	if dot != "" {
		l.add(dotFG, "", false, " "+dot)
	}
	l.add(mocText, "", false, " ")
}

func (m model) itemLine(it item, selected bool) string {
	r := m.rows[it.Row]
	if it.Win >= 0 {
		return m.winLine(r, it.Win, selected)
	}
	return m.rowLine(r, selected)
}

// rowLine draws a session. The one on screen has its name in mauve bold. A
// live session shows its window and pane counts; while it is folded its chat
// dots appear too, since its windows are hidden. Saved ones carry no mark: the
// list headings already split live from saved.
func (m model) rowLine(r row, selected bool) string {
	e := entry{name: r.Name, nameFG: mocSub, fold: " ", cursor: selected, onScreen: r.Name == m.current}
	if r.Live {
		e.nameFG, e.meta = mocText, fmt.Sprintf("%dw %dp", r.Windows, r.Panes)
		if len(r.Wins) > 0 {
			e.fold = "+"
			if m.expanded(r) {
				e.fold = "-"
			} else {
				e.chats = newDotRun(m.foldedChats(r))
			}
		}
	}
	return m.entryLine(e)
}

// winLine draws window i of a session as a plain line hanging off it: a tree
// guide, the window number and title, and the pane count on the right. Only
// the active window of the session on screen is yellow. Chat dots sit before
// the pane count.
func (m model) winLine(r row, i int, selected bool) string {
	w := r.Wins[i]
	l := lineBuf{bg: m.cursorBG(selected)}
	guide := "├"
	if i == len(r.Wins)-1 {
		guide = "└"
	}
	meta := fmt.Sprintf("%dp", w.Panes)
	digits := 1
	for _, o := range r.Wins {
		digits = max(digits, len(strconv.Itoa(o.Index)))
	}
	fg, bold := mocSub, selected
	if w.Active && r.Name == m.current {
		fg, bold = mocYellow, true
	}
	l.add(mocText, "", false, "  ")
	l.add(mocOverlay, "", false, guide+" ")
	dots := newDotRun(m.chatStates(r, w))
	dotsW := 0
	if dots.width() > 0 {
		dotsW = dots.width() + 1
	}
	room := max(sidebarW-winIndent-len(meta)-3-dotsW, 1)
	title := ansi.Truncate(fmt.Sprintf("%*d %s", digits, w.Index, w.Name), room, "…")
	l.add(fg, "", bold, title)
	l.padTo(sidebarW - len(meta) - 2 - dotsW)
	if dotsW > 0 {
		l.add(mocText, "", false, " ")
		l.addDots(dots)
	}
	l.add(mocOverlay, "", false, " "+meta+" ")
	return l.String()
}

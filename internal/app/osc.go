package app

import (
	"bytes"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// colorConn watches a session stream for OSC 11/111 and alt-screen cell
// fills, so overlay headers can follow a program's background.
type colorConn struct {
	*session.Stream
	pane   *Pane
	redraw func()
}

func (c *colorConn) Read(p []byte) (int, error) {
	n, err := c.Stream.Read(p)
	if n > 0 && c.pane.watchProgramColors(p[:n]) && c.redraw != nil {
		c.redraw()
	}
	return n, err
}

const (
	surfaceUnknown int32 = iota
	surfaceLight
	surfaceDark
)

const (
	progressNone uint8 = iota
	progressNormal
	progressError
	progressIndeterminate
	progressPaused
)

func packProgress(state uint8, percent int) uint32 {
	if state == progressNone {
		return 0
	}
	percent = min(max(percent, 0), 100)
	return uint32(state)<<8 | uint32(percent)
}

func unpackProgress(v uint32) (uint8, int) {
	return uint8(v >> 8), int(v & 0xff)
}

// watchProgramColors notes OSC 11/111 and a full-screen program's cell
// backgrounds, so an overlay header can follow the screen the program
// paints instead of the window.
func (p *Pane) watchProgramColors(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	p.oscMu.Lock()
	defer p.oscMu.Unlock()
	prevProgress := p.progress.Load()
	p.oscTail = append(p.oscTail, b...)
	changed := false
	for {
		n := p.consumeEscape(p.oscTail)
		if n == 0 {
			break
		}
		p.oscTail = p.oscTail[n:]
		changed = p.syncSurface() || changed
	}
	if len(p.oscTail) > 512 {
		p.oscTail = bytes.Clone(p.oscTail[len(p.oscTail)-128:])
	}
	return changed || p.progress.Load() != prevProgress
}

func (p *Pane) syncSurface() bool {
	want := p.osc11
	if want == surfaceUnknown && p.altScreen && p.sgrBg != surfaceUnknown {
		want = p.sgrBg
	}
	if p.surfaceDark.Load() == want {
		return false
	}
	p.surfaceDark.Store(want)
	return true
}

func (p *Pane) consumeEscape(b []byte) int {
	i := bytes.IndexByte(b, 0x1b)
	if i < 0 {
		p.noteText(b)
		return len(b)
	}
	if i > 0 {
		p.noteText(b[:i])
		return i
	}
	if len(b) < 2 {
		return 0
	}
	switch b[1] {
	case ']':
		return p.consumeOSC(b)
	case '[':
		return p.consumeCSI(b)
	case 'c':
		p.resetProgramColors()
		return 2
	default:
		return 1
	}
}

func (p *Pane) resetProgramColors() {
	p.osc11 = surfaceUnknown
	p.progress.Store(0)
	p.clearSGRBg()
	p.altScreen = false
}

func (p *Pane) clearSGRBg() {
	p.sgrBg = surfaceUnknown
	p.sgrCurBg = surfaceUnknown
	p.sgrDefaultN, p.sgrDarkN, p.sgrLightN = 0, 0, 0
}

func (p *Pane) consumeOSC(b []byte) int {
	rest := b[2:]
	end := oscEnd(rest)
	if end < 0 {
		if len(b) > 160 {
			return 1
		}
		return 0
	}
	payload := rest[:end]
	skip := 2 + end + oscTerminatorLen(rest[end:])
	switch {
	case bytes.Equal(payload, []byte("111")):
		p.osc11 = surfaceUnknown
	case bytes.HasPrefix(payload, []byte("11;")):
		c, parsed := parseOSCColor(string(payload[3:]))
		if parsed {
			p.osc11 = surfaceTone(c)
		}
	case bytes.Equal(payload, []byte("9;4")):
		p.progress.Store(0)
	case bytes.HasPrefix(payload, []byte("9;4;")):
		if state, pct, ok := parseOSCProgress(string(payload[4:])); ok {
			p.progress.Store(packProgress(state, pct))
		}
	}
	return skip
}

func parseOSCProgress(s string) (uint8, int, bool) {
	parts := strings.Split(s, ";")
	if len(parts) == 0 || parts[0] == "" {
		return 0, 0, false
	}
	st, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || st < int(progressNone) || st > int(progressPaused) {
		return 0, 0, false
	}
	if st == int(progressNone) {
		return progressNone, 0, true
	}
	pct := 0
	if len(parts) >= 2 && strings.TrimSpace(parts[1]) != "" {
		if v, parseErr := strconv.Atoi(strings.TrimSpace(parts[1])); parseErr == nil {
			pct = min(max(v, 0), 100)
		}
	}
	return uint8(st), pct, true
}

func (p *Pane) consumeCSI(b []byte) int {
	if len(b) < 3 {
		return 0
	}
	i := 2
	for i < len(b) {
		c := b[i]
		if c >= 0x40 && c <= 0x7e {
			p.applyCSI(b[2:i], c)
			return i + 1
		}
		i++
		if i > 96 {
			return 1
		}
	}
	return 0
}

func (p *Pane) applyCSI(params []byte, cmd byte) {
	priv := byte(0)
	if len(params) > 0 && (params[0] == '?' || params[0] == '>' || params[0] == '=') {
		priv, params = params[0], params[1:]
	}
	switch {
	case priv == '?' && (cmd == 'h' || cmd == 'l'):
		on := cmd == 'h'
		for _, n := range parseCSINums(params) {
			if n == 1049 || n == 1047 || n == 47 {
				p.altScreen = on
				if !on {
					p.clearSGRBg()
				}
			}
		}
	case priv == 0 && cmd == 'm':
		if bg, ok := sgrBackground(parseCSIParams(params)); ok {
			p.noteSGRBg(bg)
		}
	case priv == 0 && cmd == 'J':
		if p.altScreen && isScreenErase(parseCSINums(params)) {
			p.addSGRWeight(p.sgrCurBg, eraseDisplayWeight)
		}
	}
}

// eraseDisplayWeight weights a full-screen erase so a small colored logo or
// highlight in a default-background TUI does not flip the overlay header.
const eraseDisplayWeight = 200

func isScreenErase(nums []int) bool {
	return len(nums) == 0 || nums[0] == 0 || nums[0] == 2
}

func (p *Pane) noteText(b []byte) {
	n := visibleRunes(b)
	if n == 0 {
		return
	}
	if p.sgrCurBg == surfaceUnknown && !p.altScreen {
		// Ignore normal shell text before alt-screen starts, so scrollback
		// does not outweigh a reattached snapshot's cell fills.
		return
	}
	p.addSGRWeight(p.sgrCurBg, n)
}

func visibleRunes(b []byte) int {
	n := 0
	for _, c := range b {
		if c >= 0x20 && c < 0x7f || c >= 0x80 && c&0xc0 != 0x80 {
			n++
		}
	}
	return n
}

func (p *Pane) noteSGRBg(bg int32) {
	p.sgrCurBg = bg
	if bg != surfaceUnknown {
		p.addSGRWeight(bg, 1)
		return
	}
	p.updateSGRBg()
}

func (p *Pane) addSGRWeight(bg int32, n int) {
	switch bg {
	case surfaceDark:
		p.sgrDarkN += n
	case surfaceLight:
		p.sgrLightN += n
	default:
		p.sgrDefaultN += n
	}
	p.updateSGRBg()
}

func (p *Pane) updateSGRBg() {
	if p.sgrDefaultN >= p.sgrDarkN && p.sgrDefaultN >= p.sgrLightN {
		p.sgrBg = surfaceUnknown
		return
	}
	if p.sgrDarkN >= p.sgrLightN {
		p.sgrBg = surfaceDark
	} else {
		p.sgrBg = surfaceLight
	}
}

func parseCSINums(b []byte) []int {
	if len(b) == 0 {
		return nil
	}
	var nums []int
	for _, part := range bytes.Split(b, []byte{';'}) {
		nums = append(nums, atoi(string(part)))
	}
	return nums
}

func parseCSIParams(b []byte) [][]int {
	if len(b) == 0 {
		return nil
	}
	var groups [][]int
	for _, part := range bytes.Split(b, []byte{';'}) {
		var g []int
		for _, sub := range bytes.Split(part, []byte{':'}) {
			g = append(g, atoi(string(sub)))
		}
		groups = append(groups, g)
	}
	return groups
}

func sgrBackground(params [][]int) (int32, bool) {
	if len(params) == 0 {
		return surfaceUnknown, true
	}
	tone, found := int32(0), false
	for i := 0; i < len(params); i++ {
		g := params[i]
		if len(g) == 0 {
			continue
		}
		n := g[0]
		switch {
		case n == 0:
			tone, found = surfaceUnknown, true
		case n == 48 && len(g) >= 2:
			if t, ok := sgrBGSub(g[1:]); ok {
				tone, found = t, true
			}
		case n == 48:
			t, skip, ok := sgrBGFollow(params[i+1:])
			if ok {
				tone, found = t, true
				i += skip
			}
		case n >= 40 && n <= 47:
			tone, found = surfaceTone(ansi16(n-40, false)), true
		case n >= 100 && n <= 107:
			tone, found = surfaceTone(ansi16(n-100, true)), true
		case n == 49:
			tone, found = surfaceUnknown, true
		case n == 38 && len(g) == 1:
			i += sgrColorSkip(params[i+1:])
		}
	}
	return tone, found
}

func sgrBGSub(rest []int) (int32, bool) {
	if len(rest) == 0 {
		return 0, false
	}
	switch rest[0] {
	case 2:
		r, g, b, ok := truecolor(rest[1:])
		if !ok {
			return 0, false
		}
		return surfaceTone(ui.RGB(r, g, b)), true
	case 5:
		if len(rest) < 2 {
			return 0, false
		}
		return surfaceTone(color256(rest[1])), true
	default:
		return 0, false
	}
}

func sgrBGFollow(rest [][]int) (int32, int, bool) {
	if len(rest) == 0 {
		return 0, 0, false
	}
	switch scalar(rest[0]) {
	case 2:
		if len(rest) < 4 {
			return 0, 0, false
		}
		c := ui.RGB(uint8(scalar(rest[1])), uint8(scalar(rest[2])), uint8(scalar(rest[3])))
		return surfaceTone(c), 4, true
	case 5:
		if len(rest) < 2 {
			return 0, 0, false
		}
		return surfaceTone(color256(scalar(rest[1]))), 2, true
	default:
		return 0, 0, false
	}
}

func sgrColorSkip(rest [][]int) int {
	if len(rest) == 0 {
		return 0
	}
	switch scalar(rest[0]) {
	case 2:
		return min(4, len(rest))
	case 5:
		return min(2, len(rest))
	default:
		return 0
	}
}

func truecolor(rest []int) (r, g, b uint8, ok bool) {
	switch {
	case len(rest) >= 4:
		return uint8(rest[1]), uint8(rest[2]), uint8(rest[3]), true
	case len(rest) >= 3:
		return uint8(rest[0]), uint8(rest[1]), uint8(rest[2]), true
	default:
		return 0, 0, 0, false
	}
}

func scalar(g []int) int {
	if len(g) == 0 {
		return 0
	}
	return g[0]
}

func surfaceTone(c ui.Color) int32 {
	if theme.IsDarkColor(c) {
		return surfaceDark
	}
	return surfaceLight
}

func color256(n int) ui.Color {
	switch {
	case n < 0:
		return ui.RGB(0, 0, 0)
	case n < 16:
		return ansi16(n%8, n >= 8)
	case n < 232:
		n -= 16
		lev := [6]uint8{0, 95, 135, 175, 215, 255}
		return ui.RGB(lev[n/36], lev[n/6%6], lev[n%6])
	case n <= 255:
		v := uint8(8 + 10*(n-232))
		return ui.RGB(v, v, v)
	default:
		return ui.RGB(255, 255, 255)
	}
}

func ansi16(i int, bright bool) ui.Color {
	if i < 0 || i > 7 {
		i = 0
	}
	base := [8]ui.Color{
		ui.RGB(0, 0, 0),
		ui.RGB(205, 49, 49),
		ui.RGB(13, 188, 121),
		ui.RGB(229, 229, 16),
		ui.RGB(36, 114, 200),
		ui.RGB(188, 63, 188),
		ui.RGB(17, 168, 205),
		ui.RGB(229, 229, 229),
	}
	c := base[i]
	if bright && i == 0 {
		return ui.RGB(102, 102, 102)
	}
	if bright && i == 7 {
		return ui.RGB(255, 255, 255)
	}
	return c
}

func oscEnd(b []byte) int {
	if i := bytes.IndexByte(b, 0x07); i >= 0 {
		return i
	}
	if i := bytes.Index(b, []byte{0x1b, '\\'}); i >= 0 {
		return i
	}
	return -1
}

func oscTerminatorLen(b []byte) int {
	if len(b) > 0 && b[0] == 0x07 {
		return 1
	}
	return 2
}

func parseOSCColor(s string) (ui.Color, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "?" {
		return ui.Color{}, false
	}
	if strings.HasPrefix(s, "#") {
		return parseHexColor(s[1:])
	}
	if rest, found := strings.CutPrefix(s, "rgb:"); found {
		return parseRGBColor(rest)
	}
	return ui.Color{}, false
}

func parseHexColor(h string) (ui.Color, bool) {
	switch len(h) {
	case 3:
		b, err := hex.DecodeString(string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]}))
		if err != nil || len(b) != 3 {
			return ui.Color{}, false
		}
		return ui.RGB(b[0], b[1], b[2]), true
	case 6:
		b, err := hex.DecodeString(h)
		if err != nil || len(b) != 3 {
			return ui.Color{}, false
		}
		return ui.RGB(b[0], b[1], b[2]), true
	default:
		return ui.Color{}, false
	}
}

func parseRGBColor(s string) (ui.Color, bool) {
	parts := strings.Split(s, "/")
	if len(parts) != 3 {
		return ui.Color{}, false
	}
	r, okR := parseRGBPart(parts[0])
	g, okG := parseRGBPart(parts[1])
	b, okB := parseRGBPart(parts[2])
	if !okR || !okG || !okB {
		return ui.Color{}, false
	}
	return ui.RGB(r, g, b), true
}

func parseRGBPart(s string) (uint8, bool) {
	v, err := strconv.ParseUint(s, 16, 16)
	if err != nil || s == "" {
		return 0, false
	}
	switch len(s) {
	case 1, 2:
		return uint8(v), true
	case 3, 4:
		return uint8(v >> 8), true
	default:
		return 0, false
	}
}

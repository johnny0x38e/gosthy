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
	buf := b
	if len(p.oscTail) > 0 {
		p.oscTail = append(p.oscTail, b...)
		buf = p.oscTail
	}
	for len(buf) > 0 {
		n := p.consumeEscape(buf)
		if n == 0 {
			break
		}
		buf = buf[n:]
	}
	if len(buf) == 0 {
		p.oscTail = p.oscTail[:0]
	} else {
		if len(buf) > 512 {
			buf = buf[len(buf)-128:]
		}
		p.oscTail = append(p.oscTail[:0], buf...)
	}
	changed := p.syncSurface()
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
	p.osc11Color = ui.Color{}
	p.progress.Store(0)
	p.clearSGRBg()
	p.altScreen = false
}

func (p *Pane) clearSGRBg() {
	p.sgrBg = surfaceUnknown
	p.sgrCurBg = surfaceUnknown
	p.sgrFillColor = ui.Color{}
	p.sgrDarkColor, p.sgrLightColor, p.sgrCurColor = ui.Color{}, ui.Color{}, ui.Color{}
	p.sgrDefaultN, p.sgrDarkN, p.sgrLightN = 0, 0, 0
}

// terminalPadColor is the paint of leftover-row spacer and padding around
// the grid: OSC 11's live default background, else a full-screen program's
// majority cell fill (Ghostty window-padding-color=extend when the last
// row is a uniform non-default bg), else the terminal theme's default.
// MyGo's public Terminal does not expose vt.Colors, so this tracks those
// sequences as they arrive.
func (p *Pane) terminalPadColor(themeBg ui.Color) ui.Color {
	p.oscMu.Lock()
	defer p.oscMu.Unlock()
	if p.osc11Color.A > 0 {
		return p.osc11Color
	}
	if p.altScreen && p.sgrFillColor.A > 0 {
		return p.sgrFillColor
	}
	return themeBg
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
		p.osc11Color = ui.Color{}
	case bytes.HasPrefix(payload, []byte("11;")):
		c, parsed := parseOSCColor(string(payload[3:]))
		if parsed {
			p.osc11 = surfaceTone(c)
			p.osc11Color = c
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
		for rest := params; len(rest) > 0; {
			part, next := splitCSIPart(rest)
			if n := parseByteInt(part); n == 1049 || n == 1047 || n == 47 {
				p.altScreen = on
				if !on {
					p.clearSGRBg()
				}
			}
			rest = next
		}
	case priv == 0 && cmd == 'm':
		if bg, ok := sgrBackground(params); ok {
			p.noteSGRBg(bg.tone, bg.c)
		}
	case priv == 0 && cmd == 'J':
		if p.altScreen && isScreenErase(params) {
			p.addSGRWeight(p.sgrCurBg, eraseDisplayWeight)
		}
	}
}

// eraseDisplayWeight weights a full-screen erase so a small colored logo or
// highlight in a default-background TUI does not flip the overlay header.
const eraseDisplayWeight = 200

func isScreenErase(params []byte) bool {
	if len(params) == 0 {
		return true
	}
	first, _ := splitCSIPart(params)
	n := parseByteInt(first)
	return n == 0 || n == 2
}

func (p *Pane) noteText(b []byte) {
	if p.sgrCurBg == surfaceUnknown && !p.altScreen {
		// Ignore normal shell text before alt-screen starts, so scrollback
		// does not outweigh a reattached snapshot's cell fills.
		return
	}
	n := visibleRunes(b)
	if n == 0 {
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

func (p *Pane) noteSGRBg(bg int32, c ui.Color) {
	p.sgrCurBg = bg
	p.sgrCurColor = c
	if bg != surfaceUnknown {
		if c.A > 0 {
			switch bg {
			case surfaceDark:
				p.sgrDarkColor = c
			case surfaceLight:
				p.sgrLightColor = c
			}
		}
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
		p.sgrFillColor = ui.Color{}
		return
	}
	if p.sgrDarkN >= p.sgrLightN {
		p.sgrBg = surfaceDark
		p.sgrFillColor = p.sgrDarkColor
	} else {
		p.sgrBg = surfaceLight
		p.sgrFillColor = p.sgrLightColor
	}
}

type sgrBg struct {
	tone int32
	c    ui.Color
}

func splitCSIPart(b []byte) (part, rest []byte) {
	if i := bytes.IndexByte(b, ';'); i >= 0 {
		return b[:i], b[i+1:]
	}
	return b, nil
}

func parseByteInt(b []byte) int {
	n := 0
	for _, c := range b {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}

func parseColonSubparams(b []byte, dst *[6]int) int {
	count := 0
	for count < len(dst) {
		i := bytes.IndexByte(b, ':')
		if i < 0 {
			dst[count] = parseByteInt(b)
			return count + 1
		}
		dst[count] = parseByteInt(b[:i])
		count++
		b = b[i+1:]
	}
	return count
}

func sgrBackground(params []byte) (sgrBg, bool) {
	if len(params) == 0 {
		return sgrBg{tone: surfaceUnknown}, true
	}
	out, found := sgrBg{}, false
	for rest := params; len(rest) > 0; {
		part, next := splitCSIPart(rest)
		rest = next
		if colon := bytes.IndexByte(part, ':'); colon >= 0 {
			n := parseByteInt(part[:colon])
			switch {
			case n == 0 || n == 49:
				out, found = sgrBg{tone: surfaceUnknown}, true
			case n == 48:
				var sub [6]int
				count := parseColonSubparams(part[colon+1:], &sub)
				if bg, ok := sgrBGSub(sub[:count]); ok {
					out, found = bg, true
				}
			case n >= 40 && n <= 47:
				c := ansi16(n-40, false)
				out, found = sgrBg{tone: surfaceTone(c), c: c}, true
			case n >= 100 && n <= 107:
				c := ansi16(n-100, true)
				out, found = sgrBg{tone: surfaceTone(c), c: c}, true
			}
			continue
		}
		n := parseByteInt(part)
		switch {
		case n == 0 || n == 49:
			out, found = sgrBg{tone: surfaceUnknown}, true
		case n == 48:
			if bg, after, ok := sgrBGFollow(rest); ok {
				out, found = bg, true
				rest = after
			}
		case n >= 40 && n <= 47:
			c := ansi16(n-40, false)
			out, found = sgrBg{tone: surfaceTone(c), c: c}, true
		case n >= 100 && n <= 107:
			c := ansi16(n-100, true)
			out, found = sgrBg{tone: surfaceTone(c), c: c}, true
		case n == 38:
			rest = sgrColorSkip(rest)
		}
	}
	return out, found
}

func sgrBGSub(rest []int) (sgrBg, bool) {
	if len(rest) == 0 {
		return sgrBg{}, false
	}
	switch rest[0] {
	case 2:
		r, g, b, ok := truecolor(rest[1:])
		if !ok {
			return sgrBg{}, false
		}
		c := ui.RGB(r, g, b)
		return sgrBg{tone: surfaceTone(c), c: c}, true
	case 5:
		if len(rest) < 2 {
			return sgrBg{}, false
		}
		c := color256(rest[1])
		return sgrBg{tone: surfaceTone(c), c: c}, true
	default:
		return sgrBg{}, false
	}
}

func sgrBGFollow(rest []byte) (sgrBg, []byte, bool) {
	if len(rest) == 0 {
		return sgrBg{}, rest, false
	}
	modePart, after := splitCSIPart(rest)
	switch parseByteInt(modePart) {
	case 2:
		if len(after) == 0 {
			return sgrBg{}, rest, false
		}
		var rPart, gPart, bPart []byte
		rPart, after = splitCSIPart(after)
		if len(after) == 0 {
			return sgrBg{}, rest, false
		}
		gPart, after = splitCSIPart(after)
		if len(after) == 0 {
			return sgrBg{}, rest, false
		}
		bPart, after = splitCSIPart(after)
		c := ui.RGB(uint8(parseByteInt(rPart)), uint8(parseByteInt(gPart)), uint8(parseByteInt(bPart)))
		return sgrBg{tone: surfaceTone(c), c: c}, after, true
	case 5:
		if len(after) == 0 {
			return sgrBg{}, rest, false
		}
		var idxPart []byte
		idxPart, after = splitCSIPart(after)
		c := color256(parseByteInt(idxPart))
		return sgrBg{tone: surfaceTone(c), c: c}, after, true
	default:
		return sgrBg{}, rest, false
	}
}

func sgrColorSkip(rest []byte) []byte {
	if len(rest) == 0 {
		return rest
	}
	modePart, after := splitCSIPart(rest)
	skip := 0
	switch parseByteInt(modePart) {
	case 2:
		skip = 3
	case 5:
		skip = 1
	default:
		return rest
	}
	for range skip {
		if len(after) == 0 {
			return nil
		}
		_, after = splitCSIPart(after)
	}
	return after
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

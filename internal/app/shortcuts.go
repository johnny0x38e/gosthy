package app

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
)

const shortcutDisabled = "none"

var tabCommands = func() []*command {
	out := make([]*command, 0, 9)
	for n := 1; n <= 9; n++ {
		out = append(out, &command{
			ID:    fmt.Sprintf("showTab%d", n),
			Title: func(m locales.Messages) string { return m.ShowTab(n) },
			Accel: fmt.Sprintf("CmdOrCtrl+%d", n),
			Keys:  fmt.Sprintf("⌘%d", n),
			Other: ctrlShift(ui.Key0 + ui.Key(n)),
			Run:   func(a *App) { a.showTab(n) },
		})
	}
	return out
}()

var shortcutKeyNames = map[ui.Key]string{
	ui.KeyEnter: "Enter", ui.KeyEscape: "Escape", ui.KeyBackspace: "Backspace", ui.KeyTab: "Tab",
	ui.KeySpace: "Space", ui.KeyDelete: "Delete", ui.KeyInsert: "Insert", ui.KeyHome: "Home", ui.KeyEnd: "End",
	ui.KeyPageUp: "PageUp", ui.KeyPageDown: "PageDown", ui.KeyLeft: "Left", ui.KeyRight: "Right",
	ui.KeyUp: "Up", ui.KeyDown: "Down", ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyComma: ",",
	ui.KeyPeriod: ".", ui.KeySlash: "/", ui.KeySemicolon: ";", ui.KeyQuote: "'", ui.KeyBracketLeft: "[",
	ui.KeyBracketRight: "]", ui.KeyBackslash: `\`, ui.KeyBackquote: "`",
}

var shortcutModifiers = [...]struct {
	flag ui.Modifiers
	name string
}{{ui.Super, "Super"}, {ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Shift, "Shift"}}

type shortcut struct {
	Mods ui.Modifiers
	Key  ui.Key
}

func ctrlShift(k ui.Key) shortcut { return shortcut{ui.Ctrl | ui.Shift, k} }

func (s shortcut) String() string {
	var key string
	switch k := s.Key; {
	case k >= ui.KeyA && k <= ui.KeyZ:
		key = string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		key = string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		key = "F" + strconv.Itoa(int(k-ui.KeyF1)+1)
	default:
		key = shortcutKeyNames[k]
	}
	if key == "" {
		return ""
	}
	var b strings.Builder
	for _, mod := range shortcutModifiers {
		if s.Mods&mod.flag != 0 {
			b.WriteString(mod.name)
			b.WriteByte('+')
		}
	}
	b.WriteString(key)
	return b.String()
}

func parseShortcut(value string) shortcut {
	var s shortcut
	mods, key, hasMods := strings.CutLast(value, "+")
	if !hasMods {
		mods, key = "", value
	}
	if mods != "" {
		for mod := range strings.SplitSeq(mods, "+") {
			switch strings.ToLower(strings.TrimSpace(mod)) {
			case "super", "cmd", "command":
				s.Mods |= ui.Super
			case "cmdorctrl":
				s.Mods |= ui.Cmd
			case "ctrl", "control":
				s.Mods |= ui.Ctrl
			case "alt", "option":
				s.Mods |= ui.Alt
			case "shift":
				s.Mods |= ui.Shift
			default:
				return shortcut{}
			}
		}
	}
	key = strings.ToUpper(strings.TrimSpace(key))
	switch {
	case len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z':
		return shortcut{s.Mods, ui.KeyA + ui.Key(key[0]-'A')}
	case len(key) == 1 && key[0] >= '0' && key[0] <= '9':
		return shortcut{s.Mods, ui.Key0 + ui.Key(key[0]-'0')}
	case len(key) > 1 && key[0] == 'F':
		if n, err := strconv.Atoi(key[1:]); err == nil && n >= 1 && n <= 12 {
			return shortcut{s.Mods, ui.KeyF1 + ui.Key(n-1)}
		}
	}
	for k, name := range shortcutKeyNames {
		if strings.EqualFold(name, key) {
			return shortcut{s.Mods, k}
		}
	}
	return shortcut{}
}

func (s shortcut) assignable() bool {
	const modifiers = ui.Super | ui.Ctrl | ui.Alt | ui.Shift
	return s.String() != "" && s.Mods & ^modifiers == 0 &&
		(s.Mods&(ui.Super|ui.Ctrl|ui.Alt) != 0 || (s.Key >= ui.KeyF1 && s.Key <= ui.KeyF12))
}

func (cmd *command) binding() shortcut {
	switch value := config.Prefs.Shortcuts[cmd.ID]; value {
	case "":
		return cmd.defaultShortcut
	case shortcutDisabled:
		return shortcut{}
	default:
		if binding := parseShortcut(value); binding.assignable() {
			return binding
		}
		return cmd.defaultShortcut
	}
}

func (cmd *command) menuShortcut() string {
	if config.Prefs.Shortcuts[cmd.ID] == "" {
		return cmd.Accel
	}
	return cmd.binding().String()
}

func (cmd *command) shortcutLabel() string {
	if config.Prefs.Shortcuts[cmd.ID] == "" {
		return cmd.Keys
	}
	binding := cmd.binding()
	return ui.ShortcutText(binding.Mods, binding.Key)
}

func (cmd *command) tabCycleShortcut() shortcut {
	if config.Prefs.Shortcuts[cmd.ID] == "" {
		return cmd.defaultTabCycleShortcut()
	}
	return shortcut{}
}

func (cmd *command) defaultTabCycleShortcut() shortcut {
	switch cmd {
	case &cmdNextTab:
		if runtime.GOOS == "darwin" {
			// Ctrl+Tab is the native menu accelerator: the focused terminal
			// consumes Control keys, so c.Shortcut never sees them. Super is
			// yielded, so Shift+Cmd+] stays as the extra binding.
			return shortcut{ui.Cmd | ui.Shift, ui.KeyBracketRight}
		}
		return shortcut{ui.Ctrl, ui.KeyTab}
	case &cmdPrevTab:
		if runtime.GOOS == "darwin" {
			return shortcut{ui.Cmd | ui.Shift, ui.KeyBracketLeft}
		}
		return shortcut{ui.Ctrl | ui.Shift, ui.KeyTab}
	}
	return shortcut{}
}

func reservedShortcut(s shortcut) bool {
	if s.Mods == ui.Cmd {
		return slices.Contains([]ui.Key{ui.KeyA, ui.KeyC, ui.KeyM, ui.KeyV, ui.KeyX, ui.KeyZ}, s.Key) ||
			(s.Key == ui.KeyH && runtime.GOOS == "darwin") || (s.Key == ui.KeyQ && runtime.GOOS != "windows")
	}
	if s == (shortcut{ui.Cmd | ui.Shift, ui.KeyZ}) {
		return runtime.GOOS != "windows"
	}
	if runtime.GOOS == "darwin" {
		return s == (shortcut{ui.Cmd | ui.Alt, ui.KeyH}) || s == (shortcut{ui.Cmd | ui.Ctrl, ui.KeyF})
	}
	return s == (shortcut{0, ui.KeyF11}) || s == (shortcut{ui.Ctrl, ui.KeyW}) ||
		s == ctrlShift(ui.KeyC) || s == ctrlShift(ui.KeyV) ||
		(runtime.GOOS == "windows" && s == (shortcut{ui.Ctrl, ui.KeyY}))
}

func shortcutConflict(cmd *command, binding shortcut) *command {
	if binding.Key == ui.KeyUnknown {
		return nil
	}
	for _, other := range commands {
		if other != cmd && (other.binding() == binding || other.tabCycleShortcut() == binding) {
			return other
		}
	}
	return nil
}

func defaultShortcutConflict(cmd *command) *command {
	if other := shortcutConflict(cmd, cmd.defaultShortcut); other != nil {
		return other
	}
	return shortcutConflict(cmd, cmd.defaultTabCycleShortcut())
}

func hasShortcutOverrides() bool {
	for _, cmd := range commands {
		if cmd.ID != "" && config.Prefs.Shortcuts[cmd.ID] != "" {
			return true
		}
	}
	return false
}

func normalizeShortcutOverrides() {
	delete(config.Prefs.Shortcuts, "")
	for _, cmd := range commands {
		value := config.Prefs.Shortcuts[cmd.ID]
		binding := parseShortcut(value)
		if value != shortcutDisabled && (!binding.assignable() || reservedShortcut(binding)) {
			delete(config.Prefs.Shortcuts, cmd.ID)
		}
	}
	for {
		changed := false
		for _, cmd := range commands {
			value := config.Prefs.Shortcuts[cmd.ID]
			if value == "" || value == shortcutDisabled {
				continue
			}
			if shortcutConflict(cmd, cmd.binding()) != nil {
				delete(config.Prefs.Shortcuts, cmd.ID)
				changed = true
			}
		}
		if !changed {
			return
		}
	}
}

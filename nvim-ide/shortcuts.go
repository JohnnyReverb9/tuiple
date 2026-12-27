// Package nvimide gives tuiple what it shares with the Neovim setup in this
// directory.
package nvimide

import (
	_ "embed"
	"encoding/json"
	"sync"
)

// Group is a titled group of shortcuts. Only, when set, is the "keys"
// setting it exists with ("jetbrains").
type Group struct {
	Title string `json:"title"`
	Side  string `json:"side"` // the column of the help screen: left | right
	Only  string `json:"only"`
	Items []struct {
		Keys string `json:"keys"`
		Desc string `json:"desc"`
		Only string `json:"only"`
	} `json:"items"`
}

// The same file is what Neovim itself shows (lua/config/shortcuts.lua).
//
//go:embed nvim/shortcuts.json
var shortcuts []byte

// Shortcuts lists the editor's shortcuts.
var Shortcuts = sync.OnceValue(func() []Group {
	var out []Group
	_ = json.Unmarshal(shortcuts, &out) // checked by the tests
	return out
})

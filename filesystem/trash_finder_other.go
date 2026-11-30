//go:build !darwin

package filesystem

import "errors"

var errNoFinder = errors.New("Finder is only on macOS")

func finderTrashPaths() ([]string, error) { return nil, errNoFinder }

func finderFolderPaths(string) ([]string, error) { return nil, errNoFinder }

// RevealInFinder opens a Finder window with the item selected.
func RevealInFinder(string) error { return errNoFinder }

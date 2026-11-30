//go:build !windows

package setup

import "errors"

func fallbackLink(src, dst string) error { return errors.New("no fallback on this OS") }

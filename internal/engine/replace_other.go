//go:build !windows

package engine

import "os"

func replace(a, b string) error { return os.Rename(a, b) }

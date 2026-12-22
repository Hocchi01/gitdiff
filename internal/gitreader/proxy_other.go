//go:build !windows && (!darwin || !cgo)

package gitreader

import "net/url"

func systemProxy(*url.URL) (string, error) { return "", nil }

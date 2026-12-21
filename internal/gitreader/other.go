//go:build !windows

package gitreader

import "os/exec"

func configure(*exec.Cmd) {}

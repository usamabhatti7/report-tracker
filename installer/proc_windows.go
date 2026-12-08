//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hide stops helper console programs (powershell, reg, cmd) from flashing a window.
func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

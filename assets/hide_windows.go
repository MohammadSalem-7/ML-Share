// Medo | Mohammad Salem

package main

import (
	"os/exec"
	"syscall"
)

func medoHide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} }

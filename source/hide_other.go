//go:build !windows

package main

import "os/exec"

func medoHide(c *exec.Cmd) {}

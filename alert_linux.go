package alert

import (
	"os/exec"
	"syscall"
)

func Show(title, content string) bool {
	err := exec.Command("zenity", "--question", "--title", title, "--text", content).Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.Sys().(syscall.WaitStatus).ExitStatus() == 0
		}
	}
	return false
}

package alert

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func Show(title, content string) bool {
	script := fmt.Sprintf(`set T to button returned of (display dialog "%s" with title "%s" buttons {"No", "Yes"} default button "Yes")`, content, title)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.Sys().(syscall.WaitStatus).ExitStatus() == 0
		}
	}
	return strings.TrimSpace(string(out)) == "Yes"
}

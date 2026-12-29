// Package openurl launches URLs in the user's default browser.
package openurl

import (
	"fmt"
	"os/exec"
	"runtime"
)

// Open hands rawurl to the platform's URL opener.
func Open(rawurl string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", rawurl)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawurl)
	default:
		cmd = exec.Command("xdg-open", rawurl)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("open %s: %w", rawurl, err)
	}
	return nil
}

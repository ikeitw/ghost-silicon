//go:build windows

package namedpipe

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// Restrict connections to the account running this browser.
func currentUserDescriptor() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("namedpipe: get current user: %w", err)
	}
	return "D:(A;;GA;;;" + user.User.Sid.String() + ")", nil
}

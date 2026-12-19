package proc

import "context"

// OpenURL opens a web address in the user's browser.
func OpenURL(address string) error {
	return Command(context.Background(), "rundll32.exe", "url.dll,FileProtocolHandler", address).Run()
}

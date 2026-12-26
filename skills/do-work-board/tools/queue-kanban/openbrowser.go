package main

import (
	"log"
	"os/exec"
	"runtime"
)

// selectBrowserOpenCommand builds the *exec.Cmd that opens targetUrl in the
// platform's default browser, selecting the opener by goos ("darwin" |
// "windows" | anything else, treated as an xdg-open-capable unix). goos is a
// parameter so tests can assert every branch's argv on any host; nothing launches
// until Start()/Run().
func selectBrowserOpenCommand(goos string, targetUrl string) *exec.Cmd {
	switch goos {
	case "darwin":
		return exec.Command("open", targetUrl)
	case "windows":
		// rundll32's URL protocol handler avoids the quoting/parsing quirks of
		// routing through `cmd /c start`.
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", targetUrl)
	default:
		return exec.Command("xdg-open", targetUrl)
	}
}

// openBrowser launches the platform's default browser at targetUrl with Start(),
// never Run(): a slow or missing opener must not block the server. targetUrl is
// always built from the resolved listen address (bindServeListenerAndAnnounce in
// serve.go), never raw user input, and no shell is invoked. A failed launch is
// logged as a warning; the board keeps serving.
func openBrowser(targetUrl string) {
	command := selectBrowserOpenCommand(runtime.GOOS, targetUrl)
	if startErr := command.Start(); startErr != nil {
		log.Printf("queue-kanban serve: could not open browser at %s: %v", targetUrl, startErr)
	}
}

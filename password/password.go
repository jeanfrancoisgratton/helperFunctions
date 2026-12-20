// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 12:07:30
// Original filename: password/password.go
//
// Role: the terminal input primitive; everything else builds on GetPassword().

package password

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jeanfrancoisgratton/helperFunctions/v6"
	"golang.org/x/term"
)

// GetPassword reads a password from the terminal without echoing it.
//
// If debugmode is true the input is read in cleartext, through the regular
// prompt, which is convenient during development. This is a breaking change
// from v5: the function now returns an error instead of swallowing it.
func GetPassword(prompt string, debugmode bool) (string, error) {
	if debugmode {
		return helperFunctions.GetStringValFromPrompt(prompt), nil
	}

	fd := int(os.Stdin.Fd())

	// Get the initial state of the terminal.
	initialTermState, err := term.GetState(fd)
	if err != nil {
		return "", err
	}

	// Restore it in the event of an interrupt.
	// CITATION: Konstantin Shaposhnikov - https://groups.google.com/forum/#!topic/golang-nuts/kTVAbtee9UA
	c := make(chan os.Signal, 1) // buffered to satisfy go vet
	done := make(chan struct{})
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-c:
			_ = term.Restore(fd, initialTermState)
			os.Exit(1)
		case <-done: // GetPassword returned; do not leak this goroutine
		}
	}()
	// Stop looking for ^C on the channel, on every return path.
	defer func() {
		signal.Stop(c)
		close(done)
	}()

	// Now get the password.
	fmt.Print(prompt)
	p, err := term.ReadPassword(fd)
	fmt.Println("")
	if err != nil {
		return "", err
	}

	// Return the password as a string.
	return string(p), nil
}

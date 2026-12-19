// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 12:07:30
// Original filename: /password.go

package helperFunctions

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

// Breaking change: if DebugMode is true, we catch the passwd in cleartext

func GetPassword(prompt string, debugmode bool) string {
	if debugmode {
		return GetStringValFromPrompt(prompt)
	}
	// Get the initial state of the terminal.
	initialTermState, e1 := term.GetState(int(os.Stdin.Fd()))
	if e1 != nil {
		panic(e1)
	}

	// Restore it in the event of an interrupt.
	// CITATION: Konstantin Shaposhnikov - https://groups.google.com/forum/#!topic/golang-nuts/kTVAbtee9UA
	c := make(chan os.Signal, 1) // buffered to satisfy go vet
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		_ = term.Restore(int(os.Stdin.Fd()), initialTermState)
		os.Exit(1)
	}()

	// Now get the password.
	fmt.Print(prompt)
	p, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println("")
	if err != nil {
		panic(err)
	}

	// Stop looking for ^C on the channel.
	signal.Stop(c)

	// Return the password as a string.
	return string(p)
}

// ConfirmedPassword() this is a wrapper so that a password input prompt needs verification
// This means that the user gets prompted for the password (as before), but then
// gets re-prompted for the same input; if both differ, a boolean FALSE is returned. The library does not take
// any decision on what to do next, it's the caller's responsibility to do so

func GetConfirmedPassword(prompt string, debugmode bool) (string,bool) {
	p1:=GetPassword(prompt, debugmode)
	p2:=GetPassword("Confirm (retype the same input): ", debugmode)

	if p1 != p2 {
		return "", false
	}
	return p1, true
}
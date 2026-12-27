package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
	"golang.org/x/term"
)

// withCredentialReask wraps the cycle printer of a double-click window. When a
// cycle ends with rejected credentials it calls ask once; if ask saves new
// credentials the daemon picks them up on its next cycle (it re-reads .env
// while login is suspended) and the question can come again on a new
// rejection. If ask gives up, it is not repeated every cycle.
func withCredentialReask(next func(plugin.Status), ask func() bool, stdout io.Writer) func(plugin.Status) {
	gaveUp := false
	return func(status plugin.Status) {
		if next != nil {
			next(status)
		}
		rejected := status.State == plugin.StateLoginFailed && status.LastError == string(portal.CodeInvalidCredentials)
		if !rejected {
			gaveUp = false
			return
		}
		if gaveUp {
			return
		}
		if ask() {
			fmt.Fprintln(stdout, "Yeni bilgiler kaydedildi; giriş bir sonraki kontrolde yeniden denenecek.")
			fmt.Fprintln(stdout)
			return
		}
		gaveUp = true
	}
}

// askUntilDone runs ask, but returns false as soon as ctx ends: a read on the
// terminal cannot be interrupted, and Ctrl+C or `stop` must still end `run`.
// The abandoned read dies with the process.
func askUntilDone(ctx context.Context, ask func() bool) bool {
	// Ending during a password read would leave echo switched off.
	saved, _ := term.GetState(int(os.Stdin.Fd()))
	answer := make(chan bool, 1)
	go func() { answer <- ask() }()
	select {
	case ok := <-answer:
		return ok
	case <-ctx.Done():
		if saved != nil {
			_ = term.Restore(int(os.Stdin.Fd()), saved)
		}
		return false
	}
}

// credentialsFromEnvironment reports whether GSBWIFI_TC_KIMLIK or
// GSBWIFI_SIFRE come from the environment, which overrides .env.
func credentialsFromEnvironment() bool {
	return strings.TrimSpace(os.Getenv("GSBWIFI_TC_KIMLIK")) != "" || strings.TrimSpace(os.Getenv("GSBWIFI_SIFRE")) != ""
}

// reaskCredentials asks for the T.C. Kimlik No and password again in the
// running window and saves them to .env. It returns true when they were saved.
func reaskCredentials(stdout, stderr io.Writer) bool {
	fmt.Fprintln(stdout)
	if credentialsFromEnvironment() {
		fmt.Fprintln(stdout, "TC Kimlik No ya da şifre reddedildi. Bilgiler GSBWIFI_TC_KIMLIK / GSBWIFI_SIFRE ortam değişkenlerinden geliyor; onları düzeltip programı yeniden başlatın.")
		return false
	}
	fmt.Fprintln(stdout, "TC Kimlik No ya da şifre yanlış. Lütfen yeniden girin (çıkmak için pencereyi kapatın).")
	for attempt := 0; attempt < 3; attempt++ {
		if setCredentialsHint(nil, os.Stdin, stdout, stderr, false) == exitOK {
			return true
		}
		fmt.Fprintln(stdout, "Kaydedilemedi; tekrar deneyin.")
	}
	fmt.Fprintln(stdout, "Bilgiler kaydedilemedi. Programı kapatıp yeniden açtığınızda tekrar sorulur.")
	return false
}

package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// setupCheckTimeout bounds the trial login after first setup so an
// unreachable portal does not hold the window.
const setupCheckTimeout = 20 * time.Second

// checkCredentialsOnPortal performs one portal web login with the saved
// credentials (the same login the quota reader uses) and returns its error.
func checkCredentialsOnPortal() error {
	cfg, err := config.Load(config.LoadOptions{})
	if err != nil {
		return err
	}
	client, err := newPortalClient(portalConfig(cfg))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), setupCheckTimeout)
	defer cancel()
	_, err = client.Quota(ctx, cfg.Credentials.TCKimlik.Reveal(), cfg.Credentials.Sifre.Reveal())
	return err
}

// verifyAfterSetup tries the just-saved credentials once on the portal. A
// rejection asks for them again (at most three times); any other outcome,
// such as not being on GSBWIFI, is reported and the program continues.
func verifyAfterSetup(stdout io.Writer, check func() error, reprompt func() bool) {
	for attempt := 0; attempt < 3; attempt++ {
		fmt.Fprintln(stdout, "Bilgiler portalda deneniyor...")
		err := check()
		switch {
		case err == nil:
			fmt.Fprintln(stdout, "TC Kimlik No ve şifre doğru.")
			return
		case portal.CodeOf(err) == portal.CodeInvalidCredentials:
			fmt.Fprintln(stdout, "TC Kimlik No ya da şifre yanlış. Lütfen yeniden girin (çıkmak için pencereyi kapatın).")
			if !reprompt() {
				fmt.Fprintln(stdout, "Bilgiler kaydedilemedi; program bağlanınca yeniden denenecek.")
				return
			}
		default:
			fmt.Fprintln(stdout, "Bilgiler şu an denenemedi (GSBWIFI ağında olmayabilirsiniz ya da portal yanıt vermedi); program portala ulaşınca deneyecek.")
			return
		}
	}
	fmt.Fprintln(stdout, "Bilgiler yine reddedildi; program çalışmaya devam ediyor, portal girişte sorarsa yeniden soracak.")
}

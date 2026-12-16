package cli

import (
	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func portalConfig(cfg *config.Config) portal.Config {
	return portal.Config{
		LoginURL:      cfg.Portal.LoginURL,
		LogoutURL:     cfg.Portal.LogoutURL,
		TestURL:       cfg.Portal.TestURL,
		TestURLs:      cfg.Portal.EffectiveTestURLs(),
		UsernameField: cfg.Portal.UsernameField,
		PasswordField: cfg.Portal.PasswordField,
		SuccessText:   cfg.Portal.SuccessText,
		UserAgent:     "gsbwifi-alive/" + version + " (+https://github.com/Mefamex/GSBwifi-alive)",
	}
}

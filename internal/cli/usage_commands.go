package cli

// commandHelps holds the per-command help text shown by "help <command>".
var commandHelps = map[string]commandHelp{
	"run": {
		Summary: "Oturumu sürekli açık tut (Ctrl+C ile durur; --replace mevcut oturumu değiştirir)",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "log-level", Value: "seviye", Description: "debug | info | warn | error"},
			{Name: "replace", Description: "Çalışan mevcut oturumu zarifçe durdurup yerine geç"},
		},
		Examples: []string{
			"gsbwifi-alive run",
			"gsbwifi-alive run --replace",
			"gsbwifi-alive run --log-level debug",
		},
	},
	"once": {
		Summary: "Tek kontrol yap ve çık",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "log-level", Value: "seviye", Description: "debug | info | warn | error"},
			{Name: "json", Description: "Durumu JSON olarak yazdır"},
		},
		Examples: []string{
			"gsbwifi-alive once",
			"gsbwifi-alive once --json",
		},
	},
	"status": {
		Summary: "Son durumu göster (ağ isteği atmaz)",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "json", Description: "Durumu JSON olarak yazdır"},
		},
		Examples: []string{
			"gsbwifi-alive status",
			"gsbwifi-alive status --json",
		},
	},
	"stop": {
		Summary: "Çalışan run oturumunu zarifçe durdur (çıkış kodu 6: çalışan yok)",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{"gsbwifi-alive stop"},
	},
	"logout": {
		Summary: "İnternet oturumunu portaldan sonlandır",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "log-level", Value: "seviye", Description: "debug | info | warn | error"},
		},
		Examples: []string{"gsbwifi-alive logout"},
	},
	"quota": {
		Summary: "Portal kota bilgilerini göster",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "json", Description: "Kota bilgisini JSON olarak yazdır"},
		},
		Examples: []string{
			"gsbwifi-alive quota",
			"gsbwifi-alive quota --json",
		},
	},
	"check": {
		Summary: "Canlı teşhis yap",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "log-level", Value: "seviye", Description: "debug | info | warn | error"},
			{Name: "json", Description: "Raporu JSON olarak yazdır"},
			{Name: "test-login", Description: "Gerçek portal girişi dene"},
			{Name: "test-logout", Description: "Gerçek portal çıkışı dene"},
		},
		Examples: []string{
			"gsbwifi-alive check",
			"gsbwifi-alive check --test-login",
		},
	},
	"update": {
		Summary: "Yeni sürüm kontrolü yap (--apply ile SHA-256 doğrulamalı kur)",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "apply", Description: "Yeni sürümü SHA-256 doğrulayarak şimdi kur (72 saat beklemez)"},
			{Name: "json", Description: "Sonucu JSON olarak yazdır"},
		},
		Examples: []string{
			"gsbwifi-alive update",
			"gsbwifi-alive update --apply",
			"gsbwifi-alive update --json",
		},
	},
	"self-test": {
		Summary: "Programı çevrimdışı dene; ağa, ayarlara ve kayıtlara dokunmaz (güncelleme öncesi de çalışır)",
		Flags: []flagHelp{
			{Name: "json", Description: "Sonucu JSON olarak yazdır"},
			{Name: "settings", Description: "Kayıtlı ayarların kabul edildiğini de denetle"},
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (--settings ile)"},
		},
		Examples: []string{
			"gsbwifi-alive self-test",
			"gsbwifi-alive self-test --json",
		},
	},
	"paths": {
		Summary: "Platform standardı yolları göster",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "json", Description: "Yolları JSON olarak yazdır"},
		},
		Examples: []string{
			"gsbwifi-alive paths",
			"gsbwifi-alive paths --json",
		},
	},
	"open": {
		Summary: "config, logs veya state dizinini dosya yöneticisinde aç",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{
			"gsbwifi-alive open",
			"gsbwifi-alive open logs",
			"gsbwifi-alive open state",
		},
	},
	"version": {
		Summary: "Sürüm bilgisini yazdır (isteğe bağlı JSON ve güncelleme kontrolü)",
		Flags: []flagHelp{
			{Name: "json", Description: "Sürüm bilgisini JSON olarak yazdır"},
			{Name: "check", Description: "Yeni sürüm var mı kontrol et (yalnızca bildirir)"},
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{
			"gsbwifi-alive version",
			"gsbwifi-alive version --json",
			"gsbwifi-alive version --check",
		},
	},
	"logs": {
		Summary: "Son logları göster veya anonim destek paketi üret",
		Flags: []flagHelp{
			{Name: "tail", Value: "N", Description: "Son N log satırını göster (varsayılan 20)"},
			{Name: "export", Description: "Anonim destek paketi (.zip) üret (alt komut: logs export)"},
			{Name: "redact-level", Value: "seviye", Description: "standard veya strict (--level takma adı)"},
			{Name: "out", Value: "dosya", Description: "--export çıktı dosyası"},
			{Name: "yes", Description: "Export onay sorusunu atla"},
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{
			"gsbwifi-alive logs --tail 50",
			"gsbwifi-alive logs export --level strict --yes --out destek.zip",
			"gsbwifi-alive logs --export --out destek.zip",
		},
	},
	"logs inspect": {
		Summary: "Log teşhisi: problem yeri, sık hata ve öneri",
		Flags: []flagHelp{
			{Name: "file", Value: "dosya", Description: "Tek bir log dosyası veya rotated aktif log yolu"},
			{Name: "json", Description: "Makine okunur JSON raporu"},
			{Name: "recent", Value: "N", Description: "Gösterilecek son sorun sayısı (varsayılan 50)"},
			{Name: "max-bytes", Value: "N", Description: "Okunacak en fazla byte"},
			{Name: "component", Value: "ad", Description: "Yalnızca component (run, check, once...)"},
			{Name: "phase", Value: "ad", Description: "Yalnızca phase (portal_check, login, verify...)"},
			{Name: "error-code", Value: "kod", Description: "Yalnızca error_code"},
			{Name: "level", Value: "seviye", Description: "Yalnızca log seviyesi (INFO, WARN, ERROR, DEBUG)"},
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{
			"gsbwifi-alive logs inspect",
			"gsbwifi-alive logs inspect --error-code invalid_credentials",
		},
	},
	"settings set": {
		Summary: "Kimlik bilgilerini .env'e veya <anahtar> <değer> ayarını config.yaml'a kaydet",
		Flags: []flagHelp{
			{Name: "tc", Value: "11-hane", Description: "T.C. Kimlik No"},
			{Name: "tc-stdin", Description: "TC'yi stdin'den oku; süreç listesinde görünmez (--password-stdin ile ilk satır)"},
			{Name: "password-stdin", Description: "Şifreyi stdin'den tek satır olarak oku"},
			{Name: "harden-acl", Description: ".env dosya izinlerini kullanıcıya kısıtla (Windows'ta icacls, POSIX'te 0600)"},
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "password", Value: "sifre", Description: "GSBWIFI şifresi"},
		},
		Examples: []string{
			"gsbwifi-alive settings set",
			"gsbwifi-alive settings set --tc <11-haneli-tc> --password-stdin",
			"gsbwifi-alive settings set --tc-stdin --password-stdin",
			"gsbwifi-alive settings set check_interval 30",
			"gsbwifi-alive settings set log_level=debug",
		},
	},
	"settings keys": {
		Summary: "config.yaml içinde düzenlenebilir ayar anahtarlarını listele",
		Flags: []flagHelp{
			{Name: "json", Description: "Anahtar listesini JSON olarak yazdır"},
		},
		Examples: []string{
			"gsbwifi-alive settings keys",
			"gsbwifi-alive settings keys --json",
		},
	},
	"config show": {
		Summary: "Yapılandırma durumunu göster (sırlar maskelenir)",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
			{Name: "json", Description: "Yapılandırmayı JSON olarak yazdır (sırlar maskeli)"},
			{Name: "defaults", Description: "Yalnızca varsayılan ayarları göster"},
		},
		Examples: []string{
			"gsbwifi-alive settings show",
			"gsbwifi-alive settings show --json",
			"gsbwifi-alive settings show --defaults",
			"gsbwifi-alive config show --config /özel/config.yaml",
		},
	},
	"config init": {
		Summary: "config.yaml şablonunu config dizinine oluştur",
		Flags: []flagHelp{
			{Name: "force", Description: "Var olan config.yaml üzerine yaz"},
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{
			"gsbwifi-alive settings init",
			"gsbwifi-alive settings init --force",
		},
	},
	"config path": {
		Summary: "config.yaml, .env ve config dizini yollarını göster",
		Flags: []flagHelp{
			{Name: "config", Value: "dosya", Description: "config.yaml yolu (veya GSBWIFI_CONFIG)"},
		},
		Examples: []string{"gsbwifi-alive settings path"},
	},
}

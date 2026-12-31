package cli

import (
	"fmt"
	"io"
	"strings"
)

// flagHelp describes one command flag for the help screen. Flags are rendered
// with a double dash even though the flag package accepts a single dash.
type flagHelp struct {
	Name        string
	Value       string
	Description string
}

// commandHelp is the single help table for every command. Keeping summary,
// flags, and examples here makes `gsbwifi-alive help <komut>` and
// `gsbwifi-alive <komut> --help` print exactly the same text.
type commandHelp struct {
	Summary  string
	Flags    []flagHelp
	Examples []string
}

// printCommandHelp writes the shared help text for name. It reports whether the
// command exists.
func printCommandHelp(w io.Writer, name string) bool {
	help, ok := commandHelps[name]
	if !ok {
		return false
	}
	fmt.Fprintf(w, "gsbwifi-alive %s - %s\n\n", name, help.Summary)
	fmt.Fprintln(w, "kullanım:")
	fmt.Fprintf(w, "  gsbwifi-alive %s [seçenekler]\n", name)
	if len(help.Flags) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "seçenekler:")
		for _, f := range help.Flags {
			left := "--" + f.Name
			if f.Value != "" {
				left += " <" + f.Value + ">"
			}
			fmt.Fprintf(w, "  %-24s %s\n", left, f.Description)
		}
	}
	if len(help.Examples) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "örnekler:")
		for _, example := range help.Examples {
			fmt.Fprintf(w, "  %s\n", example)
		}
	}
	return true
}

// cmdHelp prints either the command list or one command's help.
func cmdHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return exitOK
	}
	topic := args[0]
	if topic == "doctor" {
		topic = "check"
	}
	if topic == "settings" || topic == "config" {
		printConfigUsage(stdout)
		return exitOK
	}
	if !printCommandHelp(stdout, topic) {
		fmt.Fprintf(stderr, "bilinmeyen komut: %s\nTüm komutlar için: gsbwifi-alive help\n", args[0])
		return exitError
	}
	return exitOK
}

// suggestCommand returns a near match for an unknown command, or "".
func suggestCommand(input string) string {
	commands := []string{
		"run", "stop", "once", "status", "logout", "check", "doctor", "quota", "paths", "open",
		"logs", "config", "settings", "update", "self-test", "version", "help",
	}
	lower := strings.ToLower(strings.TrimSpace(input))
	if len(lower) < 2 {
		return ""
	}
	for _, command := range commands {
		if len(lower) >= 3 && strings.HasPrefix(command, lower) {
			return command
		}
	}
	best := ""
	bestDist := 3
	for _, command := range commands {
		d := editDistance(lower, command)
		if d < bestDist {
			bestDist = d
			best = command
		}
	}
	return best
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	n, m := len(ra), len(rb)
	d := make([][]int, n+1)
	for i := range d {
		d[i] = make([]int, m+1)
		d[i][0] = i
	}
	for j := 0; j <= m; j++ {
		d[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			v := min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				v = min(v, d[i-2][j-2]+1)
			}
			d[i][j] = v
		}
	}
	return d[n][m]
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `gsbwifi-alive %s - GSBWIFI captive portal oturum koruyucu

Kullanım:
  gsbwifi-alive <komut> [seçenekler]

Komutlar:
  run        Pencere açık kaldığı sürece oturumu koru (ön planda çalışır)
  stop       Çalışan run oturumunu durdur
  once       Tek kontrol yap ve çık
  status     Son durumu göster (--json: wifiSentinel/NerveDispatch sözleşmesi)
  logout     İnternet oturumunu portaldan sonlandır
  check      Canlı teşhis (--test-login, --test-logout, --json)
  quota      Portal kota bilgilerini göster (--json)
  paths      Platform standardı yolları göster (--json)
  open       config, logs veya state dizinini dosya yöneticisinde aç
  logs       Son logları göster; inspect ile teşhis; --export ile anonim destek paketi üret
  config     Kimlik bilgisi ve ayarları yönet (set, show, init, keys, path)
  settings   config için kısa kullanıcı komutu; argümansız show
  version    Sürümü yazdır (--json, --check)
  update     Yeni sürüm var mı kontrol et (--apply: SHA-256 doğrulayıp şimdi kur)
  self-test  Programın kendi çevrimdışı denetimi (--json)
  help       Bu metni göster; help <komut> ile komut yardımı

Seçenekler (ilgili komutlarda):
  --config <dosya>      config.yaml yolu (veya GSBWIFI_CONFIG)
  --log-level <seviye>  debug | info | warn | error (run/once/check/logout)
  --verbose, -v         Konsola da tam log bas (--log-level debug bunu açar)
  --json                Makine okunabilir JSON çıktı (status, check, paths, once, quota, update, version, ...)
  logs --tail N         Son N log satırını göster (varsayılan 20)
  logs inspect          Log teşhisi: problem lokalizasyonu + sık hata + öneri
  logs inspect --file   Arkadaştan gelen log dosyasını analiz et
  logs inspect --json   Makine okunur log analizi
  logs inspect filters  --component, --phase, --error-code, --level, --recent
  logs --export         Anonim destek paketi (.zip) üret
  logs --redact-level   standard | strict
  logs --out <dosya>    Export çıktı yolu
  logs --yes            Export onay sorusunu atla

Eski Python bayrakları (alias): --daemon/-d, --once/-o, --status/-s,
--logout/-l, --config/-c, --version/-V

Örnekler:
  gsbwifi-alive settings set            # TC/şifreyi sorar ve kaydeder
  gsbwifi-alive settings                # ayar durumunu gösterir (maskeli)
  gsbwifi-alive once
  gsbwifi-alive run --config ~/.config/gsbwifi-alive/config.yaml
  gsbwifi-alive status --json
  gsbwifi-alive check --test-login
  gsbwifi-alive logs inspect --file gsbwifi-alive.log
  gsbwifi-alive logs inspect --error-code invalid_credentials
  gsbwifi-alive logs inspect --component run --phase login
  gsbwifi-alive logs --export --redact-level standard

Kimlik bilgileri yalnızca config_dir/.env dosyasından veya GSBWIFI_*
ortam değişkenlerinden okunur; çalışma dizinindeki .env yok sayılır.
`, version)
}

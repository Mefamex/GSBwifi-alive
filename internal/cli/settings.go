package cli

import (
	"fmt"
	"io"
)

func cmdConfig(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return cmdConfigShow(nil, stdout, stderr)
	}
	switch args[0] {
	case "set":
		return cmdConfigSetCredentials(args[1:], stdout, stderr)
	case "init":
		return cmdConfigInit(args[1:], stdout, stderr)
	case "show":
		return cmdConfigShow(args[1:], stdout, stderr)
	case "path":
		return cmdConfigPath(args[1:], stdout, stderr)
	case "keys":
		return cmdConfigKeys(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		printConfigUsage(stdout)
		return exitOK
	default:
		fmt.Fprintf(stderr, "bilinmeyen config alt komutu: %s\n\n", args[0])
		printConfigUsage(stderr)
		return exitError
	}
}

func printConfigUsage(w io.Writer) {
	fmt.Fprintln(w, `Kullanım:
  gsbwifi-alive settings <alt-komut> [seçenekler]
  gsbwifi-alive config <alt-komut> [seçenekler]     # uyumluluk takma adı

Alt komutlar:
  init   config.yaml şablonunu config dizinine oluşturur (düzenlenebilir)
  set    TC/şifreyi .env'e veya <anahtar> <değer> ayarını config.yaml'a yazar
  show   Yapılandırma durumunu gösterir (--json, --defaults; sırlar maskelenir)
  keys   config.yaml içinde düzenlenebilir ayar anahtarlarını listeler
  path   config.yaml, .env ve config dizini yollarını gösterir
  help   Bu metni gösterir

Hızlı senaryolar:
  gsbwifi-alive settings                 # ayarları gör
  gsbwifi-alive settings show --json     # JSON olarak gör (sırlar maskeli)
  gsbwifi-alive settings keys            # düzenlenebilir anahtarları listele
  gsbwifi-alive settings set             # TC/şifreyi sorar ve kaydeder
  gsbwifi-alive settings set check_interval 30
  gsbwifi-alive settings set log_level=debug
  printf 'sifre\n' | gsbwifi-alive settings set --tc <11-haneli-tc> --password-stdin
  gsbwifi-alive settings set --tc <11-haneli-tc> --password-stdin --harden-acl
  printf 'tc\nsifre\n' | gsbwifi-alive settings set --tc-stdin --password-stdin
  gsbwifi-alive settings set --tc <11-haneli-tc> --password 'sifre'
  gsbwifi-alive settings init            # config.yaml oluştur
  gsbwifi-alive settings init --force    # mevcut config.yaml üzerine yaz
  gsbwifi-alive settings show
  gsbwifi-alive settings path
  gsbwifi-alive settings set --config /özel/yol/config.yaml

Daha sonra:
  gsbwifi-alive once
  gsbwifi-alive run
  gsbwifi-alive check --test-login
  gsbwifi-alive logs

Kimlik önceliği:
  GSBWIFI_TC_KIMLIK / GSBWIFI_SIFRE ortam değişkenleri
  config_dir/.env
  config.yaml sadece kimlik dışı ayarlar içindir

Not:
  Kimlik bilgileri yalnızca config dizinindeki .env dosyasına yazılır.
  Çalışma dizinindeki .env asla okunmaz/yazılmaz.
  Diğer ayarlar (check_interval, log_level, target_ssid, portal...) config.yaml içindedir.`)
}

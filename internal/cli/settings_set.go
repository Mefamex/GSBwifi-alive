package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
)

func cmdConfigSetCredentials(args []string, stdout, stderr io.Writer) int {
	return setCredentials(args, os.Stdin, stdout, stderr)
}

func setCredentials(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	return setCredentialsHint(args, stdin, stdout, stderr, true)
}

// hardenPrivateFileFn is overridden in tests to avoid invoking OS ACL tools.
var hardenPrivateFileFn = fsutil.HardenPrivateFileACL

// setCredentialsHint is setCredentials; nextHint=false leaves out the
// "next step" line when the caller keeps running afterwards.
func setCredentialsHint(args []string, stdin *os.File, stdout, stderr io.Writer, nextHint bool) int {
	fs := newFlagSet("settings set", stderr)
	configPath := addConfigFlag(fs)
	tc := fs.String("tc", "", "T.C. Kimlik No (11 hane)")
	tcStdin := fs.Bool("tc-stdin", false, "TC'yi stdin'den oku (süreç listesinde görünmez; --password-stdin ile ilk satır)")
	passwordStdin := fs.Bool("password-stdin", false, "şifreyi stdin'den tek satır olarak oku")
	password := fs.String("password", "", "GSBWIFI şifresi (komut geçmişine düşebilir; --password-stdin tercih edin)")
	hardenACL := fs.Bool("harden-acl", false, ".env dosya izinlerini kullanıcıya kısıtla (Windows'ta icacls, POSIX'te 0600)")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}

	if *tcStdin && strings.TrimSpace(*tc) != "" {
		fmt.Fprintln(stderr, "--tc ve --tc-stdin birlikte kullanılamaz")
		return exitError
	}

	if fs.NArg() > 0 && strings.TrimSpace(*tc) == "" && *password == "" && !*tcStdin && !*passwordStdin {
		pos := fs.Args()
		if len(pos) == 1 {
			k, v, ok := strings.Cut(pos[0], "=")
			if !ok {
				fmt.Fprintf(stderr, "eksik değer: gsbwifi-alive settings set %s <değer>\nAnahtarlar için: gsbwifi-alive settings keys\n", pos[0])
				return exitError
			}
			return cmdConfigSetKey(*configPath, k, v, stdout, stderr)
		}
		if len(pos) == 2 {
			return cmdConfigSetKey(*configPath, pos[0], pos[1], stdout, stderr)
		}
		fmt.Fprintln(stderr, "kullanım: gsbwifi-alive settings set <anahtar> <değer> | <anahtar>=<değer>")
		return exitError
	}

	paths, err := resolvePaths(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	if !*hardenACL {
		warnWindowsConfigACL(stderr, paths)
	}

	existing := map[string]string{}
	if data, readErr := os.ReadFile(paths.EnvFile); readErr == nil {
		existing = config.ParseDotEnv(string(data))
	} else if !errors.Is(readErr, os.ErrNotExist) {
		fmt.Fprintf(stderr, ".env okunamadı: %v\n", readErr)
		return exitError
	}

	tcValue := strings.TrimSpace(*tc)
	passValue := *password
	interactive := tcValue == "" && passValue == "" && !*tcStdin && !*passwordStdin

	// One reader for both lines: a second one would miss what the first buffered.
	input := bufio.NewReader(stdin)
	// Windows PowerShell can put a UTF-8 BOM in front of piped text.
	if *tcStdin || *passwordStdin {
		if bom, _ := input.Peek(3); string(bom) == "\uFEFF" {
			_, _ = input.Discard(3)
		}
	}
	readLine := func() (string, bool) {
		line, readErr := input.ReadString('\n')
		if readErr != nil && line == "" {
			fmt.Fprintf(stderr, "stdin okunamadı: %v\n", readErr)
			return "", false
		}
		return strings.TrimRight(line, "\r\n"), true
	}
	if *tcStdin {
		line, ok := readLine()
		if !ok {
			return exitError
		}
		if tcValue = strings.TrimSpace(line); tcValue == "" {
			fmt.Fprintln(stderr, "--tc-stdin: TC satırı boş")
			return exitError
		}
	}
	if *passwordStdin {
		line, ok := readLine()
		if !ok {
			return exitError
		}
		passValue = line
	}

	if interactive {
		if !stdinIsTerminal() {
			fmt.Fprintln(stderr, "kimlik bilgileri eksik: bu komutu bir terminalde çalıştırın ya da --tc-stdin ve --password-stdin kullanın")
			return exitError
		}
		prompt := newPrompter(stdin, stdout)
		if tcValue == "" {
			value, promptErr := prompt.line("T.C. Kimlik No: ")
			if promptErr != nil {
				fmt.Fprintf(stderr, "TC Kimlik No okunamadı: %v\n", promptErr)
				return exitError
			}
			tcValue = strings.TrimSpace(value)
		}
		if passValue == "" {
			value, promptErr := prompt.secretConfirmed("GSB WiFi şifresi: ", "Şifre (tekrar): ")
			if promptErr != nil {
				fmt.Fprintf(stderr, "şifre okunamadı: %v\n", promptErr)
				return exitError
			}
			passValue = value
		}
	}

	if tcValue == "" {
		tcValue = existing["GSBWIFI_TC_KIMLIK"]
	}
	if passValue == "" && !*passwordStdin {
		passValue = existing["GSBWIFI_SIFRE"]
	}

	if strings.TrimSpace(tcValue) == "" || strings.TrimSpace(passValue) == "" {
		fmt.Fprintln(stderr, "hem TC Kimlik No hem şifre gerekli, ayarlamak için: gsbwifi-alive settings set")
		return exitError
	}
	if !logx.ValidTC(tcValue) {
		fmt.Fprintln(stderr, "geçersiz TC Kimlik No (11 hane ve checksum doğrulanmalı)")
		return exitError
	}
	if config.IsPlaceholderSecret(passValue) || len(strings.TrimSpace(passValue)) < 1 {
		fmt.Fprintln(stderr, "şifre boş veya placeholder olamaz")
		return exitError
	}

	if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
		fmt.Fprintf(stderr, "config dizini oluşturulamadı: %v\n", err)
		return exitError
	}

	updates := map[string]string{
		"GSBWIFI_TC_KIMLIK": tcValue,
		"GSBWIFI_SIFRE":     passValue,
	}
	var original string
	if b, err := os.ReadFile(paths.EnvFile); err == nil {
		original = string(b)
	}
	content := config.UpsertDotEnv(original, updates)
	if err := fsutil.WriteFileAtomic(paths.EnvFile, []byte(content), 0o600); err != nil {
		fmt.Fprintf(stderr, ".env yazılamadı: %v\n", err)
		return exitError
	}
	if *hardenACL {
		if err := hardenPrivateFileFn(paths.EnvFile); err != nil {
			fmt.Fprintf(stderr, "uyarı: .env izinleri kısıtlanamadı: %v\n", err)
		} else {
			fmt.Fprintf(stdout, "izinler kısıtlandı: %s\n", paths.EnvFile)
		}
	}

	fmt.Fprintf(stdout, "kaydedildi: %s\n", paths.EnvFile)
	fmt.Fprintf(stdout, "tc_kimlik: %s\n", maskedCredential(tcValue))
	fmt.Fprintln(stdout, "şifre: *** (ayarlı)")
	if nextHint {
		fmt.Fprintln(stdout, "sonraki adım: gsbwifi-alive once")
	}
	return exitOK
}

package cli

import (
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"strings"
)

// version is set by Main from the command entrypoint release metadata.
var version string

// startArgs are the arguments of this process. An update restarts the program
// with the same ones, so a double-click window stays a double-click window.
var startArgs []string

// Exit codes shared by the CLI and documented in README.
const (
	exitOK         = 0
	exitError      = 1
	exitLoginFail  = 2
	exitDisconnect = 3
	exitNotRunning = 6 // `stop` found nothing to stop; same code as wifisentinel
)

func Main(appVersion string, args []string, stdout, stderr io.Writer) int {
	version = resolveVersion(appVersion, debug.ReadBuildInfo)
	startArgs = args
	code := run(args, stdout, stderr)
	maybePauseBeforeExit(args, code)
	return code
}

func run(args []string, stdout, stderr io.Writer) int {
	verboseLogging = false
	args = extractVerbose(args)
	if len(args) == 0 {
		if isInteractiveTerminal() {
			return guardUpdate("", func() int { return cmdInteractiveLaunch(stdout, stderr) }, stdout, stderr)
		}
		// No args + no terminal (piped/CI/desktop without TTY): the protection
		// loop needs a real terminal; point the user at the launchers.
		fmt.Fprintln(stderr, "Bu program bir terminalde çalışmalı; çift tıklamak için paketteki gsbwifi-alive-launcher.sh / .command / .cmd dosyasını kullanın.")
		return exitError
	}

	switch args[0] {
	case "help", "-h", "--help":
		return cmdHelp(args[1:], stdout, stderr)
	case "version", "--version", "-V":
		return cmdVersion(args[1:], stdout, stderr)
	}

	if strings.HasPrefix(args[0], "-") {
		return runLegacy(args, stdout, stderr)
	}

	switch args[0] {
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "stop":
		return cmdStop(args[1:], stdout, stderr)
	case "once":
		return cmdOnce(args[1:], stdout, stderr)
	case "status":
		return cmdStatus(args[1:], stdout, stderr)
	case "logout":
		return cmdLogout(args[1:], stdout, stderr)
	case "check", "doctor":
		return cmdCheck(args[1:], stdout, stderr)
	case "update":
		return cmdUpdate(args[1:], stdout, stderr)
	case "self-test":
		return cmdSelfTest(args[1:], stdout, stderr)
	case "quota":
		return cmdQuota(args[1:], stdout, stderr)
	case "paths":
		return cmdPaths(args[1:], stdout, stderr)
	case "open":
		return cmdOpen(args[1:], stdout, stderr)
	case "logs":
		return cmdLogs(args[1:], stdout, stderr)
	case "config", "settings":
		if args[0] == "settings" && len(args[1:]) == 0 {
			return cmdConfig([]string{"show"}, stdout, stderr)
		}
		return cmdConfig(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "bilinmeyen komut: %s\n", args[0])
		if suggestion := suggestCommand(args[0]); suggestion != "" {
			fmt.Fprintf(stderr, "Belki şunu demek istediniz: %s\n", suggestion)
		}
		fmt.Fprintln(stderr, "Tüm komutlar için: gsbwifi-alive help")
		return exitError
	}
}

func runLegacy(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gsbwifi-alive", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { printUsage(stderr) }

	var daemonFlag, onceFlag, statusFlag, logoutFlag, versionFlag bool
	var configPath string
	fs.BoolVar(&daemonFlag, "daemon", false, "run ile aynı (eski kısayol, ön planda çalışır)")
	fs.BoolVar(&daemonFlag, "d", false, "run ile aynı (eski kısayol, ön planda çalışır)")
	fs.BoolVar(&onceFlag, "once", false, "tek kontrol yap")
	fs.BoolVar(&onceFlag, "o", false, "tek kontrol yap")
	fs.BoolVar(&statusFlag, "status", false, "durumu göster")
	fs.BoolVar(&statusFlag, "s", false, "durumu göster")
	fs.BoolVar(&logoutFlag, "logout", false, "oturumu kapat")
	fs.BoolVar(&logoutFlag, "l", false, "oturumu kapat")
	fs.BoolVar(&versionFlag, "version", false, "sürümü yazdır")
	fs.BoolVar(&versionFlag, "V", false, "sürümü yazdır")
	fs.StringVar(&configPath, "config", "", "config.yaml yolu")
	fs.StringVar(&configPath, "c", "", "config.yaml yolu")

	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	if versionFlag {
		printVersion(stdout)
		return exitOK
	}
	if fs.NArg() > 0 {
		// Legacy flags take no positional arguments. Silently ignoring them
		// would turn "--config x status" into a full once/login cycle.
		rest := fs.Args()
		fmt.Fprintf(stderr, "beklenmeyen argüman: %s\n", strings.Join(rest, " "))
		if configPath != "" {
			fmt.Fprintf(stderr, "--config komuttan sonra verilmeli, örnek: gsbwifi-alive %s --config %s\n", strings.Join(rest, " "), configPath)
		}
		fmt.Fprintln(stderr, "Tüm komutlar için: gsbwifi-alive help")
		return exitError
	}

	subArgs := []string{}
	if configPath != "" {
		subArgs = append(subArgs, "--config", configPath)
	}
	switch {
	case statusFlag:
		return cmdStatus(subArgs, stdout, stderr)
	case logoutFlag:
		return cmdLogout(subArgs, stdout, stderr)
	case daemonFlag:
		return cmdRun(subArgs, stdout, stderr)
	case onceFlag:
		return cmdOnce(subArgs, stdout, stderr)
	default:
		// The Python client defaulted to a single check.
		return cmdOnce(subArgs, stdout, stderr)
	}
}

// extractVerbose removes -v/--verbose from args and enables console logging.
func extractVerbose(args []string) []string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "-v" || arg == "--verbose" {
			verboseLogging = true
			continue
		}
		out = append(out, arg)
	}
	return out
}

// resolveVersion returns the release version injected with -ldflags. Builds
// without it (go install module@vX, go run) fall back to the module version
// recorded by the Go toolchain, and finally to "dev".
func resolveVersion(injected string, buildInfo func() (*debug.BuildInfo, bool)) string {
	if injected != "" && injected != "dev" {
		return injected
	}
	if info, ok := buildInfo(); ok && info != nil {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}

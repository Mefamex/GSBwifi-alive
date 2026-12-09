# TODO - gsbwifi-alive

> **Context Anchor:**
> `gsbwifi-alive` provides a secure cross-platform GSBWIFI captive-portal keep-alive CLI. The current milestone (after v0.1.2) is finishing the feedback backlog, quota + End Session, and the next release with Mefamex. Remaining live checks require real GSBWIFI credentials/network or external NerveDispatch/wifiSentinel installations.

---

## 1. Developer Quick Inbox

*Empty.*

---

## 2. Active Sprint

- [ ] **Quota + End Session (uncommitted, main checkout):** Approved by Mefamex on 2026-12-09 (see `docs/ASK.md` D-11..D-13). Implemented by an OpenCode session directly in the main checkout on top of the old `9d1d438` base; not committed. Before committing:
  - rebase onto `origin/main` (it conflicts with G-4, the M-7 split of `portal.go` and the M-12 split of `usage.go`);
  - split `internal/portal/quota.go` (421 lines) and `internal/portal/end_session.go` (287 lines), otherwise `TestProductionFilesStayUnderLineLimit` fails;
  - the session stopped at 22:10 while applying "Minor" review hardening; re-run `gofmt`, vet (linux/windows/darwin), `go test -race`, `staticcheck`;
  - update `docs/STRUCTURE.md`, `README*`, `plugin.yaml`, `CHANGELOG.md` with the final shape.
- [ ] **Live test with Mefamex (together, not alone):** `check` baseline, `check --test-login`, `quota`, `quota --json`, `status`, `logout` (End Session), real internet + portal root check after logout, `check --test-login --test-logout`, 5-minute quota refresh while `run` is open, last-known quota restored after restart.
- [ ] **Confirm the `generate_204` finding live:** on 2026-12-09 the portal answered 204 on `connectivitycheck.gstatic.com/generate_204` while the internet session was ended. If confirmed, `CheckInternet` (204 = connected) can report `connected` while logged out; pick a test URL or a portal-root check that the portal does not whitelist.
- [ ] **Release:** after the items above, with Mefamex at the end of the day (tag, notes from `CHANGELOG.md` Unreleased, `plugin.yaml` version).

---

## 3. High Priority

- [ ] **Docs for today's features:** `README.md`, `README.tr.md` and `docs/LOGGING.md` do not yet describe the `update` command, `update_check`, and the `login_failed` / `unrecognized_login_response` code. Do it together with the quota commit (the main checkout has uncommitted edits in these files).
- [ ] **Launchers call `run` explicitly (decision open, `docs/ASK.md` Q-1):** proposed change is only in `launchers/*` (`.sh`, `.command`, `.cmd` add `run`; `.desktop` keeps `Terminal=true`); app code unchanged.
- [ ] **External integration:** Run NerveDispatch plugin load/action and wifiSentinel `portal_helper_status_cmd="gsbwifi-alive status --json"` checks when installed.
- [ ] **OS verification:** Run double-click launchers on Windows, macOS, and Linux desktop; verify unsigned-app guidance.
- [ ] **Machine leftovers (deferred, "sonra tekrar bakarız"):** the older Python implementation (`python-GSBwifi-alive`, own `.venv`, `.env`, `config.ini`) is still on disk; it does not honor `run.lock`, so never run it together with this app. Decide later whether to remove it.

---

## 4. Backlog

- [ ] **Windows ACL:** Optionally apply `icacls` `/inheritance:r /grant:r "%USERNAME%:R,W"` automatically for `.env` when requested.
- [ ] **Signed releases:** Add code signing/notarization when certificates are available.

---

## 5. Rejected / Out of Scope

- ~~**CAPTCHA automation:**~~ Never auto-solve CAPTCHA/OTP; report `captcha_required`.
- ~~**Wi-Fi control:**~~ No adapter toggles, network priority, SSID switching, or failover; `wifiSentinel` owns those.

---

## Remaining Orta / Düşük maddeler - geri bildirim raporu (2026-12-09)

Kritik ve Yüksek maddeler 2026-12-09 sabahı uygulandı. `[x]` olanlar 2026-12-09 akşamı bitti (ayrıntı ve commit'ler `docs/TODO.DONE.md`); `partial` notları kısmen yapılan işi belirtir. Kalan iş sırası: M-11, şablon maddeleri (T-*), N-*, H-*.

### Orta

- [x] **G-4** `Secret` tipi tanımlı ama kimlik bilgileri düz `string`; `Credentials.TCKimlik`, `Credentials.Sifre` `logx.Secret`, tek `Reveal()` login çağrısı, `LogValue=***`, sızıntı testi.
- [x] **M-5** `.env` iki ayrı ayrıştırıcıyla okunuyor; `internal/config/dotenv.go`, `ParseDotEnv`, `UpsertDotEnv`, round-trip testleri; `internal/cli/dotenv.go` silinmesi.
- [x] **M-6** `logx/analyze.go` 536 satır; öneri metinleri kodun içinde; `parse`, `findings`, `recommend`, `render`, `sanitize`, `analyze` bölünmesi.
- [ ] **N-1** `config` / `settings` iki komut; bayrak takma adlarının küçültülmesi; V-4 kalan alias temizliği. **partial**
- [ ] **N-2** `internal/plugin` adı içeriği anlatmıyor; `internal/state` veya gerekçe. **partial**
- [ ] **P-2** planlanan `daemon/state.go` + `Secret` kullanımı; `state.go` var, `Secret` G-4'e bağlı. **partial**
- [ ] **P-3** iki yayın yolu; GoReleaser tek yol, başlatıcılar `files:`, `scripts/build.sh`, `make dist`, snapshot/release workflow; `README` yayın adımları. **partial**
- [ ] **T-3** eksik `docs/`: `docs/ASKED/_TEMPLATE.md`, `docs/NOTES.local.example.md`, `docs/features/README.md`, `docs/features/_TEMPLATE.md`, feature dosyaları; `docs/ASK.md` kısmi. **partial**
- [ ] **T-4** `docs/TODO.md` şablon kural bloğu + bölüm yapısını tamamlama. *(Bu liste yalnızca kalan maddeleri ekler.)*
- [ ] **T-6** `docs/NOTES.md` felsefe/kural blokları + numaralı bölümler.
- [ ] **T-7** `docs/STRUCTURE.md` anti-rot kuralı; elle tutulan liste yerine generated/checked map; mevcut referans drift.
- [ ] **T-8** `CHANGELOG.md` şablon başlık + kayıt + kural bloğu.
- [ ] **T-9** `.githooks/pre-push`, pre-commit güncellemeleri; hooks kurulumu; gitleaks fallback; `*.local` engeli; docs hook notu. **partial**
- [ ] **X-6** sürüm sayısı altı yerde; `internal/cli.app.version` sil; version `cmd` + ldflags; portal `UserAgent`; `plugin.yaml` yayın sürümü; `git describe`. **partial** 2026-12-09: tek kaynak `main.version` (ldflags) + `debug.ReadBuildInfo` yedeği, GoReleaser `v` öneki, `plugin.yaml` = CHANGELOG testi; kalan: `internal/cli` paket değişkeni `version` hâlâ var (silinmedi, `Main` dolduruyor).

### Düşük

- [ ] **W-5** (Bu repoda değil) wifiSentinel `ParseHelperStatus` alt dize yerine JSON `state` okuma; `docs/NOTES.md` not + `docs/TODO` backlog; ayrı wifiSentinel işi. **partial note/todo**
- [ ] **X-3** Windows `0600` gerçek ACL değil; X-3 tek satır + `icacls` + unit test; `docs` notu. **partial**
- [x] **M-7** `portal.go` birden çok sorumluluk; `check`, `login`, `logout`, `errors`, `reason` ayrımı; `ReasonOf` tablosu.
- [x] **M-8** `logx/export.go` üç sorumluluk; `redact`, `export`, `zip` ayrımı.
- [x] **M-9** `config/config.go` yükleme ve doğrulama bir arada; `config`, `file`, `validate` ayrımı.
- [ ] **M-10** Ölü ve tekrarlı kod; unused `version`, `loadValidConfig`, `openLogger`, `portalHost`, `pause` kopyaları, terminal tespiti tek dosya. **partial** 2026-12-09: `loadValidConfig` silindi, `openLogger`/`portalHost` artık yok, staticcheck temiz; kalan: terminal tespiti hâlâ `prompt.go` + `interactive.go` arasında bölünmüş.
- [ ] **M-11** `internal/cli` düz dosya listesi; `cmd_*`, `settings_*`, `runtime`, `terminal`, `prompt`, `output`, `usage` gruplama; `utils.go`, `portal.go`, `logging_flags.go` taşıma.
- [x] **M-12** `cmd/gsbwifi-alive/modular_test.go` kapsamı dar; hiçbir üretim `.go` dosyası 250 satırı geçmez + bilinçli ihlal testi. **partial**
- [ ] **N-5** Küçük adlandırma tutarsızlıkları; commit scope listesi; `file_rename_*` -> `fsutil` referansları; `GSBwifi-alive` H1. **partial**
- [ ] **N-6** Türkçe ortam değişkeni adları; `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE` uyumluluk gerekçesi `docs/NOTES.md`. **partial**
- [ ] **T-5** `docs/TODO.DONE.md` kayıt kuralları + katalog kalıpları.
- [ ] **T-10** `.gitignore`, `.gitattributes`; `*.local`, `*.local.*`, `!*.example.*`, `[Project Name]`, eksikler. **partial**
- [ ] **T-11** `<!-- Template: https://github.com/Mefamex/mfmx-project-conventions ... -->` bağlantı yorumu. **partial**
- [ ] **T-12** `Makefile` var; kalan: argümansız `help`, `.DEFAULT_GOAL := help`, `lint` yalnızca kontrol + `fmt` ayrı, `install` `docs/NOTES.local.md`, `remove` `clean` + hooks unset. **partial**
- [ ] **T-13** Belge bütünlük kontrolü; README link check kısmi; `docs/STRUCTURE`, `docs/features`, `docs/ASKED`, broken links, long dash, template link checks. **partial**
- [x] **P-4** CI'a `staticcheck ./...`; `honnef.co/go/tools/cmd/staticcheck@latest`; kalan lokal bulgu M-10 `loadValidConfig`. **partial**
- [ ] **H-1** Public repo hijyeni; `git log -p origin/main..HEAD` taraması `/mnt/|/home/|C:\Users`, `gitleaks`; push yok. **partial**
- [ ] **H-2** `plan.md`, `docs/archive/plan-2026-12-08.md`, not + link güncelleme; root sadeleştirme. **partial**
- [ ] **H-3** `docs/NOTES.md`: `v0.1.0` lightweight; sonraki tag `git tag -a`; etiket değiştirme yok.

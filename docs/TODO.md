# TODO - gsbwifi-alive

> **Context Anchor:**
> `gsbwifi-alive` provides a secure cross-platform GSBWIFI captive-portal keep-alive CLI. The current milestone (after v0.1.2) is finishing the feedback backlog, quota + End Session, and the next release with Mefamex. Remaining live checks require real GSBWIFI credentials/network or external NerveDispatch/wifiSentinel installations.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## Agent and Developer Rules

- **Sequential Execution:** Follow the Active Sprint top-to-bottom; do not branch off into out-of-scope side quests.
- **No Guessing:** Never code on unverified assumptions; route open decisions to `ASK.md` or constraints to `NOTES.md`.
- **Private Notes:** If `docs/NOTES.local.md` exists, read it by full path at session startup (search tools hide gitignored files). When working on a feature, also read `docs/features/<feature>.local.md` by full path if present. Never copy or summarize their contents into tracked files, commits, PRs, or CHANGELOG.
- **Red Lines:** Never run `sudo`, destructive `rm`, or unrequested refactors. `git push` to `main` was approved by Mefamex for this project's backlog (`docs/ASK.md` D-18); tags and releases only together with Mefamex. Use `make clean` for cleanup.
- **Archiving Rule:** Remove finished items from `TODO.md` and prepend them to [`docs/TODO.DONE.md`](./TODO.DONE.md) with timestamp and verification summary. Once `TODO.DONE.md` exceeds 15 items, move the oldest entries to `docs/archive/todo.done/YYYY-MM.md` (agents do not read `docs/archive/` on startup; use `grep` only when needed).
- **Verification Rule:** No task is done without running a repeatable `build`, `test`, or `lint` command (exit code 0). In team/PR workflows, **CI is the authoritative proof**; record only the command + short result (not raw log dumps) in `TODO.DONE.md`.
- **Process Inbox First:** If "Developer Quick Inbox" is non-empty at session startup, triage every item before starting other work:
  1. Estimate Urgency and Importance if left blank; if uncertain, open a question in `ASK.md` and leave the item pending.
  2. Move the item to the right section:
     - High Urgency + High Importance → Active Sprint
     - High Urgency + Medium/Low Importance → Bottom of Active Sprint (quick win)
     - High Importance + Medium/Low Urgency → High Priority
     - Both Medium → Backlog
     - One Low, other at most Medium → Future Roadmap (or ask developer before Rejected)
     - Not a task → decision question to `ASK.md`, learned constraint/note to `NOTES.md` (or `docs/features/<feature>.md` if single-feature), private note to `docs/NOTES.local.md` (or `docs/features/<feature>.local.md`)
  3. Delete the triaged item from the Inbox. This section stays **empty** normally.

---

## 1. Developer Quick Inbox

*Empty.*

---

## 2. Active Sprint

- [ ] **Live test with Mefamex (together, not alone):** `check` baseline, `check --test-login`, `quota`, `quota --json`, `status`, `logout` (End Session), real internet + portal root check after logout, `check --test-login --test-logout`, random 15-30 minute quota refresh while `run` is open (also check whether the web-session cookie can be reused instead of a new login each time), last-known quota restored after restart.
  - **Risk to check first:** `EndSession` opens `/index.html` with a fresh cookie jar and does not log in. If the portal ties the active session to the browser's `JSESSIONID` (not to the IP/MAC), `logout` will report "no session" and do nothing; then it must log in first (as `quota` does) before pressing End Session.
  - Also check whether the extra web-session login done by `quota` affects the running internet session.
- [ ] **Connectivity check uses more than one page (Mefamex 2026-12-11: "sadece google'a bakıp internet gelmiyorsa yok demek yanlis olabilir"):** in the live test compare `generate_204` with other pages (another plain-HTTP check URL, the portal root / session page) while logged in and logged out; then decide which combination says connected/logged out.
- [ ] **Confirm the `generate_204` finding live:** on 2026-12-09 the portal answered 204 on `connectivitycheck.gstatic.com/generate_204` while the internet session was ended. If confirmed, `CheckInternet` (204 = connected) can report `connected` while logged out; pick a test URL or a portal-root check that the portal does not whitelist.
- [ ] **Release:** after the items above, with Mefamex at the end of the day (tag, notes from `CHANGELOG.md` Unreleased, `plugin.yaml` version).

---

## 3. High Priority

- [ ] **External integration:** Run NerveDispatch plugin load/action and wifiSentinel `portal_helper_status_cmd="gsbwifi-alive status --json"` checks when installed.
- [ ] **OS verification:** Run double-click launchers on Windows, macOS, and Linux desktop; verify unsigned-app guidance.
- [ ] **Machine leftovers (deferred, "sonra tekrar bakarız"):** the older Python implementation (`python-GSBwifi-alive`, own `.venv`, `.env`, `config.ini`) is still on disk; it does not honor `run.lock`, so never run it together with this app. Decide later whether to remove it.

---

## 4. Backlog (Medium & Low Priority)

- [ ] **Windows ACL:** Optionally apply `icacls` `/inheritance:r /grant:r "%USERNAME%:R,W"` automatically for `.env` when requested.
- [ ] **Signed releases:** Add code signing/notarization when certificates are available.

---

## 5. Future Roadmap

*Empty.*

---

## 6. Rejected / Out of Scope

- ~~**CAPTCHA automation:**~~ Never auto-solve CAPTCHA/OTP; report `captcha_required`.
- ~~**Wi-Fi control:**~~ No adapter toggles, network priority, SSID switching, or failover; `wifiSentinel` owns those.

---

## 7. Remaining Orta / Düşük maddeler - geri bildirim raporu (2026-12-09)

Kritik ve Yüksek maddeler 2026-12-09 sabahı uygulandı. `[x]` olanlar 2026-12-09 akşamı bitti (ayrıntı ve commit'ler `docs/TODO.DONE.md`); `partial` notları kısmen yapılan işi belirtir. Kalan iş sırası: M-11, şablon maddeleri (T-*), N-*, H-*. Kaynak rapor (masaüstündeki geri bildirim dosyası) 2026-12-11 silindi; kalan her madde bu listede.

### Orta

- [x] **G-4** `Secret` tipi tanımlı ama kimlik bilgileri düz `string`; `Credentials.TCKimlik`, `Credentials.Sifre` `logx.Secret`, tek `Reveal()` login çağrısı, `LogValue=***`, sızıntı testi.
- [x] **M-5** `.env` iki ayrı ayrıştırıcıyla okunuyor; `internal/config/dotenv.go`, `ParseDotEnv`, `UpsertDotEnv`, round-trip testleri; `internal/cli/dotenv.go` silinmesi.
- [x] **M-6** `logx/analyze.go` 536 satır; öneri metinleri kodun içinde; `parse`, `findings`, `recommend`, `render`, `sanitize`, `analyze` bölünmesi.
- [ ] **N-1** `config` / `settings` iki komut; bayrak takma adlarının küçültülmesi; V-4 kalan alias temizliği. **partial** Bekliyor: V-4 gizli takma adları bir sürüm tutuyor; bir sonraki yayından sonra kaldırılacak.
- [x] **N-2** `internal/plugin` adı içeriği anlatmıyor; `internal/state` veya gerekçe. **partial**
- [x] **P-2** planlanan `daemon/state.go` + `Secret` kullanımı; `state.go` var, `Secret` G-4'e bağlı. **partial**
- [x] **P-3** iki yayın yolu; GoReleaser tek yol, başlatıcılar `files:`, `scripts/build.sh`, `make dist`, snapshot/release workflow; `README` yayın adımları. **partial**
- [x] **T-3** eksik `docs/`: `docs/ASKED/_TEMPLATE.md`, `docs/NOTES.local.example.md`, `docs/features/README.md`, `docs/features/_TEMPLATE.md`, feature dosyaları; `docs/ASK.md` kısmi. **partial**
- [x] **T-4** `docs/TODO.md` şablon kural bloğu + bölüm yapısını tamamlama. *(Bu liste yalnızca kalan maddeleri ekler.)*
- [x] **T-6** `docs/NOTES.md` felsefe/kural blokları + numaralı bölümler.
- [x] **T-7** `docs/STRUCTURE.md` anti-rot kuralı; elle tutulan liste yerine generated/checked map; mevcut referans drift.
- [x] **T-8** `CHANGELOG.md` şablon başlık + kayıt + kural bloğu.
- [x] **T-9** `.githooks/pre-push`, pre-commit güncellemeleri; hooks kurulumu; gitleaks fallback; `*.local` engeli; docs hook notu. **partial**
- [x] **X-6** sürüm sayısı altı yerde; `internal/cli.app.version` sil; version `cmd` + ldflags; portal `UserAgent`; `plugin.yaml` yayın sürümü; `git describe`. **partial** 2026-12-09: tek kaynak `main.version` (ldflags) + `debug.ReadBuildInfo` yedeği, GoReleaser `v` öneki, `plugin.yaml` = CHANGELOG testi; 2026-12-11 karar: `internal/cli` paket değişkeni `version` kalıyor; `Main` bir kez `resolveVersion` ile dolduruyor, tek kaynak hâlâ `main.version`. On'dan fazla fonksiyona parametre geçirmek gürültü katar, kazanç yok.

### Düşük

- [ ] **W-5** (Bu repoda değil) wifiSentinel `ParseHelperStatus` alt dize yerine JSON `state` okuma; `docs/NOTES.md` not + `docs/TODO` backlog; ayrı wifiSentinel işi. **partial note/todo**
- [x] **X-4** SSID ayrıştırma saf fonksiyon + testler ve konum izni notu yapıldı; kalan: README "Platform notları"na "`target_ssid` Türkçe karakter içeriyorsa Windows'ta (`netsh` OEM kod sayfası, CP857) eşleşmeyebilir; boş bırakın" notu (kod sayfası dönüşümü eklenmeyecek). **partial**
- [x] **X-3** Windows `0600` gerçek ACL değil; X-3 tek satır + `icacls` + unit test; `docs` notu. **partial**
- [x] **M-7** `portal.go` birden çok sorumluluk; `check`, `login`, `logout`, `errors`, `reason` ayrımı; `ReasonOf` tablosu.
- [x] **M-8** `logx/export.go` üç sorumluluk; `redact`, `export`, `zip` ayrımı.
- [x] **M-9** `config/config.go` yükleme ve doğrulama bir arada; `config`, `file`, `validate` ayrımı.
- [x] **M-10** Ölü ve tekrarlı kod; unused `version`, `loadValidConfig`, `openLogger`, `portalHost`, `pause` kopyaları, terminal tespiti tek dosya. **partial** 2026-12-09: `loadValidConfig` silindi, `openLogger`/`portalHost` artık yok, staticcheck temiz; kalan: terminal tespiti hâlâ `prompt.go` + `interactive.go` arasında bölünmüş.
- [x] **M-11** `internal/cli` düz dosya listesi; `cmd_*`, `settings_*`, `runtime`, `terminal`, `prompt`, `output`, `usage` gruplama; `utils.go`, `portal.go`, `logging_flags.go` taşıma.
- [x] **M-12** `cmd/gsbwifi-alive/modular_test.go` kapsamı dar; hiçbir üretim `.go` dosyası 250 satırı geçmez + bilinçli ihlal testi. **partial**
- [x] **N-5** Küçük adlandırma tutarsızlıkları; commit scope listesi; `file_rename_*` -> `fsutil` referansları; `GSBwifi-alive` H1. **partial**
- [x] **N-6** Türkçe ortam değişkeni adları; `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE` uyumluluk gerekçesi `docs/NOTES.md`. **partial**
- [x] **T-5** `docs/TODO.DONE.md` kayıt kuralları + katalog kalıpları.
- [x] **T-10** `.gitignore`, `.gitattributes`; `*.local`, `*.local.*`, `!*.example.*`, `[Project Name]`, eksikler. **partial**
- [x] **T-11** `<!-- Template: https://github.com/Mefamex/mfmx-project-conventions ... -->` bağlantı yorumu. **partial**
- [x] **T-12** `Makefile` var; kalan: argümansız `help`, `.DEFAULT_GOAL := help`, `lint` yalnızca kontrol + `fmt` ayrı, `install` `docs/NOTES.local.md`, `remove` `clean` + hooks unset. **partial**
- [x] **T-13** Belge bütünlük kontrolü; README link check kısmi; `docs/STRUCTURE`, `docs/features`, `docs/ASKED`, broken links, long dash, template link checks. **partial**
- [x] **P-4** CI'a `staticcheck ./...`; `honnef.co/go/tools/cmd/staticcheck@latest`; kalan lokal bulgu M-10 `loadValidConfig`. **partial**
- [x] **H-1** Public repo hijyeni; `git log -p origin/main..HEAD` taraması `/mnt/|/home/|C:\Users`, `gitleaks`; push yok. **partial**
- [x] **H-2** `plan.md`, `docs/archive/plan-2026-12-08.md`, not + link güncelleme; root sadeleştirme. **partial**
- [x] **H-3** `docs/NOTES.md`: `v0.1.0` lightweight; sonraki tag `git tag -a`; etiket değiştirme yok.

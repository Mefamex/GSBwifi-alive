# GSBwifi-alive

**[English](./README.md)** · **Türkçe**

|              |                                                                                 |
| ------------ | ------------------------------------------------------------------------------- |
| **Yazar**    | [Mefamex](https://github.com/Mefamex)                                           |
| **Web**      | [https://www.mefamex.com/](https://www.mefamex.com/)                            |
| **Lisans**   | MIT                                                                             |
| **Oluşturma** | 2026-12-08                                                                     |
| **Güncelleme** | 2026-12-31                                                                    |
| **Teknoloji** | Go 1.26, `go.yaml.in/yaml/v3`, `golang.org/x/term`, `CGO_ENABLED=0`            |
| **Platform** | Linux, macOS, Windows                                                           |
| **Durum**    | Aktif Geliştirme                                                                |

GSBWIFI captive portal otomatik giriş ve oturum canlı tutma. Bağlantı kontrol edilir, portala HTTPS ile giriş yapılır, oturum doğrulanır ve yerel JSON durum üretilir. Tek statik binary terminal, `wifiSentinel` ve `NerveDispatch` kullanıcılarına hizmet eder; ek çalışma zamanı ya da `sudo` gerekmez.

> **Oturum başlangıcı (geliştirici veya AI ajan):** Çalışma belgeleri [`docs/`](./docs/) altındadır. Önce [`docs/TODO.md`](./docs/TODO.md), [`docs/NOTES.md`](./docs/NOTES.md), [`docs/STRUCTURE.md`](./docs/STRUCTURE.md) okunur. Özel notlar (`docs/NOTES.local.md`) isteğe bağlıdır ve depoya girmez.

## 1. Mimari ve Akış

```text
[connectivity probe] -> 204 ok / 302 to portal host -> [HTTPS login] -> [verify] -> state.json -> status --json -> wifiSentinel / NerveDispatch
```

Her döngü yapılandırılmış bağlantı ucunu kontrol eder. Portal host'una uyan yönlendirme girişi başlatır (kontrol 10 saniye içinde yanıt alamaz ama portal HTTPS üzerinden yanıt verirse de giriş yapılır), kısa tekrar kontrolü oturumu doğrular, sonuç atomik yazılır. İsteğe bağlı `target_ssid` filtresi portal işlemini daraltır; temel tespit için gerekmez. Bağlantı yokken kontrol 10 sn'de bir yapılır. Kimlik reddedilirse otomatik giriş durur; kimlik değişince ya da süreç yeniden başlayınca tekrar dener. CAPTCHA ve OTP bildirilir, çözülmez; art arda 3 CAPTCHA yanıtından sonra otomatik giriş aynı şekilde durur.

**Entegrasyon.** [`plugin.yaml`](./plugin.yaml); NerveDispatch için `status_cmd`, `paths_cmd`, `login-now`, `quota`, `logout`, `export-logs` sağlar. `wifiSentinel`, `WIFISENTINEL_PORTAL_HELPER_STATUS_CMD` ile `gsbwifi-alive status --json` çağırabilir. `login_in_progress`, `portal_login_needed` portal girişi bekliyor; `captcha_required`, `login_failed`, `invalid_credentials`, `stale` dikkat ister. `invalid_credentials`, `gsbwifi-alive settings set` komutunu gösterir.

## 2. Temel Yetenekler

- **Sürekli koruma:** `run`, `stop`, `once`, `check` (`doctor`), `quota`, `logout`, `status`, `settings`, `paths`, `open`, `logs`, `version`, `update`, `self-test`, argümansız etkileşimli başlatma.
- **Güvenli giriş:** Yalnızca HTTPS, sertifika doğrulama, yönlendirme takibi yok, proxy alınmaz, kimlik yalnızca yapılandırılmış portal host'una gider.
- **Güvenli hata yönetimi:** Kimlik reddinde otomatik deneme durur (çift tıklamayla açılan pencere TC ve şifreyi orada yeniden sorar); CAPTCHA geri çekilir; hata kodları sınıflandırılır; portal gövdesi basılmaz; tek süreç kilidi durumu korur.
- **Güncel durum:** `status`, `status --json`, `schema_version: 1`, `state`, `last_check_at`, `last_error`, `details`, `running`, `stale`, `internet_online`, `last_login_at`, PID kontrolü. Çalışmayan sürecin eski durumu `disconnected`, `stale` olur; portal hatası gibi okunmaz.
- **Portal kota:** `quota`, `quota --json`; varsa iki paket; `details.quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`; `run` açıkken 15-30 dakikada bir (rastgele) yenilenir. Paket alanları `package_type`, `total_quota_mb`, `remaining_quota_mb`, `start_date`, `end_date`, `remaining_time`.
- **Taşınabilir çıktı:** Türkçe kullanıcı mesajları, sakin konsol, `-v`, `--verbose`, `--log-level debug`, dönen dosya logu, `logs inspect` (kesinti listesi, bulgu, öneri), anonim `logs --export`.
- **Çift tıklama:** Windows `.cmd`, macOS `.command`, Linux `.desktop`, shell başlatıcıları; eksik kimlik sorulur, ön plan koruması başlar, ilerleme basılır, gerekirse Enter beklenir.

- **Kota tahmini ve günlük özet:** `run` en az 12 saatlik veri toplayınca `status`, `quota` ve `run` penceresi günlük ortalama kullanımı gösterir, kota yenilenmeden bitecekse uyarır (JSON'da `daily_usage_mb`, `estimated_empty_at`); biten kota "kota bitti" olarak yazılır. `status` ayrıca bugünü ve dünü gösterir: kesinti, çevrimdışı süre, giriş, kullanılan kota.

- **Otomatik güncelleme:** `run` açık ve bağlıyken günde bir kez yeni sürüme bakar; ilk gördüğü andan 72 saat sonra, yalnızca geliştirici imzası, SHA-256 özeti ve yeni sürümün kendi çevrimdışı `self-test` denetimi sorunsuzsa kurar. Program aynı pencerede yeniden başlar. Yeni sürüm 90 saniye içinde hata verirse eski sürüme dönülür ve o sürüm bir daha denenmez. Kapatmak için `auto_update: false`; `update --apply` beklemeden kurar.

## 3. Teknoloji Yığını ve Gereksinimler

- Release binary kullanıcıya Go, ek çalışma zamanı, yönetici hakkı veya ek paket istemez. `CGO_ENABLED=0`; Linux, macOS, Windows; AMD64, ARM64. macOS için en az sürüm 13 (Ventura) gerekir.
- Kaynaktan derleme Go 1.26+. `make build` bu işletim sistemi için derler; `make snapshot` (GoReleaser) yayınla aynı arşivleri üretir. Release arşivinde ikisi de gerekmez.
- Etkileşimli kurulum için terminal. Etkileşimsiz çalıştırma için `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE` ya da önceden kayıtlı kimlik; şifre `--password-stdin` ile verilebilir.
- SSID okuma için Windows 11 (24H2+) ve macOS 14+ konum izni isteyebilir. Temel portal tespiti SSID istemez. Portal Wi-Fi ağı için rastgele MAC özelliğini kapatın. `sudo` kullanmayın; hiçbir zaman gerekmez.
- `target_ssid` Türkçe karakter içeriyorsa Windows'ta eşleşmeyebilir (`netsh` OEM kod sayfası, CP857); bu durumda boş bırakın.

## 4. Kurulum ve Hızlı Başlangıç

### Windows

1. Windows `.zip` indirin, açın, `gsbwifi-alive.cmd` dosyasına çift tıklayın (veya `gsbwifi-alive.exe`). T.C. Kimlik No girin; şifre gizli sorulur ve tekrar istenir. Pencereyi açık tutun.
2. Terminal: `.\gsbwifi-alive.exe` ya da `.\gsbwifi-alive.exe run`.
3. Ctrl+C veya pencereyi kapatarak durdurun; Explorer başlatması kapanmadan önce Enter bekleyebilir. Servis veya otomatik başlatma kurulmaz.
4. Binary imzasız olduğu için SmartScreen uyarabilir: "Daha fazla bilgi" -> "Yine de çalıştır". GSBWIFI'a giriş yapmadan internet yoktur; bu durumda Windows "SmartScreen'e şu anda ulaşılamıyor" der: "Çalıştır"ı seçin.

### macOS

1. macOS `.tar.gz` indirin, açın, `chmod +x gsbwifi-alive`, `gsbwifi-alive.command` dosyasına çift tıklayın. T.C. Kimlik No girin; şifre gizli sorulur ve tekrar istenir. Terminal penceresini açık tutun.
2. Terminal: `./gsbwifi-alive` ya da `./gsbwifi-alive run`; Ctrl+C durdurur.
3. `chmod +x gsbwifi-alive.command`; imzasız binary için `xattr -d com.apple.quarantine gsbwifi-alive`.
4. `gsbwifi-alive.command` binary ile aynı klasörde; release arşivleri böyle gelir.

### Linux

1. Linux `.tar.gz` indirin, binary ve başlatıcıları açın, `chmod +x gsbwifi-alive gsbwifi-alive-launcher.sh`. `gsbwifi-alive.desktop` çift tıklayın ya da `./gsbwifi-alive-launcher.sh`. T.C. Kimlik No girin; şifre gizli sorulur ve tekrar istenir. Terminali açık tutun.
2. Terminal: `./gsbwifi-alive` ya da `./gsbwifi-alive run`; Ctrl+C durdurur.
3. `.desktop`, `Exec` yolu kendi klasörünü kullanır; taşırsanız `Exec` düzeltin. Dosya yöneticisi güven sorabilir.
4. `.desktop` ve shell sonunda Enter bekler; `run` koruması etkilenmez.

**Kaynaktan derleme:** `git clone https://github.com/Mefamex/GSBwifi-alive.git`, `cd GSBwifi-alive`, `make build`, `make test`. Windows `make` olmadan `go build ./cmd/gsbwifi-alive`. `make snapshot`, GoReleaser kuruluysa yerel paket üretir.

**İndirmeyi doğrulama (v0.1.9 sonrası sürümler):** her arşiv ve `checksums.txt` GitHub derleme kaynağı kanıtı (build provenance) taşır; bu repodaki release iş akışından çıktığını `gh attestation verify <dosya> --repo Mefamex/GSBwifi-alive` ile kontrol edebilirsiniz. Eski sürümlerde yoktur. SmartScreen veya Gatekeeper uyarılarını kaldırmaz; kod imzalama değildir.

**Geliştirici imzası (v0.1.12'den itibaren):** `checksums.txt.sig`, `checksums.txt` dosyasının geliştirici tarafından SSH anahtarıyla atılmış imzasıdır; açık anahtar [`release-signers`](https://github.com/Mefamex/GSBwifi-alive/blob/main/release-signers) dosyasındadır. `checksums.txt`, `checksums.txt.sig` ve `release-signers` aynı klasördeyken, Linux veya Git Bash'te (macOS'ta `sha256sum` yerine `shasum -a 256`): `ssh-keygen -Y verify -f release-signers -I mefamex -n file -s checksums.txt.sig < checksums.txt`, ardından `sha256sum -c checksums.txt --ignore-missing`. Windows PowerShell'de: `cmd /c "ssh-keygen -Y verify -f release-signers -I mefamex -n file -s checksums.txt.sig < checksums.txt"`, ardından `Get-FileHash <dosya>` sonucunu `checksums.txt` içindeki satırıyla karşılaştırın. Bu, Windows veya macOS kod imzalaması değildir; `update --apply` ve otomatik güncelleme bu imzayı programın içindeki anahtarla denetler, imzasız sürümü kurmaz (v0.1.14 ve öncesi yalnızca SHA-256 özetini denetler).

## 5. Yapılandırma

`gsbwifi-alive settings set`, `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE` değerlerini `config_dir/.env` dosyasına yazar; `0600`; diğer satırlar korunur. `settings set <anahtar> <değer>` (veya `<anahtar>=<değer>`) gizli olmayan `config.yaml` ayarlarını atomik olarak günceller ve sır anahtarlarını reddeder. `settings` / `settings show [--json] [--defaults]` maskeli gösterir; `settings keys [--json]` düzenlenebilir anahtarları listeler; `settings init` `config.yaml` oluşturur; `settings path` yolları gösterir; `open [config|logs|state]` dizini dosya yöneticisinde açar. `config` takma adıdır. `.env` yalnızca config dizininden okunur; çalışma dizinindeki `.env` okunmaz. `GSBWIFI_*` ortam değişkenleri > `.env` > `config.yaml` > varsayılan.

| Platform | Config dizini | State dizini | Log dizini |
| :--- | :--- | :--- | :--- |
| Linux | `~/.config/gsbwifi-alive` | `~/.local/state/gsbwifi-alive` | `<state>/logs` |
| macOS | `~/Library/Application Support/gsbwifi-alive` | `~/Library/Application Support/gsbwifi-alive` | `~/Library/Logs/gsbwifi-alive` |
| Windows | `%APPDATA%\gsbwifi-alive` | `%LOCALAPPDATA%\gsbwifi-alive` | `%LOCALAPPDATA%\gsbwifi-alive\logs` |

`GSBWIFI_CONFIG` veya `--config` başka `config.yaml` seçer; `.env` onun klasöründedir. `gsbwifi-alive paths`. Linux `XDG_CONFIG_HOME`, `XDG_STATE_HOME`. Windows'ta `.env` izinlerini yalnızca kendi hesabınıza kısıtlamak için `settings set --harden-acl` kullanın (veya `icacls ... /inheritance:r /grant:r "%USERNAME%:R,W"`); `--harden-acl` olmadan `%APPDATA%` dışına yazıldığında uyarı basılır.

```yaml
target_ssid: ""            # boş = SSID filtresi yok
check_interval: 60         # saniye, en az 5
log_level: info
update_check: true         # günde bir yeni sürüm kontrolü
auto_update: true          # 72 saat sonra kurar; update_check false ise etkisiz
portal:
  login_url: "https://wifi.gsb.gov.tr/j_spring_security_check"
  logout_url: "https://wifi.gsb.gov.tr/logout"
  test_url: "http://connectivitycheck.gstatic.com/generate_204"
  # İsteğe bağlı çoklu bağlantı kontrolü (veya virgülle ayrılmış GSBWIFI_TEST_URLS):
  # test_urls:
  #   - "http://connectivitycheck.gstatic.com/generate_204"
  #   - "http://detectportal.firefox.com/success.txt"
  username_field: "j_username"
  password_field: "j_password"
  success_text: "giriş başarılı"
```

Etkileşimli `settings set` veya `--password-stdin` tercih edin. `--password`, komut geçmişine ve `ps` çıktısına düşer; yardımda son sıradadır. `--password 'sifre'` yerine `--password-stdin` ya da etkileşimli giriş kullanın. Örnek: `gsbwifi-alive settings set --tc <11-haneli-tc> --password-stdin`. `--tc-stdin`, TC numarasını süreç listesinden uzak tutar (`--password-stdin` ile ilk satır TC, ikinci satır şifre). Bayraklar `gsbwifi-alive settings set --help`. `GSBWIFI_TARGET_SSID`, `GSBWIFI_CHECK_INTERVAL`, `GSBWIFI_LOGIN_URL`, `GSBWIFI_LOGOUT_URL`, `GSBWIFI_TEST_URL`, `GSBWIFI_TEST_URLS`, `GSBWIFI_USERNAME_FIELD`, `GSBWIFI_PASSWORD_FIELD`, `GSBWIFI_SUCCESS_TEXT`, `GSBWIFI_LOG_LEVEL`, `GSBWIFI_UPDATE_CHECK`, `GSBWIFI_AUTO_UPDATE`, `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE`. `config.ini`, `--speed`, `--full-cycle` desteklenmez.

## 6. Kullanım ve Komutlar

```bash
gsbwifi-alive                         # kurulum, sonra sürekli koruma
gsbwifi-alive run                     # ön plan (--replace mevcut oturumun yerine geçer)
gsbwifi-alive stop                    # çalışan `run` oturumunu durdur (çıkış 6: çalışan yok)
gsbwifi-alive once                    # tek kontrol; --json
gsbwifi-alive check                   # teşhis (takma ad: doctor); --test-login; --test-logout; --json
gsbwifi-alive quota                   # kota; --json
gsbwifi-alive update                  # yeni sürüm kontrolü (--apply doğrulayıp şimdi kurar)
gsbwifi-alive self-test               # programın çevrimdışı denetimi; --json
gsbwifi-alive status                  # insan çıktısı; --json
gsbwifi-alive paths                   # --json (schema_version, app, version, os, arch, lock_file)
gsbwifi-alive open logs               # config, logs veya state dizinini dosya yöneticisinde aç
gsbwifi-alive settings set            # gizli şifre, iki kez
gsbwifi-alive settings keys           # düzenlenebilir config.yaml anahtarları (--json)
gsbwifi-alive settings set log_level=debug
gsbwifi-alive logs --tail 100         # son loglar
gsbwifi-alive logs inspect            # kesinti, bulgu ve öneri
gsbwifi-alive logs export --level strict --yes
gsbwifi-alive logout                  # internet oturumunu kapat (portal `End Session`, web `/logout` değil)
gsbwifi-alive version --json --check
```

Genel seçenekler `-v`, `--verbose`; `run`, `once`, `check` ve `logout` için `--log-level`; komut seçenekleri `-c`, `--config`, `--help`. `settings set` kimliği kaydeder; `login-now` `once` komutunu, `doctor` `check` komutunu çalıştırır. `logs export` (ve `logs --export`) `--out`, `--level` / `--redact-level standard|strict`, `--yes` alır; etkileşimsiz dışa aktarmada `--yes` zorunludur. Alan haritası [`docs/features/logging.md`](./docs/features/logging.md).

**Çıkış kodları.** `0` başarılı / bağlı; `1` yapılandırma, G/Ç, bilinmeyen komut veya genel hata; `2` `login_failed` / `captcha_required`; `3` bağlı değil ya da `check` oturum bulamadı; `6` `stop` çalışan bulamadı. `once`, kimlik reddi ve CAPTCHA için `2`, bağlı değilse `3` döndürür. `settings show` yalnızca kimlik eksik diye hata vermez.

**`status --json`.** `state`: `connected`, `portal_login_needed`, `login_in_progress`, `captcha_required`, `login_failed`, `disconnected`. `last_error`: `""`, `tls_error`, `timeout`, `cross_host_redirect`, `invalid_credentials`, `login_failed`, `captcha_required`, `http_error`, `network_error`. `details.stale`, `internet_online`, `current_ssid`, `target_ssid`, `last_login_at`, `pid`, `os`, `arch`, `on_target_network`, `untrusted_fields` ve kota alanları `quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`. Bayat çıktıda da tüm alanlar kalır. Bayat insan çıktısı `gsbwifi-alive run` başlatmayı söyler. Tüm alanlar: [`docs/features/status-contract.md`](./docs/features/status-contract.md).

**Tüketiciler için sözleşme.** Bağlantıyı yalnızca `running` `true`, `details.stale` `false` ve `state` `connected` iken sağlıklı sayın. Duran bir süreç, kayıt üç kontrol aralığından (en az 180 sn) eski olana kadar son `state` değerini korur; ancak ondan sonra `details.stale` `true`, `state` `disconnected` olur. `login_in_progress`, portal giriş isteği gönderilmeden önce başlar ve o giriş bitene kadar bildirilir; bu sırada ağ değiştirmeyin. `run`, `once` (`login-now` eylemi) ve `check --test-login` için geçerlidir; `once` ya da `check` çalışan bir `run` yanında giriş yaptığında da bildirilir. Böyle bir giriş sürerken `last_error` boş, `details.internet_online` ve `details.stale` `false` olur (bu yüzden `check --test-login`, çalışan bağlantıda bile kısa süre internet yok bildirir); `running`, `last_check_at` ve kalan alanlar yine `run` kaydından gelir. Giriş bitince `run` kaydındaki değerler geri döner ve bir sonraki kontrole kadar eski olabilir. Çalışan `run` yanında zorla kapatılan `once` ya da `check` girişi, sistem o süreci tamamen kaldırana kadar, en çok 5 dakika bildirilir. `quota`, `logout`, `check --test-logout` ve `run` içindeki kota yenilemesinin gönderebildiği web girişi bildirilmez. Bunların dışında durum `last_check_at` anındaki kontrolü anlatır; bir ağ değişikliği ya da uyku öncesine ait olabilir. Program bu çıktıya T.C. Kimlik No ya da şifre yazmaz.

**Komut yolu.** `plugin.yaml`, açılmış sürüm klasörüne göre `./gsbwifi-alive` kullanır. Manifestin başka yerde tutulan kopyası, aynı argümanlarla `PATH` üzerindeki `gsbwifi-alive` komutunu çağırmalıdır.

### Çalışırken

Program yalnızca terminal penceresi açıkken çalışır. Pencereyi kapatmak veya Ctrl+C korumayı durdurur; servis, zamanlanmış görev ya da otomatik başlatma kurulmaz, arka planda hiçbir şey kalmaz. Konsol ilerlemesi yalnızca terminalde görünür; loglar her durumda dosyaya yazılır. Sorundan sonra `gsbwifi-alive logs inspect`, destek için `gsbwifi-alive logs --export --redact-level standard` çalıştırın. Entegrasyonlar `status --json`, `paths --json`, `login-now` ve `export-logs` kullanır; canlı dış kontroller kurulu araç ister.

## 7. Güvenlik ve Kırmızı Çizgiler

1. `login_url` **yalnızca HTTPS**; HTTP kimlik reddedilir.
2. **TLS doğrulaması daima açık.** `InsecureSkipVerify` ayarı sunulmaz; öz-imzalı veya yanlış host sertifikasına kimlik gitmez.
3. **Yalnızca portal host.** Kimlik yalnızca `login_url` host'una gider; başka host'a yönlendirme reddedilir; kimlik iletilmez.
4. **Yönlendirme takip edilmez.** Aynı host içindeki giriş yönlendirmesinde hata belirtisi aranır; diğerleri sınıflandırılır.
5. **Proxy alınmaz.** Ortam/sistem proxy kimliği başka yere yönlendiremez. CAPTCHA / OTP otomasyonu ve insan doğrulamasını atlatma yok.
6. **Şifre sızıntısı yok.** Kimlik, ayar ve log çıktısında maskelenir; `.env` izni `0600`. `--password` komut geçmişine ve süreç listesine düşer; gizli giriş ya da `--password-stdin` kullanın.
7. **KVKK dostu log.** T.C. Kimlik No checksum maskesi; hassas alan scrub; portal gövdesi yok. `logs --export`, hostname, kullanıcı, SSID/BSSID/MAC, IP, e-posta, sır anonimler; `strict` hepsini `***` yapar; `--yes` onaylar. `logs inspect` de Wi-Fi adlarını, kullanıcı klasörlerini ve adresleri gizler. `.env`, loglar, `state.json` ve `history.json` (kota okumaları ve 31 günlük toplamlar) bilgisayarda kalır.
8. **Wi-Fi karışmaz.** Adaptör, öncelik, SSID geçiş, failover yok. Depoya gizli bilgi konmaz. `sudo` kullanılmaz. Hatalar gizlenmez.

## 8. Proje Yapısı (Ana Dizin)

[`docs/STRUCTURE.md`](./docs/STRUCTURE.md). Kök:

- [`cmd/`](./cmd/); [`cmd/gsbwifi-alive/`](./cmd/gsbwifi-alive/) ince giriş noktası, `internal/cli` paketini çağırır.
- [`internal/`](./internal/): `cli`, `config`, `daemon`, `fsutil`, `logx`, `netinfo`, `open`, `plugin`, `portal`, `selftest`, `supervisor`, `update`.
- [`launchers/`](./launchers/) Windows, macOS, Linux çift tıklama dosyaları.
- [`scripts/`](./scripts/) sürüm imzalama; [`release-signers`](./release-signers) geliştirici imzasının açık anahtarı.
- [`docs/`](./docs/): `TODO`, `TODO.DONE`, `NOTES`, `STRUCTURE`, `ASK` + `ASKED/`, [`docs/features/`](./docs/features/) (`command-line`, `double-click-launch`, `keep-alive`, `single-instance`, `settings`, `status-contract`, `diagnostics`, `logging`, `quota-logout`, `usage-history`, `update-check`, `release-verification`).
- `dist/` üretilen çıktılar, izlenmez; [`config.example.yaml`](./config.example.yaml); [`.env.example`](./.env.example).
- [`plugin.yaml`](./plugin.yaml); [`Makefile`](./Makefile); [`CHANGELOG.md`](./CHANGELOG.md); [`LICENSE`](./LICENSE); [`docs/archive/plan-2026-12-08.md`](./docs/archive/plan-2026-12-08.md).
- [`README.md`](./README.md); [`README.tr.md`](./README.tr.md); [`.gitignore`](./.gitignore); [`.gitattributes`](./.gitattributes); [`.githooks/`](./.githooks/); [`.github/`](./.github/); [`.goreleaser.yaml`](./.goreleaser.yaml).
- [`go.mod`](./go.mod); [`go.sum`](./go.sum); `.gitignore`; binary commit edilmez.

## 9. Lisans

MIT; [`LICENSE`](./LICENSE).

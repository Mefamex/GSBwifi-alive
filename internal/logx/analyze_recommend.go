package logx

import "strings"

func recommendations(records []LogRecord) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for _, rec := range records {
		if !isProblemRecord(rec) {
			continue
		}
		add(recommendationFor(rec.ErrorCode, rec.Reason, inferPhase(rec), rec.Message))
		if rec.State == "disconnected" && rec.ErrorCode == "" && rec.Attrs["on_target_network"] != "false" {
			add("Bağlantı yoksa önce test_url erişimini, Wi-Fi/router'ı ve interneti kontrol et; `on_target_network`, `check_status`, `reason` alanlarına bak.")
		}
		if rec.Attrs["on_target_network"] == "false" {
			add("`on_target_network=false`: `target_ssid` filtresi, `current_ssid`, `error_code`, `reason` alanlarını kontrol et; SSID filtresi yoksa SSID alanı sorunu olmayabilir.")
		}
		if rec.State == "portal_login_needed" || rec.Message == "captive portal detected; attempting login" {
			add("Captive portal görüldü; sonraki `phase=login`, `phase=verify`, `error_code`, `reason` satırlarını aynı `cycle_id` ile takip et.")
		}
	}
	if len(out) == 0 {
		add("Sorun satırı bulunamadı; `log_level: debug`, `gsbwifi-alive check --test-login`, `gsbwifi-alive logs inspect` ile daha geniş kayıt topla.")
	}
	return out
}

func recommendationFor(code, reason, phase, message string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	reason = strings.ToLower(strings.TrimSpace(reason))
	phase = strings.ToLower(strings.TrimSpace(phase))
	msg := strings.ToLower(message)
	if phase == "quota" && reason == "quota_page_unrecognized" {
		return "kota sayfası tanınmadı: giriş ve internet etkilenmez, son bilinen kota korunur. Portal kota sayfasının yazısı/biçimi değişmiş olabilir (ör. bitti/sınırsız metni); `gsbwifi-alive quota` ile canlı dene, tekrar ederse sayfa metnini kişisel veri olmadan issue'ya bildir."
	}
	if phase == "quota" && code != "" {
		return "kota okunamadı, internet oturumunu etkilemez: `reason`, `http_status`; canlı deneme `gsbwifi-alive quota`."
	}
	switch code {
	case "invalid_credentials":
		return "kimlik sorunu: `GSBWIFI_TC_KIMLIK` + `GSBWIFI_SIFRE`, `settings show`, `check --test-login`; TC checksum ve şifreyi `settings set` ile kontrol et; sırları loglara/issue'ya koyma."
	case "login_failed":
		return "giriş tanınmadı: portal ne başarı ne de net bir red döndü (bakım, kota/cihaz limiti, 403/WAF olabilir); otomatik giriş backoff ile tekrar dener. Portalı tarayıcıdan kontrol et; `success_text` ayarını doğrula."
	case "captcha_required":
		return "CAPTCHA / insan doğrulaması: otomatik çözme yok; portalı tarayıcıdan elle kontrol et, manuel giriş yap, backoff/check_interval'i uzun tut, OTP/CAPTCHA loglama."
	case "timeout":
		return "timeout: `phase`, `duration_ms`, `reason`, test_url/portal erişimi, Wi-Fi/router, portal yanıt süresi ve check_interval; debug logla tekrar et."
	case "network_error":
		return "ağ sorunu: `phase`, `reason`, `check_status`, test_url erişimi, DNS/router, IPv4/IPv6, proxy/VPN, captive portal müdahalesi; `check`."
	case "tls_error":
		return "TLS sorunu: sistem saati, sertifika zinciri, hostname, kurumsal TLS inspection/proxy; TLS doğrulamasını kapatma; `check`."
	case "cross_host_redirect":
		return "host sorunu: `location_host`, `portal_host`, `login_url`, `test_url`; başka host'a redirect varsa login_url'yi doğru portal host'una ayarla; cross-host redirect takip edilmez."
	case "http_error":
		return "HTTP sorunu: `http_status`, `status_code`, `reason`, `phase`, `location_host`, portal test URL ve login URL; server/portal yanıtını tarayıcıdan karşılaştır; portal body loglanmaz."
	case "status_write":
		return "dosya sorunu: `paths`, state/log dizini izinleri, disk doluluğu, antivirus/lock; `settings path`, `paths --json`."
	case "ssid_lookup_failed":
		return "SSID sorunu: `target_ssid`, `current_ssid`, `ssid_reason`, OS Wi-Fi izinleri; filtreyi boş bırakarak 302 host eşleşmesi kullan."
	}
	if strings.HasPrefix(msg, "quota is used up") {
		return "kota bitti: giriş çalışır ama internet yavaş olabilir; yenilenme tarihi `end_date` alanında, güncel değer `gsbwifi-alive quota`."
	}
	if strings.HasPrefix(msg, "quota may run out") {
		return "kota yenilenmeden bitebilir: `daily_usage_mb`, `estimated_empty_at`; güncel değer `gsbwifi-alive quota`."
	}
	if phase == "status_write" || strings.Contains(msg, "write status") {
		return "dosya sorunu: state dizini izinleri, disk doluluğu, antivirus/lock; `paths --json`."
	}
	if phase == "ssid" || strings.Contains(msg, "ssid") {
		return "SSID sorunu: `target_ssid`, `current_ssid`, `ssid_reason`, OS konum/Wi-Fi izinleri; `target_ssid` boş bırakılabilir."
	}
	if phase == "verify" || strings.Contains(msg, "could not be verified") {
		return "giriş POST'u kabul olmuş olabilir ama sonraki internet kontrolü hâlâ portal/disconnected; `verify_status`, `verify_error_code`, `verify_reason`, `location_host`, portal login yanıtını kontrol et."
	}
	if phase == "login" {
		return "login sorunu: aynı `cycle_id`, `error_code`, `reason`, `duration_ms`, kimlik, portal host ve CAPTCHA durumunu kontrol et; sırları paylaşma."
	}
	if reason != "" {
		return "ayrıntı için `reason`, `phase`, `component`, `cycle_id`, `duration_ms` alanlarını aynı satırda kontrol et; debug log + `logs inspect`."
	}
	return "problem satırını `component`, `phase`, `error_code`, `reason`, `state`, `cycle_id` ve `duration_ms` ile oku; `log_level=debug`."
}

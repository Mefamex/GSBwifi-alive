package netinfo

import (
	"errors"
	"testing"
)

func TestParseNetshSSID(t *testing.T) {
	cases := []struct {
		name    string
		out     string
		want    string
		wantErr error
	}{
		{
			name: "plain",
			out:  "There is 1 interface on the system:\r\n\r\n    Name                   : Wi-Fi\r\n    SSID                   : GSBWIFI\r\n    BSSID                  : aa:bb:cc:dd:ee:ff\r\n",
			want: "GSBWIFI",
		},
		{
			name: "bssid comes first",
			out:  "    BSSID                  : aa:bb:cc:dd:ee:ff\r\n    SSID                   : Okul Agi\r\n",
			want: "Okul Agi",
		},
		{
			name:    "empty ssid",
			out:     "    SSID                   : \r\n",
			wantErr: ErrNotConnected,
		},
		{
			name:    "redacted ssid",
			out:     "    SSID                   : <redacted>\r\n",
			wantErr: ErrLocationPermission,
		},
		{
			name:    "no ssid line",
			out:     "There is no wireless interface on the system.\r\n",
			wantErr: ErrNotConnected,
		},
		{
			name: "multi-interface skips disconnected first adapter",
			out:  "    Name : Virtual\r\n    SSID : \r\n\r\n    Name : Wi-Fi\r\n    SSID : GSBWIFI\r\n",
			want: "GSBWIFI",
		},
		{
			name:    "win11 24H2 omitted SSID while connected means location permission",
			out:     "    Name : Wi-Fi\r\n    State : connected\r\n",
			wantErr: ErrLocationPermission,
		},
		{
			name:    "turkish win11 omitted SSID while connected means location permission",
			out:     "    Ad : Wi-Fi\r\n    Durum : bağlandı\r\n",
			wantErr: ErrLocationPermission,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseNetshSSID(tc.out)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("ssid = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseNetworksetup(t *testing.T) {
	cases := []struct {
		name    string
		out     string
		want    string
		wantErr error
	}{
		{name: "connected", out: "Current Wi-Fi Network: GSBWIFI\n", want: "GSBWIFI"},
		{name: "not associated", out: "You are not associated with an AirPort network.\n", wantErr: ErrNotConnected},
		{name: "no colon", out: "networksetup: error\n", wantErr: ErrNotConnected},
		{name: "empty value", out: "Current Wi-Fi Network: \n", wantErr: ErrNotConnected},
		{name: "redacted", out: "Current Wi-Fi Network: <redacted>\n", wantErr: ErrLocationPermission},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseNetworksetup(tc.out)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("ssid = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseHardwarePortInterfaces(t *testing.T) {
	out := "Hardware Port: Ethernet\nDevice: en4\nEthernet Address: aa:bb:cc:dd:ee:ff\n\nHardware Port: Wi-Fi\nDevice: en3\nEthernet Address: 11:22:33:44:55:66\n"
	got := parseHardwarePortInterfaces(out)
	if len(got) != 1 || got[0] != "en3" {
		t.Fatalf("parseHardwarePortInterfaces = %v, want [en3]", got)
	}
}

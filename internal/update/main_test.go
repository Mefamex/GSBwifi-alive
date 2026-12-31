package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"os"
	"slices"
	"testing"
)

// testKey signs the releases of the fake server; every run makes a new one.
var testKey ed25519.PrivateKey

func testPublicBlob() []byte {
	blob := appendSSHString(nil, []byte(sigKeyType))
	return appendSSHString(blob, testKey.Public().(ed25519.PublicKey))
}

// signForTest builds what `ssh-keygen -Y sign -n file` writes; sshsig_test.go
// checks the reader against files made by the real tool.
func signForTest(message []byte) []byte {
	digest := sha512.Sum512(message)
	signed := []byte(sigMagic)
	for _, f := range [][]byte{[]byte("file"), nil, []byte("sha512"), digest[:]} {
		signed = appendSSHString(signed, f)
	}
	sig := appendSSHString(nil, []byte(sigKeyType))
	sig = appendSSHString(sig, ed25519.Sign(testKey, signed))

	blob := binary.BigEndian.AppendUint32([]byte(sigMagic), 1)
	for _, f := range [][]byte{testPublicBlob(), []byte("file"), nil, []byte("sha512"), sig} {
		blob = appendSSHString(blob, f)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "SSH SIGNATURE", Bytes: blob})
}

func TestMain(m *testing.M) {
	// Copies of this test binary act as a downloaded gsbwifi-alive.
	if ver := os.Getenv("FAKE_CANDIDATE_VERSION"); ver != "" && len(os.Args) > 1 {
		if os.Args[1] == "version" {
			fmt.Printf("gsbwifi-alive %s\ncommit: x\n", ver)
		} else {
			ok := os.Getenv("FAKE_CANDIDATE_OK")
			if ok == "rejects settings" {
				ok = fmt.Sprint(!slices.Contains(os.Args, "--settings"))
			}
			fmt.Printf("{\"ok\": %s}\n", ok)
		}
		os.Exit(0)
	}
	var err error
	if _, testKey, err = ed25519.GenerateKey(nil); err != nil {
		panic(err)
	}
	trustedSigners = append(trustedSigners, base64.StdEncoding.EncodeToString(testPublicBlob()))
	// The archives of these tests hold text, not a program.
	checkCandidate = func(context.Context, string, string, ...string) error { return nil }
	os.Exit(m.Run())
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

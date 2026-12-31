package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/sha512"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
)

// trustedSigners are the public keys of the repository file release-signers (a
// test keeps the two equal). A release signed only with a key that is not in
// the installed binary cannot be installed by it.
var trustedSigners = []string{
	"AAAAC3NzaC1lZDI1NTE5AAAAIINR/r801/b+MuUSTcKlQDfIE/JoqYNI10hIJ/xFGAbN",
}

const (
	sigMagic     = "SSHSIG"
	sigNamespace = "file"
	sigKeyType   = "ssh-ed25519"
)

// ErrSignature means checksums.txt is not signed by a trusted key.
var ErrSignature = errors.New("checksums.txt imzası doğrulanamadı")

// verifySignature checks an armored signature made with
// `ssh-keygen -Y sign -n file` over message. Only ed25519 is accepted. Format:
// PROTOCOL.sshsig in the OpenSSH source.
func verifySignature(message, armored []byte) error {
	block, _ := pem.Decode(armored)
	if block == nil || block.Type != "SSH SIGNATURE" {
		return fmt.Errorf("%w: SSH imza dosyası değil", ErrSignature)
	}
	blob, ok := bytes.CutPrefix(block.Bytes, []byte(sigMagic))
	if !ok || len(blob) < 4 || binary.BigEndian.Uint32(blob) != 1 {
		return fmt.Errorf("%w: bilinmeyen biçim", ErrSignature)
	}
	// public key, namespace, reserved, hash algorithm, signature
	fields, ok := sshStrings(blob[4:], 5)
	if !ok {
		return fmt.Errorf("%w: bozuk imza", ErrSignature)
	}
	publicKey, namespace, reserved, hashName, signature := fields[0], fields[1], fields[2], fields[3], fields[4]
	if string(namespace) != sigNamespace {
		return fmt.Errorf("%w: ad alanı %q", ErrSignature, namespace)
	}
	if !isTrustedSigner(publicKey) {
		return fmt.Errorf("%w: anahtar tanınmıyor", ErrSignature)
	}
	key, okKey := sshStrings(publicKey, 2)
	sig, okSig := sshStrings(signature, 2)
	if !okKey || !okSig || string(key[0]) != sigKeyType || string(sig[0]) != sigKeyType ||
		len(key[1]) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: yalnızca ed25519 desteklenir", ErrSignature)
	}

	var digest []byte
	switch string(hashName) {
	case "sha512":
		sum := sha512.Sum512(message)
		digest = sum[:]
	case "sha256":
		sum := sha256.Sum256(message)
		digest = sum[:]
	default:
		return fmt.Errorf("%w: özet türü %q", ErrSignature, hashName)
	}
	signed := []byte(sigMagic)
	for _, field := range [][]byte{namespace, reserved, hashName, digest} {
		signed = appendSSHString(signed, field)
	}
	if !ed25519.Verify(ed25519.PublicKey(key[1]), signed, sig[1]) {
		return fmt.Errorf("%w: imza dosyayla uyuşmuyor", ErrSignature)
	}
	return nil
}

// signedRelease is checksums.txt of v0.1.14 with the maintainer's signature.
//
//go:embed signed
var signedRelease embed.FS

// SelfCheck proves offline that this binary accepts a genuine release signature
// and refuses a changed file. A version that cannot do that could never be
// updated again, so the self-test fails on it.
func SelfCheck() error {
	sums, err := signedRelease.ReadFile("signed/checksums.txt")
	if err != nil {
		return err
	}
	sig, err := signedRelease.ReadFile("signed/checksums.txt.sig")
	if err != nil {
		return err
	}
	if err := verifySignature(sums, sig); err != nil {
		return err
	}
	if verifySignature(append(sums, '\n'), sig) == nil {
		return errors.New("değiştirilmiş checksums.txt kabul edildi")
	}
	return nil
}

func isTrustedSigner(publicKey []byte) bool {
	encoded := base64.StdEncoding.EncodeToString(publicKey)
	for _, trusted := range trustedSigners {
		if encoded == trusted {
			return true
		}
	}
	return false
}

// sshStrings splits data into exactly n length-prefixed strings.
func sshStrings(data []byte, n int) ([][]byte, bool) {
	out := make([][]byte, 0, n)
	for range n {
		if len(data) < 4 {
			return nil, false
		}
		size := uint64(binary.BigEndian.Uint32(data))
		data = data[4:]
		if size > uint64(len(data)) {
			return nil, false
		}
		out = append(out, data[:size])
		data = data[size:]
	}
	return out, len(data) == 0
}

func appendSSHString(dst, field []byte) []byte {
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(field)))
	return append(dst, field...)
}

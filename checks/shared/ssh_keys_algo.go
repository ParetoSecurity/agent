// Package shared provides SSH key algo utilities.
package shared

import (
	"bytes"
	"crypto/rsa"
	"encoding/base64"
	"encoding/pem"

	"os"
	"path/filepath"
	"strings"

	"github.com/caarlos0/log"
	"golang.org/x/crypto/ssh" // Import the crypto/ssh package
)

// SSHKeysAlgo runs the SSH keys algorithm.
type SSHKeysAlgo struct {
	passed  bool
	sshKey  string
	sshPath string
	details string
}

// Name returns the name of the check
func (f *SSHKeysAlgo) Name() string {
	return "SSH keys have sufficient algorithm strength"
}

func (f *SSHKeysAlgo) isKeyStrong(path string) bool {
	keyBytes, err := osReadFile(path)
	if err != nil {
		return false
	}

	key, _, _, _, err := ssh.ParseAuthorizedKey(keyBytes)
	if err != nil && isMLDSAHybridKeyType(authorizedKeyType(keyBytes)) {
		return true // hybrid post-quantum key, only comes in one size
	}
	if err != nil {
		log.WithError(err).Warn("Failed to parse public key")
		return false
	}

	switch key.Type() {
	case "ssh-rsa":
		rsaKey, ok := key.(ssh.CryptoPublicKey).CryptoPublicKey().(*rsa.PublicKey)
		if !ok {
			return false
		}
		return rsaKey.N.BitLen() >= 2048
	case "ssh-dss":
		return false // DSS is considered weak
	case "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521":
		return true // ECDSA is considered strong enough
	case "ssh-ed25519", "sk-ssh-ed25519@openssh.com":
		return true // Ed25519 is considered strong
	default:
		log.WithField("keyType", key.Type()).Warn("Unknown key type")
		return false
	}
}

// sshMLDSAHybridKeyTypes are the hybrid post-quantum keys ssh-keygen -t
// mldsa44-ed25519 makes. OpenSSH 10.4 and 10.5 used the experimental
// "@openssh.com" name, 10.6 dropped the suffix. golang.org/x/crypto/ssh
// cannot parse either.
var sshMLDSAHybridKeyTypes = []string{"ssh-mldsa44-ed25519", "ssh-mldsa44-ed25519@openssh.com"}

func isMLDSAHybridKeyType(keyType string) bool {
	for _, known := range sshMLDSAHybridKeyTypes {
		if keyType == known {
			return true
		}
	}
	return false
}

// sshWireString reads the first length-prefixed string of an SSH wire blob.
func sshWireString(blob []byte) (value string, rest []byte, ok bool) {
	var field struct {
		Value string
		Rest  []byte `ssh:"rest"`
	}
	if err := ssh.Unmarshal(blob, &field); err != nil {
		return "", nil, false
	}
	return field.Value, field.Rest, true
}

// authorizedKeyType returns the key type of a public key line whose type
// golang.org/x/crypto/ssh does not know. The type named on the line has to
// match the one inside the key blob, else it returns "".
func authorizedKeyType(line []byte) string {
	fields := strings.Fields(string(line))
	if len(fields) < 2 {
		return ""
	}
	blob, err := base64.StdEncoding.DecodeString(fields[1])
	if err != nil {
		return ""
	}
	keyType, _, ok := sshWireString(blob)
	if !ok || keyType != fields[0] {
		return ""
	}
	return keyType
}

// opensshPrivateKeyInfo reads the cipher and the type of the first key from
// the unencrypted header of an OpenSSH private key file. The cipher is "none"
// for a key without a passphrase.
func opensshPrivateKeyInfo(keyBytes []byte) (cipher string, keyType string, ok bool) {
	block, _ := pem.Decode(keyBytes)
	if block == nil || block.Type != "OPENSSH PRIVATE KEY" {
		return "", "", false
	}
	rest, found := bytes.CutPrefix(block.Bytes, []byte("openssh-key-v1\x00"))
	if !found {
		return "", "", false
	}
	var header struct {
		Cipher     string
		KdfName    string
		KdfOptions string
		NumKeys    uint32
		PublicKey  []byte
		Rest       []byte `ssh:"rest"`
	}
	if err := ssh.Unmarshal(rest, &header); err != nil {
		return "", "", false
	}
	keyType, _, ok = sshWireString(header.PublicKey)
	return header.Cipher, keyType, ok
}

// Run executes the check
func (f *SSHKeysAlgo) Run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	f.sshPath = filepath.Join(home, ".ssh")
	entries, err := os.ReadDir(f.sshPath)
	if err != nil {
		return err
	}

	f.passed = true
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".pub") {
			// Skip non-public key files
			continue
		}

		pubPath := filepath.Join(f.sshPath, entry.Name())
		privPath := strings.TrimSuffix(pubPath, ".pub")

		if _, err := os.Stat(privPath); os.IsNotExist(err) {
			// Skip if the corresponding private key does not exist
			continue
		}

		if !f.isKeyStrong(pubPath) {
			log.WithField("file", entry.Name()).Warn("Weak SSH key algorithm detected")
			f.passed = false
			f.sshKey = strings.TrimSuffix(entry.Name(), ".pub")
			break
		}
	}

	return nil
}

// Passed returns the status of the check
func (f *SSHKeysAlgo) Passed() bool {
	return f.passed
}

// IsRunnable returns whether SSHKeysAlgo is runnable.
func (f *SSHKeysAlgo) IsRunnable() bool {
	f.details = "No private keys found in the ~/.ssh directory"

	// Check if the user home directory exists
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	// Check if the .ssh directory exists
	sshPath := filepath.Join(home, ".ssh")
	if _, err := os.Stat(sshPath); os.IsNotExist(err) {
		return false
	}

	//check if there are any private keys in the .ssh directory
	files, err := os.ReadDir(sshPath)
	if err != nil {
		return false
	}

	// Check if there are any private keys in the .ssh directory
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".pub") {
			privateKeyPath := filepath.Join(sshPath, strings.TrimSuffix(file.Name(), ".pub"))
			if _, err := os.Stat(privateKeyPath); err == nil {
				log.WithField("file", file.Name()).Debug("Found private key")
				f.details = "Found private key: " + file.Name()
				return true
			}
		}
	}

	return false
}

// UUID returns the UUID of the check
func (f *SSHKeysAlgo) UUID() string {
	return "ef69f752-0e89-46e2-a644-310429ae5f45"
}

// PassedMessage returns the message to return if the check passed
func (f *SSHKeysAlgo) PassedMessage() string {
	return "SSH keys use strong encryption"
}

// FailedMessage returns the message to return if the check failed
func (f *SSHKeysAlgo) FailedMessage() string {
	return "SSH keys are using weak encryption"
}

// RequiresRoot returns whether the check requires root access
func (f *SSHKeysAlgo) RequiresRoot() bool {
	return false
}

// Status returns the status of the check
func (f *SSHKeysAlgo) Status() string {
	if f.Passed() {
		return f.PassedMessage()
	}
	if f.details != "" {
		return f.details
	}
	return "SSH key " + f.sshKey + " is using weak encryption"
}

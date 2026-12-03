package shared

import (
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/ssh"

	sharedG "github.com/ParetoSecurity/agent/shared"
)

// A public key made with ssh-keygen -t mldsa44-ed25519 on OpenSSH 10.5p1, which still used the experimental name.
const mldsaPublicKey = "ssh-mldsa44-ed25519@openssh.com AAAAH3NzaC1tbGRzYTQ0LWVkMjU1MTlAb3BlbnNzaC5jb20AAAVASRABLPkhsp3BY2jkC5NJIhJOyGtjRIc2GAytNN5TcEDARyH6yoFL+iD/PGTAD0qQqYga/pUrCVlvBFtBwI0Zy9eFYjxNqhB0ZkmeEzhA6P76CMQj0oG4Jw1UzZUQOf+JGjBuIx+fk+EIWL43c+6FMzsxXCiuoMQgf3JuJxPNjLu3J2dGHYlPSSSGM7IWfcpEmUTKK3f9ithGq10L9EcDZsNNUIoJpNTBzCa8R8ibOMrYcdZTdQmKEEoBgrCJ4ZFPnop5U/5hkf0SCqd1wTz37sH+spsOc4AfnOO4gZ1fxf5mCbIQPMvx9m9yXZNN9f/Vuhsh/wx056qryH661sa2UdmfcdaId5nKr/7LPAVNnlLZwVBXMFuZtJpS03r1sGKlBec9Qt2cR6/2O7yCtsCdfFKxlBRlQ4p7ss5gfy6MM2Eihxhx+Ouq0xK++fF5207QbJS0757ewwCnPNs5te61dSag/hg2aBwTueE8JxMfiLM2R056Of2i61U9PA6+8gBGC7qVrNMIzTfvrM0Njr/mjLqCZleFWa7bVIRePZcFxi+CHPW3FgIH3JWkX+rmFuUh7oeFbAXGLd/enp3jEv83c2vVuRvNb9WxRl7gDTxicfKEL41NP7fbvh8crkP0pscpMhg06HRpx3QVoIt49A7+mjLPHXOxanCj0e7+3aQ9XOrbDS/9GZhlIM9Qui0EhBSTnWmbNX8ZWni5YtU9OEXqXPbnHabl1hhjfEfylejfMu/XmTwOjrgMjIrw0fW2CxHY30vyK3fy1V9Rx/SwN/PN3kZ8MfgCP15JBIRv07XLzxdRHAiAq/sYuJEkUQ/APfsfIqFfwPi952qmgDwgYmybYp+Xq8Ky7JT8CvY8A+lGyFAM0SJT+EgH8OtQSPlnmr+FEBZsO/PmlBP63djpKY8/LUQCY1MKgAldb2nidBz8kXJtzL1FJw+y5kByUkdJ7Ihc82+Ylf28lTtnTFwaNMppvjazibKRMcYSfxGPZJDAHG/zRC3l7I6R4t/faFranaMqkIuQPCq029KJL+pF7o81WlRX0LpbHdjImR7jOGUxNUAWU9UBoG3GUUaHZU6bAVrlIx+UVfrLMiuH1osIpudbxslBS3RFBsG2i66+W3ZjHMCaPnep5dP6q6Ys+f+h1u50ESfENA/DVWU1zh8cnOuzccuG8RDeu+JwtpUphlsrFFYDTunBM1/++5ccopbbNI8+qrkaOd3WhdVHzzTq1EL6GxQVRVvHePpUP+p5Su9LkLgQxK7pKZhBpZz0pAb1zl6U9ENJVxJEdDk/WCib3dF3mXW89IdNCtc3GH89MBfqg8p+1ahfZdx9rpbkZCOiCWcHDnzhniRBIye1RiS8O4t2uPUwj73R2QdmC0lMXPoJai6Lvn0EZrX6x4QwO/btwnc8jFkDzaXQF4/eCUADDpafVfrWP57ouj56AYYjbswQADMdVW9K6TUTkICNFWOx4h2ZPzvhaTSjtZ3yaaSPDeG+zzKx2JchQvtpgv1WjCSL23OetUT5gApi5jq+QoIPfXHcCIBHXH+Tb4eX80lgtkYVFja4tj/TJM0xE6wTaynolFI6eDZiUsk7T4XSx9lCxd4I6AU9A8BpACD34127Xclv6soT4VgM/JHofNJAFZsFowoAfRcngW76mW9RlNkM0kUP5QCchBkWXADUZOuAjcTX/7eVIUy0wYVHOykOc0TmxhS+SozdxLmmCJ0sKS7oGZJweTYOgJKhRpEc5rL0X7iMtr8cl7uXBIQrSWcyFmyV6M5R8nA3XBAXBV6I2+hj/SZ3 test@example.com"

func TestSSHKeysAlgo_MLDSAHybridKeyIsStrong(t *testing.T) {
	tests := []struct {
		name     string
		keyData  string
		expected bool
	}{
		{"ML-DSA hybrid key", mldsaPublicKey, true},
		{"type on the line does not match the key", "ssh-mldsa44-ed25519@openssh.com AAAAB3NzaC1yc2E= test", false},
		{"key blob is not base64", "ssh-mldsa44-ed25519@openssh.com !!! test", false},
		{"no key blob", "ssh-mldsa44-ed25519@openssh.com", false},
		{"ML-DSA hybrid key from OpenSSH 10.6", "ssh-mldsa44-ed25519 " + ssh2Blob("ssh-mldsa44-ed25519") + " test", true},
		{"unknown key type", "ssh-future@example.com " + ssh2Blob("ssh-future@example.com") + " test", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			osReadFileMock = func(string) ([]byte, error) { return []byte(tt.keyData), nil }
			assert.Equal(t, tt.expected, (&SSHKeysAlgo{}).isKeyStrong("dummy/path"))
		})
	}
}

// ssh2Blob returns the base64 of a key blob that only names its type.
func ssh2Blob(keyType string) string {
	line := string(ssh.MarshalAuthorizedKey(fakePublicKey{keyType}))
	return line[len(keyType)+1 : len(line)-1]
}

type fakePublicKey struct{ keyType string }

func (k fakePublicKey) Type() string { return k.keyType }
func (k fakePublicKey) Marshal() []byte {
	return ssh.Marshal(struct{ Type string }{k.keyType})
}
func (k fakePublicKey) Verify([]byte, *ssh.Signature) error { return nil }

// opensshPrivateKey builds the header of an OpenSSH private key file. The
// private part is left out: the checks only read the header.
func opensshPrivateKey(cipher, keyType string) []byte {
	header := ssh.Marshal(struct {
		Cipher     string
		KdfName    string
		KdfOptions string
		NumKeys    uint32
		PublicKey  []byte
		PrivateKey []byte
	}{cipher, "none", "", 1, ssh.Marshal(struct{ Type string }{keyType}), []byte("private")})
	return pem.EncodeToMemory(&pem.Block{
		Type:  "OPENSSH PRIVATE KEY",
		Bytes: append([]byte("openssh-key-v1\x00"), header...),
	})
}

func TestSSHKeys_MLDSAHybridKeyPassword(t *testing.T) {
	tests := []struct {
		name     string
		key      []byte
		expected bool
	}{
		{"ML-DSA key without a passphrase", opensshPrivateKey("none", "ssh-mldsa44-ed25519"), false},
		{"ML-DSA key with a passphrase", opensshPrivateKey("aes256-ctr", "ssh-mldsa44-ed25519"), true},
		{"experimental ML-DSA key without a passphrase", opensshPrivateKey("none", "ssh-mldsa44-ed25519@openssh.com"), false},
		{"security key stays protected", opensshPrivateKey("none", "sk-ssh-ed25519@openssh.com"), true},
		{"truncated key", []byte("-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEA\n-----END OPENSSH PRIVATE KEY-----\n"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sharedG.ReadFileMock = func(string) ([]byte, error) { return tt.key, nil }
			assert.Equal(t, tt.expected, (&SSHKeys{}).hasPassword("id_key"))
		})
	}
}

func TestOpensshPrivateKeyInfo(t *testing.T) {
	cipher, keyType, ok := opensshPrivateKeyInfo(opensshPrivateKey("none", "ssh-mldsa44-ed25519"))
	assert.True(t, ok)
	assert.Equal(t, "none", cipher)
	assert.Equal(t, "ssh-mldsa44-ed25519", keyType)

	for _, key := range [][]byte{nil, []byte("not a key"), pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte("x")})} {
		_, _, ok := opensshPrivateKeyInfo(key)
		assert.False(t, ok)
	}
}

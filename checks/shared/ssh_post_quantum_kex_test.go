package shared

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// OpenSSH 10 defaults
	kexOpenSSH10 = "mlkem768x25519-sha256,sntrup761x25519-sha512,sntrup761x25519-sha512@openssh.com," +
		"curve25519-sha256,curve25519-sha256@libssh.org,ecdh-sha2-nistp256,ecdh-sha2-nistp384"
	// OpenSSH 9.0 to 9.8 defaults
	kexOpenSSH9 = "sntrup761x25519-sha512@openssh.com,curve25519-sha256,curve25519-sha256@libssh.org,ecdh-sha2-nistp256"
	// Stock macOS 26 (OpenSSH 10.3p1) moves ecdh-sha2-nistp256 to the front
	kexMacOS26 = "ecdh-sha2-nistp256,mlkem768x25519-sha256,sntrup761x25519-sha512,sntrup761x25519-sha512@openssh.com," +
		"curve25519-sha256,curve25519-sha256@libssh.org,ecdh-sha2-nistp384"
	// "KexAlgorithms ^mlkem768x25519-sha256,sntrup761x25519-sha512@openssh.com" on stock macOS 26
	kexMacOS26Fixed = "mlkem768x25519-sha256,sntrup761x25519-sha512@openssh.com,ecdh-sha2-nistp256," +
		"sntrup761x25519-sha512,curve25519-sha256"
	// OpenSSH before 9.0
	kexClassical = "curve25519-sha256,curve25519-sha256@libssh.org,ecdh-sha2-nistp256,diffie-hellman-group14-sha256"
	// ML-KEM alone at the front still negotiates ecdh with servers that only know sntrup761
	kexMLKEMOnlyFirst = "mlkem768x25519-sha256,ecdh-sha2-nistp256,sntrup761x25519-sha512@openssh.com"
)

func kexConfig(kex string) string {
	return defaultSSHConfig + "kexalgorithms " + kex + "\nxkexalgorithms " + kexClassical + "\n"
}

func TestSSHPostQuantumKex_Metadata(t *testing.T) {
	kex := SSHPostQuantumKex{}
	assert.Equal(t, "SSH prefers post-quantum key exchange", kex.Name())
	assert.Equal(t, "d71104d6-3508-48b5-aae1-4b60e37ffde2", kex.UUID())
	assert.Equal(t, "SSH prefers post-quantum key exchange", kex.PassedMessage())
	assert.Equal(t, "SSH prefers classical key exchange", kex.FailedMessage())
	assert.Equal(t, "SSH prefers classical key exchange", kex.Status())
	assert.False(t, kex.RequiresRoot())
	assert.False(t, kex.Passed())
}

func TestSSHPostQuantumKex_Run(t *testing.T) {
	tests := []struct {
		name   string
		kex    string
		passed bool
		status string
	}{
		{"OpenSSH 10 defaults", kexOpenSSH10, true, "SSH prefers post-quantum key exchange"},
		{"OpenSSH 9 defaults", kexOpenSSH9, true, "SSH prefers post-quantum key exchange"},
		{"macOS 26 with the fix", kexMacOS26Fixed, true, "SSH prefers post-quantum key exchange"},
		{"only post-quantum", "mlkem768x25519-sha256", true, "SSH prefers post-quantum key exchange"},
		{"stock macOS 26", kexMacOS26, false, "KexAlgorithms prefers the classical ecdh-sha2-nistp256 for all hosts"},
		{"ML-KEM first, sntrup761 behind classical", kexMLKEMOnlyFirst, false,
			"KexAlgorithms prefers the classical ecdh-sha2-nistp256 for all hosts"},
		{"no post-quantum algorithm", kexClassical, false,
			"ssh offers no post-quantum key exchange, update OpenSSH to 9.0 or later"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kex := SSHPostQuantumKex{sshConfigFixture(kexConfig(tt.kex), nil)}
			require.NoError(t, kex.Run())
			assert.Equal(t, tt.passed, kex.Passed())
			assert.Equal(t, tt.status, kex.Status())
		})
	}
}

func TestSSHPostQuantumKex_RunResetsState(t *testing.T) {
	kex := SSHPostQuantumKex{sshConfigFixture(kexConfig(kexMacOS26), nil)}
	require.NoError(t, kex.Run())
	assert.False(t, kex.Passed())

	kex.RunCommand = func(string, ...string) (string, error) { return kexConfig(kexOpenSSH10), nil }
	require.NoError(t, kex.Run())
	assert.True(t, kex.Passed())
	assert.Equal(t, kex.PassedMessage(), kex.Status())
}

func TestSSHPostQuantumKex_Errors(t *testing.T) {
	failing := SSHPostQuantumKex{sshConfigFixture("", errors.New("exit status 255"))}
	assert.Error(t, failing.Run())
	assert.False(t, failing.Passed())
	assert.Contains(t, failing.Status(), "could not read the SSH client configuration")

	for _, output := range []string{defaultSSHConfig, defaultSSHConfig + "kexalgorithms \n", defaultSSHConfig + "Warning: kexalgorithms " + kexOpenSSH10} {
		missing := SSHPostQuantumKex{sshConfigFixture(output, nil)}
		assert.Error(t, missing.Run(), output)
		assert.False(t, missing.Passed(), output)
		assert.Equal(t, "ssh did not report KexAlgorithms", missing.Status(), output)
	}
}

func TestSSHPostQuantumKex_IsRunnable(t *testing.T) {
	installed := SSHPostQuantumKex{sshConfigFixture(kexConfig(kexOpenSSH10), nil)}
	assert.True(t, installed.IsRunnable())

	missing := SSHPostQuantumKex{sshClientConfig{
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
	}}
	assert.False(t, missing.IsRunnable())
	assert.Equal(t, "ssh is not installed", missing.Status())
}

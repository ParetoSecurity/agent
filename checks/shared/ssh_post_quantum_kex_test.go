package shared

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

func sshG(kex string) func() (string, error) {
	return func() (string, error) {
		return "host pareto-probe.invalid\r\nforwardagent no\nkexalgorithms " + kex + "\nxkexalgorithms " + kexClassical + "\n", nil
	}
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
		{"stock macOS 26", kexMacOS26, false, "SSH prefers the classical ecdh-sha2-nistp256 key exchange over post-quantum"},
		{"ML-KEM first, sntrup761 behind classical", kexMLKEMOnlyFirst, false,
			"SSH prefers the classical ecdh-sha2-nistp256 key exchange over post-quantum"},
		{"no post-quantum algorithm", kexClassical, false,
			"The SSH client offers no post-quantum key exchange, update OpenSSH to 9.0 or later"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := &SSHPostQuantumKex{SSHConfig: sshG(tt.kex)}
			require.NoError(t, check.Run())
			assert.Equal(t, tt.passed, check.Passed())
			assert.Equal(t, tt.status, check.Status())
		})
	}
}

func TestSSHPostQuantumKex_RunErrors(t *testing.T) {
	failing := &SSHPostQuantumKex{SSHConfig: func() (string, error) { return "", errors.New("ssh -G failed") }}
	assert.Error(t, failing.Run())
	assert.False(t, failing.Passed())
	assert.Equal(t, "Could not read the SSH client configuration", failing.Status())

	for _, output := range []string{"", "forwardagent no\n", "kexalgorithms \n", "Warning: kexalgorithms " + kexOpenSSH10} {
		missing := &SSHPostQuantumKex{SSHConfig: func() (string, error) { return output, nil }}
		assert.Error(t, missing.Run(), output)
		assert.False(t, missing.Passed(), output)
	}
}

func TestSSHPostQuantumKex_RunResetsState(t *testing.T) {
	check := &SSHPostQuantumKex{SSHConfig: sshG(kexMacOS26)}
	require.NoError(t, check.Run())
	assert.False(t, check.Passed())

	check.SSHConfig = sshG(kexOpenSSH10)
	require.NoError(t, check.Run())
	assert.True(t, check.Passed())
	assert.Equal(t, check.PassedMessage(), check.Status())
}

func TestSSHPostQuantumKex_IsRunnable(t *testing.T) {
	installed := &SSHPostQuantumKex{LookPath: func(string) (string, error) { return "/usr/bin/ssh", nil }}
	assert.True(t, installed.IsRunnable())

	missing := &SSHPostQuantumKex{LookPath: func(string) (string, error) { return "", exec.ErrNotFound }}
	assert.False(t, missing.IsRunnable())
	assert.Equal(t, "OpenSSH client is not installed", missing.Status())
}

func TestSSHPostQuantumKex_Metadata(t *testing.T) {
	check := &SSHPostQuantumKex{}
	assert.Equal(t, "SSH prefers post-quantum key exchange", check.Name())
	assert.Equal(t, "01f4364d-fb92-4c1c-9a5e-d6b7bf736c8d", check.UUID())
	assert.Equal(t, "SSH prefers post-quantum key exchange", check.PassedMessage())
	assert.Equal(t, "SSH prefers classical key exchange", check.FailedMessage())
	assert.Equal(t, "SSH prefers classical key exchange", check.Status())
	assert.False(t, check.RequiresRoot())
	assert.False(t, check.Passed())
}

func writeSSHConfig(t *testing.T, config string) string {
	t.Helper()
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skip("ssh is not installed")
	}
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte(config), 0o600))
	return path
}

func TestReadSSHClientConfig(t *testing.T) {
	output, err := readSSHClientConfig(writeSSHConfig(t, "Host work.example.com\n  KexAlgorithms diffie-hellman-group14-sha256\n"))
	require.NoError(t, err)

	list, ok := sshSetting(output, "kexalgorithms")
	require.True(t, ok)
	assert.NotEqual(t, "diffie-hellman-group14-sha256", list, "a Host block for another host must not apply")
}

func TestReadSSHClientConfig_AllHosts(t *testing.T) {
	output, err := readSSHClientConfig(writeSSHConfig(t, "Host *\n  KexAlgorithms diffie-hellman-group14-sha256\n"))
	require.NoError(t, err)

	check := &SSHPostQuantumKex{SSHConfig: func() (string, error) { return output, nil }}
	require.NoError(t, check.Run())
	assert.False(t, check.Passed())
}

func TestReadSSHClientConfig_MatchExecDoesNotRun(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "executed")
	command := "touch '" + marker + "'"
	included := filepath.Join(t.TempDir(), "included.conf")
	require.NoError(t, os.WriteFile(included, []byte("Match exec \""+command+"\"\n"), 0o600))

	configs := []string{
		"Match exec \"" + command + "\"\n  KexAlgorithms mlkem768x25519-sha256\n",
		"Match !exec \"" + command + "\"\n",
		"Match exec \"" + command + " &\"\n",
		"Include " + included + "\n",
	}
	for _, config := range configs {
		_, err := readSSHClientConfig(writeSSHConfig(t, config))
		assert.Error(t, err, config)
		assert.NoFileExists(t, marker, config)
	}
}

func TestReadSSHClientConfig_UnmatchedExecIsSkipped(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "executed")
	config := "Match host work.example.com exec \"touch '" + marker + "'\"\n  KexAlgorithms diffie-hellman-group14-sha256\n"
	_, err := readSSHClientConfig(writeSSHConfig(t, config))
	assert.NoError(t, err)
	assert.NoFileExists(t, marker)
}

func TestReadSSHClientConfig_InvalidConfig(t *testing.T) {
	_, err := readSSHClientConfig(writeSSHConfig(t, "Host *\n  FooBarBaz yes\n"))
	assert.Error(t, err)
}

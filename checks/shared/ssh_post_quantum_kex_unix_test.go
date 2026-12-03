//go:build unix

package shared

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

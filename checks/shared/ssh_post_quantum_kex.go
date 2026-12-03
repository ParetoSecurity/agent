package shared

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/caarlos0/log"

	sharedG "github.com/ParetoSecurity/agent/shared"
)

// sshNoShell is set as SHELL for ssh -G. ssh runs "Match exec" commands
// through $SHELL and exits with an error when it is not executable, so reading
// the configuration can never run a command from it.
const sshNoShell = "/nonexistent/paretosecurity-no-shell"

// postQuantumKexFamilies are the hybrid post-quantum key exchange families
// OpenSSH ships: ML-KEM (10.0 and later) and sntrup761 (9.0 and later).
var postQuantumKexFamilies = []string{"mlkem", "sntrup761"}

// SSHPostQuantumKex checks that the SSH client prefers a post-quantum key
// exchange over a classical one.
type SSHPostQuantumKex struct {
	passed bool
	status string

	// SSHConfig returns the output of ssh -G. Set it in tests.
	SSHConfig func() (string, error)
	// LookPath finds the ssh binary. Set it in tests.
	LookPath func(string) (string, error)
}

// Name returns the name of the check
func (f *SSHPostQuantumKex) Name() string {
	return "SSH prefers post-quantum key exchange"
}

func (f *SSHPostQuantumKex) lookPath(name string) (string, error) {
	if f.LookPath != nil {
		return f.LookPath(name)
	}
	return exec.LookPath(name)
}

func (f *SSHPostQuantumKex) sshConfig() (string, error) {
	if f.SSHConfig != nil {
		return f.SSHConfig()
	}
	return readSSHClientConfig("")
}

// readSSHClientConfig asks the SSH client how it would connect to a host that
// has no Host block of its own. ssh -G only prints the resolved configuration:
// it does not connect, and the probe host name is never looked up.
func readSSHClientConfig(configFile string) (string, error) {
	// A random name cannot match a Host block.
	probe := make([]byte, 8)
	if _, err := rand.Read(probe); err != nil {
		return "", err
	}
	args := []string{"-G", "-oCanonicalizeHostname=no", "pareto-probe-" + hex.EncodeToString(probe) + ".invalid"}
	if configFile != "" {
		args = append([]string{"-F", configFile}, args...)
	}

	cmd, done := sharedG.Command("ssh", args...)
	cmd.Env = append(os.Environ(), "SHELL="+sshNoShell, "LC_ALL=C")
	// Only stdout is read, so nothing ssh or the configuration prints to
	// stderr can be taken for a setting.
	output, err := cmd.Output()
	if err = done(err); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("ssh -G failed: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", fmt.Errorf("ssh -G failed: %w", err)
	}
	return string(output), nil
}

// sshSetting returns the value ssh -G printed for a lowercase option name.
func sshSetting(output, name string) (string, bool) {
	for _, line := range strings.Split(output, "\n") {
		key, value, found := strings.Cut(strings.TrimRight(line, "\r"), " ")
		if found && key == name && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value), true
		}
	}
	return "", false
}

func postQuantumKexFamily(algorithm string) string {
	for _, family := range postQuantumKexFamilies {
		if strings.HasPrefix(algorithm, family) {
			return family
		}
	}
	return ""
}

// evaluateKexAlgorithms reports whether a KexAlgorithms list prefers
// post-quantum key exchange. SSH uses the first algorithm in the client's list
// that the server also supports, so a classical algorithm ahead of a
// post-quantum one wins against nearly every server. Each family the client
// offers has to come before the first classical algorithm: servers running
// OpenSSH 9.0 to 9.8 only know sntrup761, so ML-KEM alone at the front still
// falls back to a classical exchange.
//
// offered is false when the list has no post-quantum algorithm at all, and
// classical names the first classical algorithm in the list.
func evaluateKexAlgorithms(list string) (passed bool, offered bool, classical string) {
	seen := map[string]bool{}
	preferred := map[string]bool{}
	for _, algorithm := range strings.Split(list, ",") {
		algorithm = strings.TrimSpace(algorithm)
		if algorithm == "" {
			continue
		}
		family := postQuantumKexFamily(algorithm)
		if family == "" {
			if classical == "" {
				classical = algorithm
			}
			continue
		}
		seen[family] = true
		if classical == "" {
			preferred[family] = true
		}
	}
	return len(seen) > 0 && len(seen) == len(preferred), len(seen) > 0, classical
}

// Run executes the check
func (f *SSHPostQuantumKex) Run() error {
	f.passed = false
	f.status = ""

	output, err := f.sshConfig()
	if err != nil {
		log.WithError(err).Warn("Failed to read the SSH client configuration")
		f.status = "Could not read the SSH client configuration"
		return err
	}

	list, ok := sshSetting(output, "kexalgorithms")
	if !ok {
		f.status = "Could not read the SSH client configuration"
		return errors.New("ssh -G did not print kexalgorithms")
	}

	passed, offered, classical := evaluateKexAlgorithms(list)
	f.passed = passed
	switch {
	case passed:
	case !offered:
		f.status = "The SSH client offers no post-quantum key exchange, update OpenSSH to 9.0 or later"
	default:
		f.status = "SSH prefers the classical " + classical + " key exchange over post-quantum"
	}
	return nil
}

// Passed returns the status of the check
func (f *SSHPostQuantumKex) Passed() bool {
	return f.passed
}

// IsRunnable returns whether the check can run: it needs the OpenSSH client.
func (f *SSHPostQuantumKex) IsRunnable() bool {
	if _, err := f.lookPath("ssh"); err != nil {
		f.status = "OpenSSH client is not installed"
		return false
	}
	return true
}

// UUID returns the UUID of the check
func (f *SSHPostQuantumKex) UUID() string {
	return "01f4364d-fb92-4c1c-9a5e-d6b7bf736c8d"
}

// PassedMessage returns the message to return if the check passed
func (f *SSHPostQuantumKex) PassedMessage() string {
	return "SSH prefers post-quantum key exchange"
}

// FailedMessage returns the message to return if the check failed
func (f *SSHPostQuantumKex) FailedMessage() string {
	return "SSH prefers classical key exchange"
}

// RequiresRoot returns whether the check requires root access
func (f *SSHPostQuantumKex) RequiresRoot() bool {
	return false
}

// Status returns the status of the check
func (f *SSHPostQuantumKex) Status() string {
	if f.Passed() {
		return f.PassedMessage()
	}
	if f.status != "" {
		return f.status
	}
	return f.FailedMessage()
}

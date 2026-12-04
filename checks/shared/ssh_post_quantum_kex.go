package shared

import (
	"errors"
	"strings"
)

// postQuantumKexFamilies are the hybrid post-quantum key exchange families
// OpenSSH ships: ML-KEM (9.9 and later) and sntrup761 (9.0 and later).
var postQuantumKexFamilies = []string{"mlkem", "sntrup761"}

// SSHPostQuantumKex makes sure that ssh prefers a post-quantum key exchange.
// Traffic recorded from a classical key exchange can be decrypted later, once that exchange is broken.
type SSHPostQuantumKex struct {
	sshClientConfig
}

// Name returns the name of the check.
func (k *SSHPostQuantumKex) Name() string {
	return "SSH prefers post-quantum key exchange"
}

func postQuantumKexFamily(algorithm string) string {
	for _, family := range postQuantumKexFamilies {
		if strings.HasPrefix(algorithm, family) {
			return family
		}
	}
	return ""
}

// evaluateKexAlgorithms reports if a KexAlgorithms list prefers post-quantum key exchange.
// ssh uses the first algorithm in the client's list that the server also supports,
// so a classical algorithm ahead of a post-quantum one wins against nearly every server.
// Each family the client offers has to come before the first classical algorithm:
// servers on OpenSSH 9.0 to 9.8 only know sntrup761, so ML-KEM alone at the front
// still falls back to a classical exchange.
//
// offered is false when the list has no post-quantum algorithm.
// classical is the first classical algorithm in the list.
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

// Run executes the check.
func (k *SSHPostQuantumKex) Run() error {
	settings, err := k.settings()
	if err != nil {
		k.passed = false
		k.status = err.Error()
		return err
	}
	value, ok := settings["kexalgorithms"]
	if !ok {
		k.passed = false
		k.status = "ssh did not report KexAlgorithms"
		return errors.New(k.status)
	}
	passed, offered, classical := evaluateKexAlgorithms(value)
	k.passed = passed
	switch {
	case passed:
		k.status = k.PassedMessage()
	case !offered:
		k.status = "ssh offers no post-quantum key exchange, update OpenSSH to 9.0 or later"
	default:
		k.status = "KexAlgorithms prefers the classical " + classical + " for all hosts"
	}
	return nil
}

// Passed returns true if the check passed.
func (k *SSHPostQuantumKex) Passed() bool {
	return k.passed
}

// IsRunnable returns true if the system has an ssh client.
func (k *SSHPostQuantumKex) IsRunnable() bool {
	if !k.hasSSH() {
		k.status = "ssh is not installed"
		return false
	}
	return true
}

// UUID returns the UUID of the check.
func (k *SSHPostQuantumKex) UUID() string {
	return "d71104d6-3508-48b5-aae1-4b60e37ffde2"
}

// PassedMessage returns the message to return if the check passed.
func (k *SSHPostQuantumKex) PassedMessage() string {
	return "SSH prefers post-quantum key exchange"
}

// FailedMessage returns the message to return if the check failed.
func (k *SSHPostQuantumKex) FailedMessage() string {
	return "SSH prefers classical key exchange"
}

// RequiresRoot returns true if the check needs root access.
func (k *SSHPostQuantumKex) RequiresRoot() bool {
	return false
}

// Status returns details for the current check state.
func (k *SSHPostQuantumKex) Status() string {
	if k.status != "" {
		return k.status
	}
	if k.Passed() {
		return k.PassedMessage()
	}
	return k.FailedMessage()
}

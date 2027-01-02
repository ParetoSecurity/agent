//go:build debug

package team

import (
	"testing"

	"github.com/ParetoSecurity/agent/shared"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestEnrollDeviceHostOverrideInDebugBuild(t *testing.T) {
	defer gock.Off()
	original := shared.Config
	defer func() { shared.Config = original }()

	gock.New("https://staging.example.com").
		Post("/api/v1/team/enroll").
		Reply(200).
		JSON(map[string]string{
			"auth": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ0ZWFtX2lkIjoidGVzdC10ZWFtLTEyMyIsInN1YiI6InVzZXJAZXhhbXBsZS5jb20ifQ.signature",
		})

	assert.NoError(t, EnrollDevice("test-invite-123", "https://staging.example.com"))
	assert.Equal(t, "https://staging.example.com", shared.Config.TeamAPI)
}

package shared

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLinkWindowURL(t *testing.T) {
	t.Run("invite ID cannot add parameters", func(t *testing.T) {
		u, err := url.Parse(LinkWindowURL("x&host=http://attacker.example.com", ""))
		assert.NoError(t, err)
		assert.Equal(t, url.Values{"inviteId": {"x&host=http://attacker.example.com"}}, u.Query())
	})

	t.Run("host cannot add parameters", func(t *testing.T) {
		u, err := url.Parse(LinkWindowURL("x", "https://a.example.com&inviteId=y"))
		assert.NoError(t, err)
		assert.Equal(t, url.Values{"inviteId": {"x"}, "host": {"https://a.example.com&inviteId=y"}}, u.Query())
	})

	t.Run("no invite ID", func(t *testing.T) {
		assert.Equal(t, "/", LinkWindowURL("", "https://a.example.com"))
	})
}

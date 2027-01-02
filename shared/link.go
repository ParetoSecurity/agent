package shared

import "net/url"

// LinkWindowURL returns the tray link window URL. Both values come from an
// external paretosecurity:// link, so they must be escaped.
func LinkWindowURL(inviteID, host string) string {
	if inviteID == "" {
		return "/"
	}
	query := url.Values{"inviteId": {inviteID}}
	if host != "" {
		query.Set("host", host)
	}
	return "/?" + query.Encode()
}

package webapi

import (
	"regexp"
)

// Example URL: https://campfire.onelink.me/eBr8?af_dp=campfire://&af_force_deeplink=true&deep_link_sub1=cj1jbHVicyZjPWI2MzJmYzhlLTBiNDEtNDlkZS1hZGUyLTIxYjBjZDgxZGI2OSZpPXRydWU=

// Regex matching urls like: https://campfire.onelink.me/ with query parameters
var clubURLRegex = regexp.MustCompile(`https://campfire\.onelink\.me/[a-zA-Z0-9]+(?:\?[^ ]*)?`)

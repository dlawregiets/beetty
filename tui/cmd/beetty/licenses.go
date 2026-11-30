package main

import (
	_ "embed"
	"io"
)

// thirdPartyNotices holds the license texts of the Go standard library and
// every module linked into beetty. scripts/third-party-notices.sh writes it.
//
//go:embed third_party_notices.txt
var thirdPartyNotices string

// printLicenses writes beetty's license and the third-party notices, for
// --licenses.
func printLicenses(w io.Writer) {
	_, _ = io.WriteString(w, thirdPartyNotices)
}

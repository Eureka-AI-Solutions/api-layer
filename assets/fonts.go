// Package assets embeds static binary assets compiled into the binary so they
// resolve identically under `go test ./...`, `go run .`, and inside the
// container image, regardless of the process working directory.
package assets

import _ "embed"

//go:embed fonts/NotoSans-Regular.ttf
var NotoSansRegular []byte

//go:embed fonts/NotoSans-Bold.ttf
var NotoSansBold []byte

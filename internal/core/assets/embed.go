// Package assets embeds the files shipped with the application.
package assets

import _ "embed"

// PlaceholderJPEG is the embedded placeholder cover rendered when an album has no cover art.
//
//go:embed placeholder.jpg
var PlaceholderJPEG []byte

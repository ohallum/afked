//go:build sponsorpreview

package sponsor

import _ "embed"

// Private partnership previews: never in public builds. The config file is
// not in the repository (.gitignore); a preview build copies it in first
// (scripts/preview-build.sh). Proposals stay private until approved.
//
//go:embed partner-preview.json
var previewJSON []byte

func init() { builtin, previewBuild = previewJSON, true }

package sponsor

// builtin is the config compiled into this build. Public builds: no
// sponsors (the sponsored slot's provider stays nil, as before). Preview
// builds (-tags sponsorpreview) set it from sponsors_preview.go.
var builtin = []byte(`{"enabled": false, "sponsors": []}`)

// previewBuild: this binary was built with -tags sponsorpreview.
var previewBuild = false

// PreviewBuild reports whether this is a private partnership-preview build.
func PreviewBuild() bool { return previewBuild }

// Builtin returns the compiled-in config.
func Builtin() Config {
	c, _ := Parse(builtin)
	return c
}

// embeddedFiles: logo files compiled into a private preview build.
var embeddedFiles = map[string][]byte{}

// Embedded returns a compiled-in file for a logo reference "embedded:<name>".
func Embedded(ref string) []byte {
	const pre = "embedded:"
	if len(ref) <= len(pre) || ref[:len(pre)] != pre {
		return nil
	}
	return embeddedFiles[ref[len(pre):]]
}

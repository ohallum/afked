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

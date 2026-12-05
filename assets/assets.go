// Package assets embeds static data that is shipped inside the executable:
// the configuration template and, later, the Material Design Icons bundle.
package assets

import _ "embed"

// ConfigTemplate is the commented sample written on the first run when
// config.yaml does not exist yet.
//
//go:embed config.template.yaml
var ConfigTemplate []byte

// MDI is the packed Material Design Icons set: <name>.svg files plus the
// upstream LICENSE and NOTICE. It is built by scripts/update-mdi.ps1.
//
//go:embed mdi.zip
var MDI []byte

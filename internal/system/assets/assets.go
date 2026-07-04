package assets

import (
	"embed"

	"go.leapkit.dev/core/assets"
)

//go:embed * controllers
var Files embed.FS

// Manager for the PathFor helper
var Manager = assets.NewManager(Files, "/public")

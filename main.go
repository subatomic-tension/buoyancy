package main

import (
	"embed"

	backend "buoyancy/backend/app"
)

// Wails embeds the built frontend from this root package. Go embed paths cannot
// reference files outside the package directory, so this directive stays beside
// the root go.mod while the application code lives in backend/.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	backend.Run(assets)
}

package theme_test

import (
	"testing"

	"github.com/fmind/go-claims"
	"github.com/fmind/go-claims/packages"
)

var modArchitecture = claims.Module{
	Title:       "Architecture",
	Description: "Strict one-way package layers keeping palette stdlib-only and embeds minimal.",
}

func TestArchPackageLayers(t *testing.T) {
	t.Parallel()

	modArchitecture.Test(t, claims.Spec{
		ID:          "ARCH-LAYERS",
		Title:       "Packages follow a strict one-way layer DAG",
		Description: "Production packages flow strictly downward from `cmd/theme` through `internal/cli` and `internal/theme` to `palette` and root `embed.go`, keeping `palette` free of external dependencies.",
		Tags:        []string{"architecture"},
	}, func(c *claims.C) {
		packages.Check(c, packages.Spec{
			Group: "packages",
			Title: "Package Architecture",
			ForbidExternal: []string{
				"palette",
			},
			Layers: []packages.Layer{
				{Level: 4, Name: "CLI Entrypoint", Packages: []string{"cmd/theme"}},
				{Level: 3, Name: "CLI Adapter", Packages: []string{"internal/cli"}},
				{Level: 2, Name: "Theme Engine", Packages: []string{"internal/theme"}},
				{Level: 1, Name: "Embedded Assets", Packages: []string{"."}},
				{Level: 0, Name: "Public Palette", Packages: []string{"palette"}},
			},
		})
	})
}

package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/screens"

	"inkgammon"
	"inkgammon/internal/application"
	"inkgammon/internal/ui/look"
)

// FR-066: About tells how strong the levels are, with room for all of it in both layouts.
func TestAbout(t *testing.T) {
	t.Parallel()
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkgammon.Manifest, Logo: inkgammon.Logo, Subtitle: application.Motto, Version: "1",
		Licence: inkgammon.Licence, Address: inkgammon.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	by := painters(t)
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		testkit.Golden(t, "about-"+string(l), deskkit.Less(by.For(l).Menu(nil).About(info.About)))
	}
}

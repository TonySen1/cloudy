package app

import (
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// explicitBadge is the small E by a song or an album NetEase marks
// explicit, as its own app marks them: the explicit version of an album
// and its clean one have the same cover, name and year (#87). Quiet, in
// the muted ink, a filled square with the letter cut out of it.
func explicitBadge(c *ui.Context, ink, under ui.Color, size float32) ui.Element {
	return ui.Box(c.Key("explicit")).Size(size, size).Shrink(0).Radius(3).Center().Background(ink.Alpha(0.75)).
		Label("Explicit").Tooltip("Explicit：含有不适合未成年人的内容").Children(func() {
		ui.Text(c, "E").FontSize(size * 0.72).FontWeight(800).TextColor(under).SingleLine()
	})
}

// coverBadge marks a song NetEase says is a cover of another's, in the
// words of its own app, naming the song it is of where NetEase knows it
// (#484). Outlined, as VIP is, in the muted ink: a fact, not a warning.
func coverBadge(c *ui.Context, tr *netease.Track, ink ui.Color) ui.Element {
	tip := "翻唱"
	if o := tr.OriginCredit(); o != "" {
		tip = "翻唱，原唱：" + o
	}
	return ui.Box(c.Key("cover-song")).Shrink(0).Padding(0, 4).Radius(3).Border(1, ink.Alpha(0.5)).
		Label(tip).Tooltip(tip).Children(func() {
		ui.Text(c, "翻唱").FontSize(9).FontWeight(800).TextColor(ink).SingleLine()
	})
}

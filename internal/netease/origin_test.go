package netease

import (
	"encoding/json"
	"testing"
)

// A song tells whether it is a cover, and of which song, as NetEase's search
// and details say: of 「晴天」, RyaVocal's names Jay Chou's, Lucky小爱's
// says nothing more, and 梁静茹's own is no cover (2026-12-09, #484).
func TestTracksTellCovers(t *testing.T) {
	var songs []Track
	err := json.Unmarshal([]byte(`[
		{"id":2668397359,"name":"晴天 (原唱 周杰伦)","ar":[{"name":"RyaVocal"}],"originCoverType":2,
		 "originSongSimpleData":{"songId":186016,"name":"晴天","artists":[{"id":6452,"name":"周杰伦"}]}},
		{"id":3465688742,"name":"晴天","ar":[{"name":"Lucky小爱"}],"originCoverType":2,"originSongSimpleData":null},
		{"id":254191,"name":"可惜不是你","ar":[{"name":"梁静茹"}],"originCoverType":1},
		{"id":3439604863,"name":"晴天（史詩版）","ar":[{"name":"EPX Music 4 Life"}],"originCoverType":0}
	]`), &songs)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		cover, original bool
		credit          string
	}{
		{true, false, "周杰伦《晴天》"},
		{true, false, ""},
		{false, true, ""},
		{false, false, ""},
	}
	for i, w := range want {
		tr := &songs[i]
		if tr.IsCover() != w.cover || tr.IsOriginal() != w.original || tr.OriginCredit() != w.credit {
			t.Errorf("%s: cover %v, original %v, credit %q", tr.Name, tr.IsCover(), tr.IsOriginal(), tr.OriginCredit())
		}
	}
}

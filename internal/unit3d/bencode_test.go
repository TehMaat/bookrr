package unit3d

import (
	"fmt"
	"testing"
)

func TestTorrentContent(t *testing.T) {
	one := "d8:announce20:http://example.org/a4:infod6:lengthi50083503234e4:name19:Film.E.2021-GRP.mkv12:piece lengthi16777216e6:pieces0:ee"
	name, files, err := TorrentContent([]byte(one))
	if err != nil || name != "Film.E.2021-GRP.mkv" || fmt.Sprint(files) != "[50083503234]" {
		t.Fatalf("one file: %q %v %v", name, files, err)
	}
	many := "d4:infod5:filesld6:lengthi4000000000e4:pathl10:Film.F.mkveed4:pathl4:Subs7:ita.srte6:lengthi1200eee4:name12:Film.F.2009-6:pieces0:ee"
	name, files, err = TorrentContent([]byte(many))
	if err != nil || name != "Film.F.2009-" || fmt.Sprint(files) != "[4000000000 1200]" {
		t.Fatalf("many files: %q %v %v", name, files, err)
	}
	for _, bad := range []string{"", "d4:infod6:lengthi1eee", "d4:infod5:filesli1ee4:name1:xee", "d4:infod5:filesld4:pathl1:xeee4:name1:xee"} {
		if _, _, err := TorrentContent([]byte(bad)); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

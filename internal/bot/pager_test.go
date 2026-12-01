package bot

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func TestPagerViewLayout(t *testing.T) {
	b := &Bot{ui: newUIRegistry()}
	render := func(int) discord.Embed { return discord.Embed{} }
	back := func(*Ix) {}

	// Several pages, export and Back: navigation + export on row 0, Back alone below.
	v := b.pagerView(pager{pages: 3, render: render, export: func() []exportMember { return nil },
		back: back, backLabel: "Back"}, 5, "en")
	rows := layoutOf(v)
	if len(rows) != 2 || len(rows[0]) != 5 || len(rows[1]) != 1 {
		t.Fatalf("want rows of 5 and 1 components, got %v", rows)
	}
	if rows[1][0]["label"] != "Back" {
		t.Errorf("second row should hold Back, got %v", rows[1][0])
	}
	for _, c := range rows[0] {
		if c["disabled"] == true {
			t.Errorf("navigation should be enabled with several pages, got %v", c)
		}
	}

	// One page, no export: four disabled navigation buttons, then Back.
	v = b.pagerView(pager{pages: 1, render: render, back: back, backLabel: "Back"}, 5, "en")
	rows = layoutOf(v)
	if len(rows) != 2 || len(rows[0]) != 4 || len(rows[1]) != 1 {
		t.Fatalf("want rows of 4 and 1 components, got %v", rows)
	}
	for _, c := range rows[0] {
		if c["disabled"] != true {
			t.Errorf("navigation should be disabled with one page, got %v", c)
		}
	}
}

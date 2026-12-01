package bot

import (
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"

	"lastseen/internal/db"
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

	// With a select menu (Inactive Members panel): buttons, select, then Back.
	v = b.pagerView(pager{pages: 2, render: render, export: func() []exportMember { return nil },
		back: back, backLabel: "Back", placeholder: "Pick", onSelect: back,
		options: inactiveDayOptions(14, 30, "en")}, 5, "en")
	rows = layoutOf(v)
	if len(rows) != 3 || len(rows[0]) != 5 || len(rows[1]) != 1 || len(rows[2]) != 1 {
		t.Fatalf("want rows of 5, 1 and 1 components, got %v", rows)
	}
	if rows[1][0]["type"] != 3.0 || rows[2][0]["label"] != "Back" {
		t.Errorf("want the select on row 2 and Back on row 3, got %v / %v", rows[1][0], rows[2][0])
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

func TestInactiveLine(t *testing.T) {
	loadRef(t) // loads the locales
	nick, seen := "Night_Owl", int64(1_700_000_000)
	when := fmtTS(seen, "R", "en")

	got := inactiveLine(&db.Member{Username: "owl_42", Nickname: &nick, LastSeen: &seen}, "en")
	if want := `• **Night\_Owl** (owl\_42) — last seen ` + when + "\n"; got != want {
		t.Errorf("with nickname: got %q, want %q", got, want)
	}
	if got := inactiveLine(&db.Member{Username: "owl"}, "en"); got != "• **owl** — never seen\n" {
		t.Errorf("never seen, no nickname: got %q", got)
	}

	// A full page of the longest names fits in an embed description.
	long := strings.Repeat("W", 32)
	line := inactiveLine(&db.Member{Username: long, Nickname: &long, LastSeen: &seen}, "pl")
	if n := len([]rune(line)) * listPageSize; n > 4096 {
		t.Errorf("a page of long names is %d characters, over the 4096 limit", n)
	}
}

func TestParticipationLinesEscapedAndCapped(t *testing.T) {
	loadRef(t) // loads the locales
	if got := participationLine(db.SegmentMember{Username: "mr_x_y"}, "en"); got != `• mr\_x\_y — never seen`+"\n" {
		t.Errorf("name not escaped: got %q", got)
	}

	// 15 escaped worst-case names would overflow a field; the cap trims
	// lines and counts them in "…and N more".
	name := strings.Repeat("_", 32)
	seen := int64(1_700_000_000)
	var lines []string
	for range 15 {
		lines = append(lines, participationLine(db.SegmentMember{Username: name, LastSeen: &seen}, "pl"))
	}
	if runeLen(strings.Join(lines, "")) <= 1024 {
		t.Fatal("test lines should overflow a field before capping")
	}
	got := cappedLines(lines, 40, "commands.stats_view.participation_more", "pl")
	if runeLen(got) > 1024 {
		t.Errorf("capped value is %d characters, over 1024", runeLen(got))
	}
	shown := strings.Count(got, "•")
	if want := t2("commands.stats_view.participation_more", "pl", 40-shown); !strings.HasSuffix(got, want) {
		t.Errorf("want it to end with %q, got %q", want, got)
	}

	// Short lists are left alone.
	if got := cappedLines(lines[:2], 2, "commands.stats_view.participation_more", "pl"); got != lines[0]+lines[1] {
		t.Errorf("short list changed: %q", got)
	}
}

func t2(key, lang string, count int) string { return t(key, lang, "count", count) }

func TestInactiveDayOptions(t *testing.T) {
	loadRef(t) // loads the locales
	values := func(opts []discord.StringSelectMenuOption) (vals []string, def, selected string) {
		for _, o := range opts {
			vals = append(vals, o.Value)
			if strings.Contains(o.Label, "default") {
				def = o.Value
			}
			if o.Default {
				selected = o.Value
			}
		}
		return
	}

	// The server's threshold is a preset: no extra option, just marked.
	vals, def, sel := values(inactiveDayOptions(30, 30, "en"))
	if strings.Join(vals, ",") != "7,14,30,60,90,180,365" || def != "30" || sel != "30" {
		t.Errorf("preset threshold: got %v default=%s selected=%s", vals, def, sel)
	}

	// A custom threshold is added in order; the shown one is selected.
	vals, def, sel = values(inactiveDayOptions(21, 90, "en"))
	if strings.Join(vals, ",") != "7,14,21,30,60,90,180,365" || def != "21" || sel != "90" {
		t.Errorf("custom threshold: got %v default=%s selected=%s", vals, def, sel)
	}
}

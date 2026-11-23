package bot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	disgobot "github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"

	"lastseen/internal/db"
	"lastseen/internal/logx"
)

// hookCaches runs hook at the nth role lookup; an enumeration makes one per
// member (members here have no roles but @everyone).
type hookCaches struct {
	cache.Caches
	lookups, at int
	hook        func()
}

func (c *hookCaches) Role(guildID, roleID snowflake.ID) (discord.Role, bool) {
	if c.lookups++; c.lookups == c.at {
		c.hook()
	}
	return c.Caches.Role(guildID, roleID)
}

// enumerate imports a 250-member guild, running event halfway through, and
// returns the stored members, whether positions were set, and the log.
func enumerate(t *testing.T, event func(c cache.Caches, d *db.DB)) (stored int, positions bool, log string) {
	t.Helper()
	const guild, members = snowflake.ID(1), 250
	dir := t.TempDir()
	d, err := db.Open(filepath.Join(dir, "t.db"), 2)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := logx.Setup(dir, logx.Info, 1); err != nil {
		t.Fatal(err)
	}
	defer logx.Close()

	caches := &hookCaches{Caches: cache.New(cache.WithCaches(cache.FlagsAll)), at: 100}
	caches.hook = func() { event(caches, d) }
	caches.AddGuild(discord.CacheGuild{Guild: discord.Guild{ID: guild, Name: "G"}, MemberCount: members})
	for i := range members {
		caches.AddMember(discord.Member{GuildID: guild, User: discord.User{ID: snowflake.ID(1000 + i), Username: "u"}})
	}
	d.AddGuild(int64(guild), "G", 10)

	b := &Bot{DB: d, Client: &disgobot.Client{Caches: caches}, statuses: newStatusCache(), OptedOut: newIDSet(nil)}
	tr := &Tracking{b: b, db: d, enumerating: map[int64]bool{}}
	tr.processGuildMembers(guild)

	logx.Close()
	raw, err := os.ReadFile(filepath.Join(dir, "bot.log"))
	if err != nil {
		t.Fatal(err)
	}
	return len(d.GetAllGuildMembers(int64(guild))), d.GuildPositionsInitialized(int64(guild)), string(raw)
}

func TestEnumerationCompletes(t *testing.T) {
	stored, positions, log := enumerate(t, func(cache.Caches, *db.DB) {})
	if stored != 250 || !positions || !strings.Contains(log, "added 250 members") {
		t.Errorf("stored %d, positions %v, log:\n%s", stored, positions, log)
	}
}

// Regression: the enumeration ran on after the bot left the guild, logging a
// foreign key error for every remaining member.
func TestEnumerationStopsWhenBotLeaves(t *testing.T) {
	stored, _, log := enumerate(t, func(c cache.Caches, d *db.DB) {
		c.RemoveGuild(1)
		c.RemoveMembersByGuildID(1)
		d.RemoveGuildData(1)
	})
	// The member being written when the guild was removed may still fail.
	if n := strings.Count(log, "Failed to add member"); stored != 0 || n > 1 {
		t.Errorf("stored %d, %d failed members", stored, n)
	}
	if strings.Contains(log, "Completed member enumeration") || strings.Contains(log, "positions-initialized") {
		t.Errorf("enumeration was not stopped, log:\n%s", log)
	}
}

// An outage also empties the cache, but the bot is still in the guild.
func TestEnumerationSurvivesOutage(t *testing.T) {
	stored, positions, log := enumerate(t, func(c cache.Caches, _ *db.DB) {
		c.SetGuildUnavailable(1, true)
		c.RemoveGuild(1)
		c.RemoveMembersByGuildID(1)
	})
	if stored != 250 || !positions {
		t.Errorf("stored %d, positions %v, log:\n%s", stored, positions, log)
	}
}

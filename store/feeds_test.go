package store

import (
	"testing"
	"time"

	"news-reader/model"
)

func TestDisabledFeedSkippedAndHiddenFromHomepage(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	st := New(db)
	if err := st.Seed(); err != nil {
		t.Fatal(err)
	}
	cats, err := st.ListCategories()
	if err != nil || len(cats) == 0 {
		t.Fatalf("categories: %v", err)
	}
	on, err := st.AddFeed(cats[0].ID, "On Feed", "https://example.test/on.xml")
	if err != nil {
		t.Fatal(err)
	}
	off, err := st.AddFeed(cats[0].ID, "Off Feed", "https://example.test/off.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateFeed(off.ID, off.CategoryID, off.Title, false); err != nil {
		t.Fatal(err)
	}

	enabled, err := st.EnabledFeeds()
	if err != nil {
		t.Fatal(err)
	}
	if len(enabled) != 1 || enabled[0].ID != on.ID {
		t.Fatalf("EnabledFeeds = %+v, want only %d", enabled, on.ID)
	}

	now := time.Now().UTC()
	if _, _, err := st.UpsertArticle(model.Article{FeedID: on.ID, GUID: "on-1", URL: "https://example.test/on/1", Title: "On story", PublishedAt: &now}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.UpsertArticle(model.Article{FeedID: off.ID, GUID: "off-1", URL: "https://example.test/off/1", Title: "Off story", PublishedAt: &now}); err != nil {
		t.Fatal(err)
	}

	home, err := st.HomepageArticles("top", 40)
	if err != nil {
		t.Fatal(err)
	}
	if len(home) != 1 || home[0].Title != "On story" {
		t.Fatalf("HomepageArticles = %+v, want only On story", home)
	}

	listed, err := st.ListArticles(0, false, 40)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Title != "On story" {
		t.Fatalf("ListArticles = %+v, want only On story", listed)
	}

	if err := st.UpdateFeed(off.ID, off.CategoryID, off.Title, true); err != nil {
		t.Fatal(err)
	}
	home, err = st.HomepageArticles("top", 40)
	if err != nil {
		t.Fatal(err)
	}
	if len(home) != 2 {
		t.Fatalf("after re-enable HomepageArticles len=%d, want 2", len(home))
	}
}

func TestCustomCategoryAndHomePins(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	st := New(db)
	if err := st.Seed(); err != nil {
		t.Fatal(err)
	}
	cats, err := st.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 7 || !cats[0].Builtin {
		t.Fatalf("seed categories: %+v", cats)
	}
	ai, err := st.AddCategory("Intelligence artificielle")
	if err != nil {
		t.Fatal(err)
	}
	if ai.Slug != "intelligence-artificielle" || ai.Builtin {
		t.Fatalf("custom category: %+v", ai)
	}
	if ai.Icon != "rss" {
		t.Fatalf("default icon: %q", ai.Icon)
	}
	if err := st.SetCategoryIcon(ai.ID, "ai"); err != nil {
		t.Fatal(err)
	}
	if updated, err := st.CategoryByID(ai.ID); err != nil || updated.Icon != "ai" {
		t.Fatalf("updated icon: %+v, %v", updated, err)
	}
	if err := st.SetCategoryIcon(ai.ID, "trash"); err == nil {
		t.Fatal("expected invalid icon to be rejected")
	}
	if err := st.SetCategoryIcon(cats[0].ID, "ai"); err == nil {
		t.Fatal("expected built-in icon change to fail")
	}
	if err := st.DeleteCategory(cats[0].ID); err == nil {
		t.Fatal("expected built-in delete to fail")
	}
	if _, err := st.SetHomePin("environment", true); err == nil {
		t.Fatal("expected pin limit")
	}
	if _, err := st.SetHomePin("gaming", false); err != nil {
		t.Fatal(err)
	}
	home, err := st.SetHomePin(ai.Slug, true)
	if err != nil {
		t.Fatal(err)
	}
	if home[len(home)-2] != ai.Slug {
		t.Fatalf("pinned custom category missing: %v", home)
	}
	if err := st.DeleteCategory(ai.ID); err != nil {
		t.Fatal(err)
	}
}

func TestCategoryIconMigration(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	st := New(db)
	if err := st.Seed(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`ALTER TABLE categories DROP COLUMN icon`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO categories(name, slug) VALUES('Custom feed', 'custom-feed')`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}
	if cat, err := st.CategoryBySlug("custom-feed"); err != nil || cat.Icon != "rss" {
		t.Fatalf("migrated category: %+v, %v", cat, err)
	}
	if cat, err := st.CategoryBySlug("environment"); err != nil || cat.Icon != "environment" {
		t.Fatalf("environment category: %+v, %v", cat, err)
	}
	cat, err := st.AddCategoryWithIcon("Custom news", "photography")
	if err != nil || cat.Icon != "photography" {
		t.Fatalf("created category: %+v, %v", cat, err)
	}
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}
	if cat, err := st.CategoryBySlug("custom-news"); err != nil || cat.Icon != "photography" {
		t.Fatalf("icon after migrating again: %+v, %v", cat, err)
	}
}

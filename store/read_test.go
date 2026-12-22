package store

import (
	"testing"
	"time"

	"news-reader/model"
)

func TestLastReadAndUnreadHeadlines(t *testing.T) {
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
	feed, err := st.AddFeed(cats[0].ID, "On Feed", "https://example.test/on.xml")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	id1, _, err := st.UpsertArticle(model.Article{FeedID: feed.ID, GUID: "a1", URL: "https://example.test/1", Title: "First story", PublishedAt: &now})
	if err != nil {
		t.Fatal(err)
	}
	later := now.Add(time.Minute)
	id2, _, err := st.UpsertArticle(model.Article{FeedID: feed.ID, GUID: "a2", URL: "https://example.test/2", Title: "Second story", PublishedAt: &later})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.LastReadArticle(); err != nil || ok {
		t.Fatalf("expected no last read, ok=%v err=%v", ok, err)
	}
	if err := st.SetReadPage(id1, 2, false); err != nil {
		t.Fatal(err)
	}
	got, ok, err := st.LastReadArticle()
	if err != nil || !ok || got.ID != id1 || got.Title != "First story" {
		t.Fatalf("last read = %+v ok=%v err=%v", got, ok, err)
	}
	heads, err := st.UnreadHeadlines(4, id1)
	if err != nil {
		t.Fatal(err)
	}
	if len(heads) != 1 || heads[0].ID != id2 {
		t.Fatalf("headlines = %+v, want only second story", heads)
	}
}

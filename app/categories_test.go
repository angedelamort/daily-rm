package app

import (
	"testing"

	"news-reader/store"
)

func TestPinnedCategoryUsesSelectedIcon(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	st := store.New(db)
	if err := st.Seed(); err != nil {
		t.Fatal(err)
	}
	cat, err := st.AddCategoryWithIcon("IA", "ai")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetHomePin("gaming", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetHomePin(cat.Slug, true); err != nil {
		t.Fatal(err)
	}
	if err := st.SetCategoryIcon(cat.ID, "programming"); err != nil {
		t.Fatal(err)
	}
	a := &App{Store: st}
	buttons := a.homeButtons("fr", st.LoadSettings())
	for _, button := range buttons {
		if button.ID == cat.Slug {
			if button.Icon != "programming" {
				t.Fatalf("unexpected pinned button: %+v", button)
			}
			return
		}
	}
	t.Fatalf("custom category missing from home buttons: %+v", buttons)
}

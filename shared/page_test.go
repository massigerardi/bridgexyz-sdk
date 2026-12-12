package shared_test

import (
	"encoding/json"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pageItem is a list item that embeds shared.Raw, as top-level items do.
type pageItem struct {
	shared.Raw
	ID string `json:"id"`
	X  int    `json:"x"`
}

// plainItem is a list item without shared.Raw.
type plainItem struct {
	ID string `json:"id"`
}

func TestPagePerItemRaw(t *testing.T) {
	body := `{"count":2,"data":[{"id":"a","x":1}, {"id":"b", "x":2}]}`
	var page shared.Page[pageItem]
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if page.Count != 2 {
		t.Errorf("Count = %d, want 2", page.Count)
	}
	if len(page.Data) != 2 {
		t.Fatalf("len(Data) = %d, want 2", len(page.Data))
	}
	if page.Data[0].ID != "a" || page.Data[0].X != 1 || page.Data[1].ID != "b" || page.Data[1].X != 2 {
		t.Errorf("Data = {%q %d} {%q %d}, want {a 1} {b 2}", page.Data[0].ID, page.Data[0].X, page.Data[1].ID, page.Data[1].X)
	}
	if got, want := string(page.Data[0].RawJSON()), `{"id":"a","x":1}`; got != want {
		t.Errorf("Data[0].RawJSON() = %s, want %s", got, want)
	}
	if got, want := string(page.Data[1].RawJSON()), `{"id":"b", "x":2}`; got != want {
		t.Errorf("Data[1].RawJSON() = %s, want %s", got, want)
	}
}

func TestPageWithoutRaw(t *testing.T) {
	var page shared.Page[plainItem]
	if err := json.Unmarshal([]byte(`{"count":1,"data":[{"id":"a"}]}`), &page); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if page.Count != 1 || len(page.Data) != 1 || page.Data[0].ID != "a" {
		t.Errorf("page = %+v, want Count 1 and one item with ID a", page)
	}
}

func TestPageEmpty(t *testing.T) {
	for _, body := range []string{`{"count":0,"data":[]}`, `{"count":0,"data":null}`, `{"count":0}`} {
		t.Run(body, func(t *testing.T) {
			var page shared.Page[pageItem]
			if err := json.Unmarshal([]byte(body), &page); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if len(page.Data) != 0 {
				t.Errorf("len(Data) = %d, want 0", len(page.Data))
			}
		})
	}
}

func TestPageFailedDecodeKeepsPage(t *testing.T) {
	oldItem := `{"id":"old","x":7}`
	for _, body := range []string{`{"count":1,"data":[{"id":5}]}`, `{"count":"1","data":[]}`, `{"count":1,"data":{}}`} {
		t.Run(body, func(t *testing.T) {
			var page shared.Page[pageItem]
			if err := json.Unmarshal([]byte(`{"count":1,"data":[`+oldItem+`]}`), &page); err != nil {
				t.Fatalf("Unmarshal old page: %v", err)
			}
			if err := json.Unmarshal([]byte(body), &page); err == nil {
				t.Fatal("Unmarshal error = nil, want an error")
			}
			if page.Count != 1 || len(page.Data) != 1 {
				t.Fatalf("Count = %d, len(Data) = %d, want 1 and 1", page.Count, len(page.Data))
			}
			if page.Data[0].ID != "old" || page.Data[0].X != 7 {
				t.Errorf("Data[0] = {%q %d}, want {old 7}", page.Data[0].ID, page.Data[0].X)
			}
			if got := string(page.Data[0].RawJSON()); got != oldItem {
				t.Errorf("Data[0].RawJSON() = %s, want %s", got, oldItem)
			}
		})
	}
}

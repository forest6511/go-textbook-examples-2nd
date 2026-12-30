package bookmark

import "testing"

// #region table
func TestSearch(t *testing.T) {
	list := []Bookmark{
		{ID: 1, Title: "Go公式", Tags: []string{"go", "web"}},
		{ID: 2, Title: "SQLite", Tags: []string{"db"}},
		{ID: 3, Title: "Go Playground", Tags: []string{"go"}},
	}
	tests := []struct {
		name string
		q    Query
		want []int64
	}{
		{"条件なし", Query{}, []int64{1, 2, 3}},
		{"タグ", Query{Tag: "go"}, []int64{1, 3}},
		{"題名の一部", Query{Text: "sql"}, []int64{2}},
		{"両方", Query{Tag: "go", Text: "play"}, []int64{3}},
		{"合うものが無い", Query{Tag: "rust"}, nil},
	}
	// #endregion
	// #region run
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Search(list, tt.q)
			if len(got) != len(tt.want) {
				t.Fatalf("%d 件, want %d 件", len(got), len(tt.want))
			}
			for i, b := range got {
				if b.ID != tt.want[i] {
					t.Errorf("%d 番目の ID = %d", i, b.ID)
				}
			}
		})
	}
}

// #endregion

package jwglxt

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// Both queries can contain the same teaching group. They answer different questions.
func TestExamCoursesOverlapSittings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("xnm") != "2026" || r.FormValue("xqm") != "3" || r.FormValue("kscx") != "1" ||
			r.URL.Query().Get("doType") != "query" || r.URL.Query().Get("gnmkdm") != "N358105" {
			t.Errorf("request lost term or exam scope")
		}
		row := map[string]string{"jxbmc": "example"}
		switch r.URL.Path {
		case "/kwgl/kscx_cxXsksxxIndex.html":
			row["kssj"] = "09:00-10:00"
		case "/kwgl/kscx_cxWpkskcList.html":
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"totalCount": 1, "items": []any{row}})
	}))
	defer srv.Close()
	client, err := New(srv.URL, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	params := url.Values{"kscx": {"1"}}
	for index, read := range []func(context.Context, Term, url.Values, int, int) (PagedResponse, error){client.Exams, client.ExamCourses} {
		page, err := read(context.Background(), Term{2026, 1}, params, 20, 1)
		if err != nil || len(page.Items) != 1 {
			t.Fatalf("query %d: %v, %v", index, page, err)
		}
		var row map[string]string
		if err := json.Unmarshal(page.Items[0], &row); err != nil {
			t.Fatal(err)
		}
		if row["jxbmc"] != "example" || (row["kssj"] != "") != (index == 0) {
			t.Fatalf("unexpected query %d result: %v", index, row)
		}
	}
	if len(params) != 1 {
		t.Fatal("shared filters were mutated")
	}
}

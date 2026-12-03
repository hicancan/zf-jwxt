package jwglxt

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestRoomFilterOptions(t *testing.T) {
	doc := `<!-- <select id="cdlb_id"></select> --><script>const s='<select id="cdlb_id"></select>'</script><select name="other"><option>private</option></select><select ID='cdlb_id'>
 <option value="">All</option><option value='007'>Audio &amp; media</option></select>
 <select name=cdejlb_id></select><select id="xqh_id"><option>Campus</option></select>`
	got, e := roomFilterOptions(doc)
	if e != nil {
		t.Fatal(e)
	}
	want := map[string][]RoomFilterOption{"cdlb_id": {{"", "All"}, {"007", "Audio & media"}}, "cdejlb_id": {}, "xqh_id": {{"Campus", "Campus"}}}
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("got %#v", got)
	}
	for _, bad := range []string{"<html>hello</html>", doc + `<select id="cdlb_id"></select>`} {
		if _, err := roomFilterOptions(bad); err == nil {
			t.Fatal("missing/ambiguous form accepted")
		}
	}
}
func TestRoomSubcategoryForm(t *testing.T) {
	for _, p := range []struct {
		body    string
		status  int
		valid   bool
		expired bool
	}{{"[]", 200, true, false}, {`[{"k":"001","other":1}]`, 200, true, false}, {"{}", 200, false, false}, {"null", 200, false, false}, {"login_slogin", 200, false, true}, {"denied", 403, false, false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != "/query/query_cxEjjxcdlbList.html" || r.URL.Query().Get("sscdlb_id") != "007 & test" || r.URL.Query().Get("cdyysfkj") != "1" {
				t.Errorf("bad request %s", r.URL.String())
			}
			w.WriteHeader(p.status)
			fmt.Fprint(w, p.body)
		}))
		c, _ := New(srv.URL, "", "", "")
		data, err := c.RoomSubcategories(context.Background(), "007 & test")
		srv.Close()
		if (err == nil) != p.valid || (p.valid && string(data) != p.body) || errors.Is(err, ErrSessionExpired) != p.expired {
			t.Fatalf("%+v returned %s, %v", p, data, err)
		}
	}
}

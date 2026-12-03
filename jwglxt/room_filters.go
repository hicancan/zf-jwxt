package jwglxt

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// RoomFilterOption is one value in the signed-in free-room form.
// The blank option (all choices) is kept. Codes are strings, including leading zeroes.
type RoomFilterOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// These are the server-rendered option/option-end pairs of this form, not a scraper
// for all form inputs. In particular, never include hidden session or account inputs.
var roomMarkup = regexp.MustCompile(`(?is)<!--.*?-->|<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>`)
var roomSelectTag = regexp.MustCompile(`(?is)<select\b([^>]*)>(.*?)</select\s*>`)
var roomOptionTag = regexp.MustCompile(`(?is)<option\b([^>]*)>(.*?)</option\s*>`)
var roomAttr = regexp.MustCompile(`(?is)(?:^|\s)([a-zA-Z_:][\w:.-]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>]+))`)
var roomTags = regexp.MustCompile(`<[^>]+>`)

func attr(s, key string) (string, bool) {
	for _, m := range roomAttr.FindAllStringSubmatch(s, -1) {
		if !strings.EqualFold(m[1], key) {
			continue
		}
		return html.UnescapeString(m[2] + m[3] + m[4]), true
	}
	return "", false
}

func roomFilterOptions(doc string) (map[string][]RoomFilterOption, error) {
	out := make(map[string][]RoomFilterOption)
	for _, m := range roomSelectTag.FindAllStringSubmatch(roomMarkup.ReplaceAllString(doc, ""), -1) {
		id, ok := attr(m[1], "id")
		if !ok {
			id, _ = attr(m[1], "name")
		}
		switch id {
		case "cdlb_id", "cdejlb_id", "xqh_id", "lh":
		default:
			continue
		}
		if _, already := out[id]; already {
			return nil, fmt.Errorf("jwglxt: duplicate room form control %s", id)
		}
		opts := []RoomFilterOption{}
		for _, e := range roomOptionTag.FindAllStringSubmatch(m[2], -1) {
			label := strings.Join(strings.Fields(html.UnescapeString(roomTags.ReplaceAllString(e[2], ""))), " ")
			v, ok := attr(e[1], "value")
			if !ok {
				v = label
			}
			opts = append(opts, RoomFilterOption{v, label})
		}
		out[id] = opts
	}
	if _, ok := out["cdlb_id"]; !ok {
		return nil, fmt.Errorf("jwglxt: no category control on the current free-room page")
	}
	return out, nil
}

// RoomFilters reads only the venue-related selects offered by the current account's
// normal free-room form. A filter dictionary is not an inventory of all venues.
func (c *Client) RoomFilters(ctx context.Context) (map[string][]RoomFilterOption, error) {
	page, err := c.GetPage(ctx, "/cdjy/cdjy_cxKxcdlb.html?gnmkdm="+freeRoomModule)
	if err != nil {
		return nil, err
	}
	return roomFilterOptions(page)
}

// RoomSubcategories uses the GET issued when the user changes the primary category.
// [] is a successful empty dictionary. Preserve all fields on returned options.
func (c *Client) RoomSubcategories(ctx context.Context, primary string) (json.RawMessage, error) {
	if strings.TrimSpace(primary) == "" {
		return nil, fmt.Errorf("jwglxt: a primary room category is required")
	}
	q := url.Values{"sscdlb_id": {primary}, "cdyysfkj": {"1"}}
	body, res, err := c.do(ctx, http.MethodGet, "/query/query_cxEjjxcdlbList.html?"+q.Encode(), nil, true)
	if err != nil {
		return nil, err
	}
	if res.StatusCode/100 == 3 || strings.Contains(body, "login_slogin") || strings.Contains(body, "login_getPublicKey") {
		return nil, ErrSessionExpired
	}
	if res.StatusCode == http.StatusUnauthorized {
		return nil, ErrSessionExpired
	}
	b := strings.TrimSpace(body)
	if res.StatusCode/100 != 2 || !json.Valid([]byte(b)) || !strings.HasPrefix(b, "[") {
		return nil, fmt.Errorf("jwglxt: subcategory lookup returned HTTP %d without a list", res.StatusCode)
	}
	return json.RawMessage(b), nil
}

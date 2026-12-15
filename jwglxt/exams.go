package jwglxt

import (
	"context"
	"net/url"
)

// Exams returns the personal sittings reported for the selected term and exam session.
func (c *Client) Exams(ctx context.Context, t Term, params url.Values, showCount, page int) (PagedResponse, error) {
	form := cloneValues(params)
	ApplyTerm(form, t)
	return c.PagedQuery(ctx, "/kwgl/kscx_cxXsksxxIndex.html?doType=query&gnmkdm=N358105", form, showCount, page)
}

// ExamCourses returns the Wpkskc list. The same teaching group may already
// have a sitting in Exams. This response alone cannot establish attendance,
// a cancellation, or whether a time has been assigned.
func (c *Client) ExamCourses(ctx context.Context, t Term, params url.Values, showCount, page int) (PagedResponse, error) {
	form := cloneValues(params)
	ApplyTerm(form, t)
	return c.PagedQuery(ctx, "/kwgl/kscx_cxWpkskcList.html?doType=query&gnmkdm=N358105", form, showCount, page)
}

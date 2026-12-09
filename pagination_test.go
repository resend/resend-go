package resend

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func ptrTo[T any](v T) *T { return &v }

// pagedHandler serves ids in pages, honoring `limit` and `after`, and records each query.
func pagedHandler(t *testing.T, ids []string, queries *[]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		*queries = append(*queries, r.URL.RawQuery)

		limit := len(ids)
		fmt.Sscanf(r.URL.Query().Get("limit"), "%d", &limit)
		start := 0
		if after := r.URL.Query().Get("after"); after != "" {
			for i, id := range ids {
				if id == after {
					start = i + 1
				}
			}
		}
		end := min(start+limit, len(ids))

		data := ""
		for i, id := range ids[start:end] {
			if i > 0 {
				data += ","
			}
			data += fmt.Sprintf(`{"id":%q}`, id)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"object":"list","has_more":%t,"data":[%s]}`, end < len(ids), data)
	}
}

func TestListAllWalksPagesWithAfter(t *testing.T) {
	setup()
	defer teardown()

	var queries []string
	mux.HandleFunc("/api-keys", pagedHandler(t, []string{"k1", "k2", "k3", "k4", "k5"}, &queries))

	var got []string
	for key, err := range client.ApiKeys.ListAll(&ListOptions{Limit: ptrTo(2)}) {
		assert.NoError(t, err)
		got = append(got, key.Id)
	}

	assert.Equal(t, []string{"k1", "k2", "k3", "k4", "k5"}, got)
	assert.Equal(t, []string{"limit=2", "after=k2&limit=2", "after=k4&limit=2"}, queries)
}

func TestListAllDefaultsLimitTo100AndStopsWhenNoMore(t *testing.T) {
	setup()
	defer teardown()

	var queries []string
	mux.HandleFunc("/domains", pagedHandler(t, []string{"d1", "d2"}, &queries))

	var got []string
	for domain, err := range client.Domains.ListAll(nil) {
		assert.NoError(t, err)
		got = append(got, domain.Id)
	}

	assert.Equal(t, []string{"d1", "d2"}, got)
	assert.Equal(t, []string{"limit=100"}, queries)
}

func TestListAllStopsOnBreak(t *testing.T) {
	setup()
	defer teardown()

	var queries []string
	mux.HandleFunc("/broadcasts", pagedHandler(t, []string{"b1", "b2", "b3"}, &queries))

	for range client.Broadcasts.ListAll(&ListOptions{Limit: ptrTo(1)}) {
		break
	}

	assert.Equal(t, []string{"limit=1"}, queries)
}

func TestListAllYieldsError(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/segments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		fmt.Fprint(w, `{"statusCode":422,"name":"validation_error","message":"bad limit"}`)
	})

	var errs []error
	for _, err := range client.Segments.ListAll(&ListOptions{Limit: ptrTo(500)}) {
		errs = append(errs, err)
	}

	assert.Len(t, errs, 1)
	assert.ErrorContains(t, errs[0], "bad limit")
}

func TestAudiencesListAllUsesSegments(t *testing.T) {
	setup()
	defer teardown()

	var queries []string
	mux.HandleFunc("/segments", pagedHandler(t, []string{"s1", "s2", "s3"}, &queries))

	var got []string
	for audience, err := range client.Audiences.ListAll(&ListOptions{Limit: ptrTo(2)}) {
		assert.NoError(t, err)
		got = append(got, audience.Id)
	}

	assert.Equal(t, []string{"s1", "s2", "s3"}, got)
	assert.Equal(t, []string{"limit=2", "after=s2&limit=2"}, queries)
}

func TestContactsListAllForSegment(t *testing.T) {
	setup()
	defer teardown()

	var queries []string
	mux.HandleFunc("/segments/seg_1/contacts", pagedHandler(t, []string{"c1", "c2", "c3"}, &queries))

	var got []string
	opts := &ListContactsOptions{SegmentId: "seg_1", Limit: ptrTo(2), After: ptrTo("ignored")}
	for contact, err := range client.Contacts.ListAll(opts) {
		assert.NoError(t, err)
		got = append(got, contact.Id)
	}

	assert.Equal(t, []string{"c1", "c2", "c3"}, got)
	assert.Equal(t, []string{"limit=2", "after=c2&limit=2"}, queries)
}

func TestListWithoutLimitStillSendsNoLimit(t *testing.T) {
	setup()
	defer teardown()

	var queries []string
	mux.HandleFunc("/api-keys", pagedHandler(t, []string{"k1", "k2"}, &queries))

	resp, err := client.ApiKeys.List()
	assert.NoError(t, err)
	assert.Len(t, resp.Data, 2)
	assert.Equal(t, []string{""}, queries)
}

package resend

import (
	"context"
	"errors"
	"iter"
	"net/http"
)

type SegmentsSvc interface {
	CreateWithContext(ctx context.Context, params *CreateSegmentRequest) (CreateSegmentResponse, error)
	Create(params *CreateSegmentRequest) (CreateSegmentResponse, error)
	ListWithOptions(ctx context.Context, options *ListOptions) (ListSegmentsResponse, error)
	ListWithContext(ctx context.Context) (ListSegmentsResponse, error)
	List() (ListSegmentsResponse, error)
	ListAllWithContext(ctx context.Context, options *ListOptions) iter.Seq2[Segment, error]
	ListAll(options *ListOptions) iter.Seq2[Segment, error]
	GetWithContext(ctx context.Context, segmentId string) (Segment, error)
	Get(segmentId string) (Segment, error)
	UpdateWithContext(ctx context.Context, segmentId string, params *UpdateSegmentRequest) (UpdateSegmentResponse, error)
	Update(segmentId string, params *UpdateSegmentRequest) (UpdateSegmentResponse, error)
	RemoveWithContext(ctx context.Context, segmentId string) (RemoveSegmentResponse, error)
	Remove(segmentId string) (RemoveSegmentResponse, error)
}

type SegmentsSvcImpl struct {
	client *Client
}

type CreateSegmentRequest struct {
	Name string `json:"name"`
}

type CreateSegmentResponse struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Object string `json:"object"`
}

type UpdateSegmentRequest struct {
	Name string `json:"name"`
}

type UpdateSegmentResponse struct {
	Id     string `json:"id"`
	Object string `json:"object"`
}

type RemoveSegmentResponse struct {
	Id      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type ListSegmentsResponse struct {
	Object  string    `json:"object"`
	Data    []Segment `json:"data"`
	HasMore bool      `json:"has_more"`
}

type Segment struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Object    string `json:"object"`
	CreatedAt string `json:"created_at"`
}

// CreateWithContext creates a new Segment entry based on the given params
// https://resend.com/docs/api-reference/segments/create-segment
func (s *SegmentsSvcImpl) CreateWithContext(ctx context.Context, params *CreateSegmentRequest) (CreateSegmentResponse, error) {
	path := "segments"

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateSegmentResponse{}, errors.New("[ERROR]: Failed to create Segments.Create request")
	}

	// Build response recipient obj
	segmentsResp := new(CreateSegmentResponse)

	// Send Request
	_, err = s.client.Perform(req, segmentsResp)

	if err != nil {
		return CreateSegmentResponse{}, err
	}

	return *segmentsResp, nil
}

// Create creates a new Segment entry based on the given params
// https://resend.com/docs/api-reference/segments/create-segment
func (s *SegmentsSvcImpl) Create(params *CreateSegmentRequest) (CreateSegmentResponse, error) {
	return s.CreateWithContext(context.Background(), params)
}

// ListWithOptions returns the list of all segments with pagination options
// https://resend.com/docs/api-reference/segments/list-segments
func (s *SegmentsSvcImpl) ListWithOptions(ctx context.Context, options *ListOptions) (ListSegmentsResponse, error) {
	path := "segments" + buildPaginationQuery(options)

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListSegmentsResponse{}, errors.New("[ERROR]: Failed to create Segments.List request")
	}

	segments := new(ListSegmentsResponse)

	// Send Request
	_, err = s.client.Perform(req, segments)

	if err != nil {
		return ListSegmentsResponse{}, err
	}

	return *segments, nil
}

// ListWithContext returns the list of all segments
// https://resend.com/docs/api-reference/segments/list-segments
//
// Deprecated: Calling Segments list without `limit` is deprecated. From March 9, 2027 the API
// requires `limit` and returns an error without it. Use ListWithOptions with a Limit (1-100),
// or ListAllWithContext to fetch every item. See https://resend.com/docs/api-reference/pagination
func (s *SegmentsSvcImpl) ListWithContext(ctx context.Context) (ListSegmentsResponse, error) {
	return s.ListWithOptions(ctx, nil)
}

// List returns the list of all segments
// https://resend.com/docs/api-reference/segments/list-segments
//
// Deprecated: Calling Segments list without `limit` is deprecated. From March 9, 2027 the API
// requires `limit` and returns an error without it. Use ListWithOptions with a Limit (1-100),
// or ListAll to fetch every item. See https://resend.com/docs/api-reference/pagination
func (s *SegmentsSvcImpl) List() (ListSegmentsResponse, error) {
	return s.ListWithContext(context.Background())
}

// ListAllWithContext returns an iterator over every segment, fetching pages of
// options.Limit items (100 by default) until there are no more. options.After and
// options.Before are ignored. If a request fails, the error is yielded and iteration stops.
// https://resend.com/docs/api-reference/pagination
func (s *SegmentsSvcImpl) ListAllWithContext(ctx context.Context, options *ListOptions) iter.Seq2[Segment, error] {
	return listAll(ctx, listAllLimit(options),
		func(ctx context.Context, opts *ListOptions) ([]Segment, bool, error) {
			resp, err := s.ListWithOptions(ctx, opts)
			return resp.Data, resp.HasMore, err
		},
		func(seg Segment) string { return seg.Id },
	)
}

// ListAll returns an iterator over every segment.
// See ListAllWithContext.
func (s *SegmentsSvcImpl) ListAll(options *ListOptions) iter.Seq2[Segment, error] {
	return s.ListAllWithContext(context.Background(), options)
}

// RemoveWithContext removes a given segment by id
// https://resend.com/docs/api-reference/segments/delete-segment
func (s *SegmentsSvcImpl) RemoveWithContext(ctx context.Context, segmentId string) (RemoveSegmentResponse, error) {
	path := "segments/" + segmentId

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return RemoveSegmentResponse{}, errors.New("[ERROR]: Failed to create Segment.Remove request")
	}

	resp := new(RemoveSegmentResponse)

	// Send Request
	_, err = s.client.Perform(req, resp)

	if err != nil {
		return RemoveSegmentResponse{}, err
	}

	return *resp, nil
}

// Remove removes a given segment entry by id
// https://resend.com/docs/api-reference/segments/delete-segment
func (s *SegmentsSvcImpl) Remove(segmentId string) (RemoveSegmentResponse, error) {
	return s.RemoveWithContext(context.Background(), segmentId)
}

// GetWithContext Retrieve a single segment.
// https://resend.com/docs/api-reference/segments/get-segment
func (s *SegmentsSvcImpl) GetWithContext(ctx context.Context, segmentId string) (Segment, error) {
	path := "segments/" + segmentId

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return Segment{}, errors.New("[ERROR]: Failed to create Segment.Get request")
	}

	segment := new(Segment)

	// Send Request
	_, err = s.client.Perform(req, segment)

	if err != nil {
		return Segment{}, err
	}

	return *segment, nil
}

// Get Retrieve a single segment.
// https://resend.com/docs/api-reference/segments/get-segment
func (s *SegmentsSvcImpl) Get(segmentId string) (Segment, error) {
	return s.GetWithContext(context.Background(), segmentId)
}

// UpdateWithContext updates a segment by id
// https://resend.com/docs/api-reference/segments/update-segment
func (s *SegmentsSvcImpl) UpdateWithContext(ctx context.Context, segmentId string, params *UpdateSegmentRequest) (UpdateSegmentResponse, error) {
	if segmentId == "" {
		return UpdateSegmentResponse{}, errors.New("[ERROR]: segmentId cannot be empty")
	}

	if params == nil || params.Name == "" {
		return UpdateSegmentResponse{}, errors.New("[ERROR]: Name cannot be empty")
	}

	path := "segments/" + segmentId

	req, err := s.client.NewRequest(ctx, http.MethodPatch, path, params)
	if err != nil {
		return UpdateSegmentResponse{}, errors.New("[ERROR]: Failed to create Segments.Update request")
	}

	segmentsResp := new(UpdateSegmentResponse)

	_, err = s.client.Perform(req, segmentsResp)

	if err != nil {
		return UpdateSegmentResponse{}, err
	}

	return *segmentsResp, nil
}

// Update updates a segment by id
// https://resend.com/docs/api-reference/segments/update-segment
func (s *SegmentsSvcImpl) Update(segmentId string, params *UpdateSegmentRequest) (UpdateSegmentResponse, error) {
	return s.UpdateWithContext(context.Background(), segmentId, params)
}

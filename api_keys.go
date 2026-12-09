package resend

import (
	"context"
	"iter"
	"net/http"
)

type CreateApiKeyRequest struct {
	Name       string `json:"name"`
	Permission string `json:"permission,omitempty"` // TODO: update permission to type
	DomainId   string `json:"domain_id,omitempty"`
}

type CreateApiKeyResponse struct {
	Id    string `json:"id"`
	Token string `json:"token"`
}

type ListApiKeysResponse struct {
	Object  string   `json:"object"`
	Data    []ApiKey `json:"data"`
	HasMore bool     `json:"has_more"`
}

type UpdateApiKeyRequest struct {
	Name string `json:"name"`
}

type UpdateApiKeyResponse struct {
	Object string `json:"object"`
	Id     string `json:"id"`
}

type ApiKey struct {
	Id         string  `json:"id"`
	Name       string  `json:"name"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
}

type ApiKeysSvc interface {
	CreateWithContext(ctx context.Context, params *CreateApiKeyRequest) (CreateApiKeyResponse, error)
	Create(params *CreateApiKeyRequest) (CreateApiKeyResponse, error)
	ListWithOptions(ctx context.Context, options *ListOptions) (ListApiKeysResponse, error)
	ListWithContext(ctx context.Context) (ListApiKeysResponse, error)
	List() (ListApiKeysResponse, error)
	ListAllWithContext(ctx context.Context, options *ListOptions) iter.Seq2[ApiKey, error]
	ListAll(options *ListOptions) iter.Seq2[ApiKey, error]
	RemoveWithContext(ctx context.Context, apiKeyId string) (bool, error)
	Remove(apiKeyId string) (bool, error)
	UpdateWithContext(ctx context.Context, apiKeyId string, params *UpdateApiKeyRequest) (UpdateApiKeyResponse, error)
	Update(apiKeyId string, params *UpdateApiKeyRequest) (UpdateApiKeyResponse, error)
}

type ApiKeysSvcImpl struct {
	client *Client
}

// CreateWithContext creates a new API Key based on the given params
// https://resend.com/docs/api-reference/api-keys/create-api-key
func (s *ApiKeysSvcImpl) CreateWithContext(ctx context.Context, params *CreateApiKeyRequest) (CreateApiKeyResponse, error) {
	path := "api-keys"

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateApiKeyResponse{}, ErrFailedToCreateApiKeysCreateRequest
	}

	// Build response recipient obj
	apiKeysResp := new(CreateApiKeyResponse)

	// Send Request
	_, err = s.client.Perform(req, apiKeysResp)

	if err != nil {
		return CreateApiKeyResponse{}, err
	}

	return *apiKeysResp, nil
}

// Create creates a new API Key based on the given params
func (s *ApiKeysSvcImpl) Create(params *CreateApiKeyRequest) (CreateApiKeyResponse, error) {
	return s.CreateWithContext(context.Background(), params)
}

// ListWithOptions list all API Keys in the project with pagination options
// https://resend.com/docs/api-reference/api-keys/list-api-keys
func (s *ApiKeysSvcImpl) ListWithOptions(ctx context.Context, options *ListOptions) (ListApiKeysResponse, error) {
	path := "api-keys" + buildPaginationQuery(options)

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListApiKeysResponse{}, ErrFailedToCreateApiKeysListRequest
	}

	// Build response recipient obj
	apiKeysResp := new(ListApiKeysResponse)

	// Send Request
	_, err = s.client.Perform(req, apiKeysResp)

	if err != nil {
		return ListApiKeysResponse{}, err
	}

	return *apiKeysResp, nil
}

// ListWithContext list all API Keys in the project
// https://resend.com/docs/api-reference/api-keys/list-api-keys
//
// Deprecated: Calling API Keys list without `limit` is deprecated. From March 9, 2027 the API
// requires `limit` and returns an error without it. Use ListWithOptions with a Limit (1-100),
// or ListAllWithContext to fetch every item. See https://resend.com/docs/api-reference/pagination
func (s *ApiKeysSvcImpl) ListWithContext(ctx context.Context) (ListApiKeysResponse, error) {
	return s.ListWithOptions(ctx, nil)
}

// List all API Keys in the project
//
// Deprecated: Calling API Keys list without `limit` is deprecated. From March 9, 2027 the API
// requires `limit` and returns an error without it. Use ListWithOptions with a Limit (1-100),
// or ListAll to fetch every item. See https://resend.com/docs/api-reference/pagination
func (s *ApiKeysSvcImpl) List() (ListApiKeysResponse, error) {
	return s.ListWithContext(context.Background())
}

// ListAllWithContext returns an iterator over every API Key in the project, fetching pages
// of options.Limit items (100 by default) until there are no more. options.After and
// options.Before are ignored. If a request fails, the error is yielded and iteration stops.
// https://resend.com/docs/api-reference/pagination
func (s *ApiKeysSvcImpl) ListAllWithContext(ctx context.Context, options *ListOptions) iter.Seq2[ApiKey, error] {
	return listAll(ctx, listAllLimit(options),
		func(ctx context.Context, opts *ListOptions) ([]ApiKey, bool, error) {
			resp, err := s.ListWithOptions(ctx, opts)
			return resp.Data, resp.HasMore, err
		},
		func(k ApiKey) string { return k.Id },
	)
}

// ListAll returns an iterator over every API Key in the project.
// See ListAllWithContext.
func (s *ApiKeysSvcImpl) ListAll(options *ListOptions) iter.Seq2[ApiKey, error] {
	return s.ListAllWithContext(context.Background(), options)
}

// RemoveWithContext deletes a given api key by id
// https://resend.com/docs/api-reference/api-keys/delete-api-key
func (s *ApiKeysSvcImpl) RemoveWithContext(ctx context.Context, apiKeyId string) (bool, error) {
	path := "api-keys/" + apiKeyId

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return false, ErrFailedToCreateApiKeysRemoveRequest
	}

	// Send Request
	_, err = s.client.Perform(req, nil)

	if err != nil {
		return false, err
	}

	return true, nil
}

// Remove deletes a given api key by id
func (s *ApiKeysSvcImpl) Remove(apiKeyId string) (bool, error) {
	return s.RemoveWithContext(context.Background(), apiKeyId)
}

// https://resend.com/docs/api-reference/api-keys/update-api-key
func (s *ApiKeysSvcImpl) UpdateWithContext(ctx context.Context, apiKeyId string, params *UpdateApiKeyRequest) (UpdateApiKeyResponse, error) {
	path := "api-keys/" + apiKeyId

	req, err := s.client.NewRequest(ctx, http.MethodPatch, path, params)
	if err != nil {
		return UpdateApiKeyResponse{}, ErrFailedToCreateApiKeysUpdateRequest
	}

	apiKeysResp := new(UpdateApiKeyResponse)
	_, err = s.client.Perform(req, apiKeysResp)
	if err != nil {
		return UpdateApiKeyResponse{}, err
	}

	return *apiKeysResp, nil
}

func (s *ApiKeysSvcImpl) Update(apiKeyId string, params *UpdateApiKeyRequest) (UpdateApiKeyResponse, error) {
	return s.UpdateWithContext(context.Background(), apiKeyId, params)
}

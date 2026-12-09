package resend

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
)

type ContactsSvc interface {
	Create(params *CreateContactRequest) (CreateContactResponse, error)
	CreateWithContext(ctx context.Context, params *CreateContactRequest) (CreateContactResponse, error)
	Get(options *GetContactOptions) (Contact, error)
	GetWithContext(ctx context.Context, options *GetContactOptions) (Contact, error)
	List(options *ListContactsOptions) (ListContactsResponse, error)
	ListWithContext(ctx context.Context, options *ListContactsOptions) (ListContactsResponse, error)
	ListAll(options *ListContactsOptions) iter.Seq2[Contact, error]
	ListAllWithContext(ctx context.Context, options *ListContactsOptions) iter.Seq2[Contact, error]
	Update(params *UpdateContactRequest) (UpdateContactResponse, error)
	UpdateWithContext(ctx context.Context, params *UpdateContactRequest) (UpdateContactResponse, error)
	Remove(options *RemoveContactOptions) (RemoveContactResponse, error)
	RemoveWithContext(ctx context.Context, options *RemoveContactOptions) (RemoveContactResponse, error)
}

type ContactsSvcImpl struct {
	client     *Client
	Topics     ContactTopicsSvc
	Segments   ContactSegmentsSvc
	Properties ContactPropertiesSvc
	Imports    ContactImportsSvc
}

// GetContactOptions contains parameters for retrieving a contact
type GetContactOptions struct {
	AudienceId string // Optional - omit for global contacts
	Id         string // Required - can be contact ID or email address
}

// ListContactsOptions contains parameters for listing contacts
type ListContactsOptions struct {
	AudienceId string  // Deprecated: Use SegmentId instead
	SegmentId  string  // Optional - filter contacts by segment ID
	Limit      *int    // Optional - number of results to return
	After      *string // Optional - cursor for pagination
	Before     *string // Optional - cursor for pagination
}

// RemoveContactOptions contains parameters for removing a contact
type RemoveContactOptions struct {
	AudienceId string // Optional - omit for global contacts
	Id         string // Required - can be contact ID or email address
}

// ContactSegmentRef is a minimal reference to a segment for embedding in CreateContactRequest
type ContactSegmentRef struct {
	Id string `json:"id"`
}

type CreateContactRequest struct {
	Email        string `json:"email"`
	AudienceId   string `json:"audience_id,omitempty"` // Deprecated: Optional, use Segments API for contact organization
	Unsubscribed bool   `json:"unsubscribed,omitempty"`
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	// Properties are custom key-value pairs for global contacts (when audience_id is omitted).
	// NOTE: Currently, the Resend API only accepts string values for properties.
	// Non-string values (numbers, booleans, etc.) will be rejected by the API with a validation error.
	// Example: Properties: map[string]any{"tier": "premium", "age": "30", "active": "true"}
	Properties map[string]any `json:"properties,omitempty"`
	// Segments is an array of segment IDs to add the contact to (when audience_id is omitted).
	// This field is only used when AudienceId is not set.
	Segments []ContactSegmentRef `json:"segments,omitempty"`
	// Topics is an array of topic subscriptions for the contact (when audience_id is omitted).
	// This field is only used when AudienceId is not set.
	Topics []TopicSubscriptionUpdate `json:"topics,omitempty"`
}

type UpdateContactRequest struct {
	Id           string `json:"id"`
	Email        string `json:"email,omitempty"`
	AudienceId   string `json:"audience_id,omitempty"` // Deprecated: Optional, use Segments API for contact organization
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	Unsubscribed bool   `json:"unsubscribed,omitempty"`
	// Properties are custom key-value pairs for global contacts (when audience_id is omitted).
	// NOTE: Currently, the Resend API only accepts string values for properties.
	// Non-string values (numbers, booleans, etc.) will be rejected by the API with a validation error.
	// Example: Properties: map[string]any{"tier": "premium", "age": "30", "active": "true"}
	Properties      map[string]any `json:"properties,omitempty"`
	unsubscribedSet bool           `json:"-"`
}

// SetUnsubscribed is required to send `unsubscribed: false` (resubscribe).
// A plain bool can't distinguish an explicit false from an unset field, so a
// directly assigned false is omitted to avoid resubscribing contacts on
// unrelated updates. Assigning Unsubscribed = true directly also works.
// Proper fix (a *bool field) needs a breaking change, so it waits for the next major version.
func (r *UpdateContactRequest) SetUnsubscribed(val bool) {
	r.Unsubscribed = val
	r.unsubscribedSet = true
}

type UpdateContactResponse struct {
	Object string `json:"object"`
	Id     string `json:"id"`
	// Deprecated: The API does not return a data object. Use Id instead. Only Data.Id is set.
	Data Contact `json:"data"`
	// Deprecated: The API does not return an error object. Errors are returned by Update.
	Error struct{} `json:"error"`
}

type CreateContactResponse struct {
	Object string `json:"object"`
	Id     string `json:"id"`
}

type RemoveContactResponse struct {
	Id      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type ListContactsResponse struct {
	Object  string    `json:"object"`
	Data    []Contact `json:"data"`
	HasMore bool      `json:"has_more"`
}

type ContactPropertyValue struct {
	Value any    `json:"value"` // string, number, or boolean, depending on Type
	Type  string `json:"type"`
}

type Contact struct {
	Id           string                          `json:"id"`
	Email        string                          `json:"email"`
	Object       string                          `json:"object"`
	FirstName    *string                         `json:"first_name"`
	LastName     *string                         `json:"last_name"`
	CreatedAt    string                          `json:"created_at"`
	Unsubscribed bool                            `json:"unsubscribed"`
	Properties   map[string]ContactPropertyValue `json:"properties,omitempty"` // Custom properties for global contacts, returned as {value, type} objects
}

// Create creates a new Contact based on the given params
// Supports both global contacts (without audience_id) and audience-specific contacts.
// Global contacts support custom properties while audience-specific contacts do not.
// https://resend.com/docs/api-reference/contacts/create-contact
func (s *ContactsSvcImpl) Create(params *CreateContactRequest) (CreateContactResponse, error) {
	return s.CreateWithContext(context.Background(), params)
}

// CreateWithContext creates a new Contact based on the given params with context
// Supports both global contacts (without audience_id) and audience-specific contacts.
// Global contacts support custom properties while audience-specific contacts do not.
// https://resend.com/docs/api-reference/contacts/create-contact
func (s *ContactsSvcImpl) CreateWithContext(ctx context.Context, params *CreateContactRequest) (CreateContactResponse, error) {
	if params == nil {
		return CreateContactResponse{}, errors.New("[ERROR]: params cannot be nil")
	}
	if params.AudienceId != "" && (len(params.Segments) > 0 || len(params.Topics) > 0) {
		return CreateContactResponse{}, errors.New("[ERROR]: `audience_id` is deprecated and cannot be used together with `segments` or `topics`.")
	}

	var path string
	if params.AudienceId != "" {
		// Audience-specific contact (legacy path, no properties support)
		path = "audiences/" + params.AudienceId + "/contacts"
	} else {
		// Global contact (supports properties)
		path = "contacts"
	}

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateContactResponse{}, errors.New("[ERROR]: Failed to create Contacts.Create request")
	}

	// Build response recipient obj
	contactsResp := new(CreateContactResponse)

	// Send Request
	_, err = s.client.Perform(req, contactsResp)

	if err != nil {
		return CreateContactResponse{}, err
	}

	return *contactsResp, nil
}

// List returns the list of all contacts
// If options.SegmentId is set, lists contacts in that segment.
// If options.AudienceId is set (legacy), lists contacts in that audience.
// Otherwise lists global contacts.
// Listing the contacts of a segment or audience without options.Limit is deprecated: from
// March 9, 2027 the API requires `limit` and returns an error without it. Pass Limit (1-100),
// or use ListAll to fetch every item. See https://resend.com/docs/api-reference/pagination
// https://resend.com/docs/api-reference/contacts/list-contacts
func (s *ContactsSvcImpl) List(options *ListContactsOptions) (ListContactsResponse, error) {
	return s.ListWithContext(context.Background(), options)
}

// ListWithContext returns the list of all contacts with context
// If options.SegmentId is set, lists contacts in that segment.
// If options.AudienceId is set (legacy), lists contacts in that audience.
// Otherwise lists global contacts.
// Listing the contacts of a segment or audience without options.Limit is deprecated: from
// March 9, 2027 the API requires `limit` and returns an error without it. Pass Limit (1-100),
// or use ListAllWithContext to fetch every item. See https://resend.com/docs/api-reference/pagination
// https://resend.com/docs/api-reference/contacts/list-contacts
func (s *ContactsSvcImpl) ListWithContext(ctx context.Context, options *ListContactsOptions) (ListContactsResponse, error) {
	if options == nil {
		options = &ListContactsOptions{}
	}

	var path string
	if options.SegmentId != "" {
		path = "segments/" + options.SegmentId + "/contacts"
	} else if options.AudienceId != "" {
		// Legacy: AudienceId uses the audiences endpoint
		path = "audiences/" + options.AudienceId + "/contacts"
	} else {
		// Global contacts
		path = "contacts"
	}

	// Build pagination query
	listOpts := &ListOptions{
		Limit:  options.Limit,
		After:  options.After,
		Before: options.Before,
	}
	path += buildPaginationQuery(listOpts)

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListContactsResponse{}, errors.New("[ERROR]: Failed to create Contacts.List request")
	}

	contacts := new(ListContactsResponse)

	// Send Request
	_, err = s.client.Perform(req, contacts)

	if err != nil {
		return ListContactsResponse{}, err
	}

	return *contacts, nil
}

// ListAllWithContext returns an iterator over every contact matching options (global contacts,
// or the contacts of options.SegmentId / options.AudienceId), fetching pages of options.Limit
// items (100 by default) until there are no more. options.After and options.Before are ignored.
// If a request fails, the error is yielded and iteration stops.
// https://resend.com/docs/api-reference/pagination
func (s *ContactsSvcImpl) ListAllWithContext(ctx context.Context, options *ListContactsOptions) iter.Seq2[Contact, error] {
	var filter ListContactsOptions
	var limit *int
	if options != nil {
		filter = ListContactsOptions{AudienceId: options.AudienceId, SegmentId: options.SegmentId}
		limit = options.Limit
	}
	return listAll(ctx, limit,
		func(ctx context.Context, opts *ListOptions) ([]Contact, bool, error) {
			page := filter
			page.Limit, page.After = opts.Limit, opts.After
			resp, err := s.ListWithContext(ctx, &page)
			return resp.Data, resp.HasMore, err
		},
		func(c Contact) string { return c.Id },
	)
}

// ListAll returns an iterator over every contact matching options.
// See ListAllWithContext.
func (s *ContactsSvcImpl) ListAll(options *ListContactsOptions) iter.Seq2[Contact, error] {
	return s.ListAllWithContext(context.Background(), options)
}

// Remove removes a contact
// If options.AudienceId is empty, removes a global contact. Otherwise removes an audience-specific contact.
// The options.Id field can be either a contact ID or email address.
// https://resend.com/docs/api-reference/contacts/delete-contact
func (s *ContactsSvcImpl) Remove(options *RemoveContactOptions) (RemoveContactResponse, error) {
	return s.RemoveWithContext(context.Background(), options)
}

// RemoveWithContext removes a contact with context
// If options.AudienceId is empty, removes a global contact. Otherwise removes an audience-specific contact.
// The options.Id field can be either a contact ID or email address.
// https://resend.com/docs/api-reference/contacts/delete-contact
func (s *ContactsSvcImpl) RemoveWithContext(ctx context.Context, options *RemoveContactOptions) (RemoveContactResponse, error) {
	if options == nil || options.Id == "" {
		return RemoveContactResponse{}, errors.New("[ERROR]: Id is required")
	}

	var path string
	if options.AudienceId != "" {
		// Audience-specific contact (legacy)
		path = "audiences/" + options.AudienceId + "/contacts/" + url.PathEscape(options.Id)
	} else {
		// Global contact
		path = "contacts/" + url.PathEscape(options.Id)
	}

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return RemoveContactResponse{}, errors.New("[ERROR]: Failed to create Contact.Remove request")
	}

	resp := new(RemoveContactResponse)

	// Send Request
	_, err = s.client.Perform(req, resp)

	if err != nil {
		return RemoveContactResponse{}, err
	}

	return *resp, nil
}

// Get retrieves a single contact.
// This method can be used to retrieve a contact by either its ID or email address.
// If options.AudienceId is empty, retrieves a global contact. Otherwise retrieves an audience-specific contact.
// https://resend.com/docs/api-reference/contacts/get-contact
func (s *ContactsSvcImpl) Get(options *GetContactOptions) (Contact, error) {
	return s.GetWithContext(context.Background(), options)
}

// GetWithContext retrieves a single contact with context.
// This method can be used to retrieve a contact by either its ID or email address.
// If options.AudienceId is empty, retrieves a global contact. Otherwise retrieves an audience-specific contact.
// https://resend.com/docs/api-reference/contacts/get-contact
func (s *ContactsSvcImpl) GetWithContext(ctx context.Context, options *GetContactOptions) (Contact, error) {
	if options == nil || options.Id == "" {
		return Contact{}, errors.New("[ERROR]: Id is required")
	}

	var path string
	if options.AudienceId != "" {
		// Audience-specific contact (legacy)
		path = "audiences/" + options.AudienceId + "/contacts/" + url.PathEscape(options.Id)
	} else {
		// Global contact
		path = "contacts/" + url.PathEscape(options.Id)
	}

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return Contact{}, errors.New("[ERROR]: Failed to create Contact.Get request")
	}

	contact := new(Contact)

	// Send Request
	_, err = s.client.Perform(req, contact)

	if err != nil {
		return Contact{}, err
	}

	return *contact, nil
}

// Update updates an existing Contact based on the given params
// Supports both global contacts (without audience_id) and audience-specific contacts.
// https://resend.com/docs/api-reference/contacts/update-contact
func (s *ContactsSvcImpl) Update(params *UpdateContactRequest) (UpdateContactResponse, error) {
	return s.UpdateWithContext(context.Background(), params)
}

// UpdateWithContext updates an existing Contact based on the given params with context
// Supports both global contacts (without audience_id) and audience-specific contacts.
// https://resend.com/docs/api-reference/contacts/update-contact
func (s *ContactsSvcImpl) UpdateWithContext(ctx context.Context, params *UpdateContactRequest) (UpdateContactResponse, error) {
	if params.Id == "" && params.Email == "" {
		return UpdateContactResponse{}, &MissingRequiredFieldsError{message: "[ERROR]: Missing `id` or `email` field."}
	}

	var val string
	if params.Id != "" {
		val = params.Id
	} else {
		val = params.Email
	}

	var path string
	if params.AudienceId != "" {
		// Audience-specific contact (legacy path)
		path = "audiences/" + params.AudienceId + "/contacts/" + url.PathEscape(val)
	} else {
		// Global contact
		path = "contacts/" + url.PathEscape(val)
	}

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPatch, path, params)
	if err != nil {
		return UpdateContactResponse{}, errors.New("[ERROR]: Failed to create Contacts.Update request")
	}

	// Build response recipient obj
	contactsResp := new(UpdateContactResponse)

	// Send Request
	_, err = s.client.Perform(req, contactsResp)

	if err != nil {
		return UpdateContactResponse{}, err
	}

	if contactsResp.Data.Id == "" {
		contactsResp.Data.Id = contactsResp.Id
	}

	return *contactsResp, nil
}

// Sends `unsubscribed` when it is true or was set via SetUnsubscribed, so a
// zero-value false doesn't resubscribe contacts on unrelated updates.
// This is marked to be fixed properly in the next major version, since the actual fix would
// require a breaking change
func (r UpdateContactRequest) MarshalJSON() ([]byte, error) {
	type Alias UpdateContactRequest
	aux := make(map[string]any)

	aux["id"] = r.Id
	if r.Email != "" {
		aux["email"] = r.Email
	}
	// Only include audience_id if provided (supports global contacts)
	if r.AudienceId != "" {
		aux["audience_id"] = r.AudienceId
	}
	if r.FirstName != "" {
		aux["first_name"] = r.FirstName
	}
	if r.LastName != "" {
		aux["last_name"] = r.LastName
	}
	if r.Unsubscribed || r.unsubscribedSet {
		aux["unsubscribed"] = r.Unsubscribed
	}
	// Include properties if provided (for global contacts)
	if len(r.Properties) > 0 {
		aux["properties"] = r.Properties
	}

	return json.Marshal(aux)
}

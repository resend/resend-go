package resend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type TlsOption = string

const (
	Enforced      TlsOption = "enforced"
	Opportunistic TlsOption = "opportunistic"
)

type RecordType = string

const (
	RecordTypeSPF         RecordType = "SPF"
	RecordTypeDKIM        RecordType = "DKIM"
	RecordTypeTracking    RecordType = "Tracking"
	RecordTypeTrackingCAA RecordType = "TrackingCAA"
)

type DomainStatus = string

const (
	DomainStatusPending           DomainStatus = "pending"
	DomainStatusVerified          DomainStatus = "verified"
	DomainStatusFailed            DomainStatus = "failed"
	DomainStatusNotStarted        DomainStatus = "not_started"
	DomainStatusPartiallyVerified DomainStatus = "partially_verified"
	DomainStatusPartiallyFailed   DomainStatus = "partially_failed"
)

type DomainRecordStatus = string

const (
	DomainRecordStatusPending         DomainRecordStatus = "pending"
	DomainRecordStatusVerified        DomainRecordStatus = "verified"
	DomainRecordStatusFailed          DomainRecordStatus = "failed"
	DomainRecordStatusTemporaryFailed DomainRecordStatus = "temporary_failure"
	DomainRecordStatusNotStarted      DomainRecordStatus = "not_started"
)

type DomainsSvc interface {
	CreateWithContext(ctx context.Context, params *CreateDomainRequest) (CreateDomainResponse, error)
	Create(params *CreateDomainRequest) (CreateDomainResponse, error)
	VerifyWithOptions(ctx context.Context, domainId string, options *VerifyDomainOptions) (bool, error)
	VerifyWithContext(ctx context.Context, domainId string) (bool, error)
	Verify(domainId string) (bool, error)
	ListWithOptions(ctx context.Context, options *ListOptions) (ListDomainsResponse, error)
	ListWithContext(ctx context.Context) (ListDomainsResponse, error)
	List() (ListDomainsResponse, error)
	GetWithContext(ctx context.Context, domainId string) (Domain, error)
	Get(domainId string) (Domain, error)
	GetConnectLinkWithContext(ctx context.Context, domainId string) (GetDomainConnectLinkResponse, error)
	GetConnectLink(domainId string) (GetDomainConnectLinkResponse, error)
	RemoveWithContext(ctx context.Context, domainId string) (bool, error)
	Remove(domainId string) (bool, error)
	UpdateWithContext(ctx context.Context, domainId string, params *UpdateDomainRequest) (Domain, error)
	Update(domainId string, params *UpdateDomainRequest) (Domain, error)
}

type DomainsSvcImpl struct {
	client *Client
}

type DomainCapabilityStatus = string

const (
	DomainCapabilityStatusEnabled  DomainCapabilityStatus = "enabled"
	DomainCapabilityStatusDisabled DomainCapabilityStatus = "disabled"
)

type DomainCapabilities struct {
	Sending   DomainCapabilityStatus `json:"sending,omitempty"`
	Receiving DomainCapabilityStatus `json:"receiving,omitempty"`
}

type CreateDomainRequest struct {
	Name                 string              `json:"name"`
	Region               string              `json:"region,omitempty"`
	CustomReturnPath     string              `json:"custom_return_path,omitempty"`
	TrackingSubdomain    string              `json:"tracking_subdomain,omitempty"`
	OpenTracking         *bool               `json:"open_tracking,omitempty"`
	ClickTracking        *bool               `json:"click_tracking,omitempty"`
	Capabilities         *DomainCapabilities `json:"capabilities,omitempty"`
	SubdomainsEnabled    *bool               `json:"subdomains_enabled,omitempty"`
	ReceiveThroughParent *bool               `json:"receive_through_parent,omitempty"`
}

type CreateDomainResponse struct {
	Id                string              `json:"id"`
	Name              string              `json:"name"`
	CreatedAt         string              `json:"created_at"`
	Status            string              `json:"status"`
	Records           []Record            `json:"records"`
	Region            string              `json:"region"`
	DnsProvider       string              `json:"dnsProvider"`
	OpenTracking      bool                `json:"open_tracking,omitempty"`
	ClickTracking     bool                `json:"click_tracking,omitempty"`
	TrackingSubdomain string              `json:"tracking_subdomain,omitempty"`
	Capabilities      *DomainCapabilities `json:"capabilities,omitempty"`
}

type ListDomainsResponse struct {
	Object  string   `json:"object"`
	Data    []Domain `json:"data"`
	HasMore bool     `json:"has_more"`
}

type UpdateDomainRequest struct {
	OpenTracking         bool      `json:"open_tracking,omitempty"`
	ClickTracking        bool      `json:"click_tracking,omitempty"`
	Tls                  TlsOption `json:"tls,omitempty"`
	TrackingSubdomain    string    `json:"tracking_subdomain,omitempty"`
	SubdomainsEnabled    bool      `json:"subdomains_enabled,omitempty"`
	openTrackingSet      bool      `json:"-"`
	clickTrackingSet     bool      `json:"-"`
	subdomainsEnabledSet bool      `json:"-"`
}

// SetSubdomainsEnabled explicitly sets the subdomains_enabled field, allowing false to be sent.
// Setting SubdomainsEnabled directly on the struct does not send false due to omitempty.
func (r *UpdateDomainRequest) SetSubdomainsEnabled(val bool) {
	r.SubdomainsEnabled = val
	r.subdomainsEnabledSet = true
}

// SetOpenTracking explicitly sets the open_tracking field, allowing false to be sent.
// Setting OpenTracking directly on the struct does not send false due to omitempty.
func (r *UpdateDomainRequest) SetOpenTracking(val bool) {
	r.OpenTracking = val
	r.openTrackingSet = true
}

// SetClickTracking explicitly sets the click_tracking field, allowing false to be sent.
// Setting ClickTracking directly on the struct does not send false due to omitempty.
func (r *UpdateDomainRequest) SetClickTracking(val bool) {
	r.ClickTracking = val
	r.clickTrackingSet = true
}

func (r UpdateDomainRequest) MarshalJSON() ([]byte, error) {
	aux := make(map[string]any)
	if r.openTrackingSet || r.OpenTracking {
		aux["open_tracking"] = r.OpenTracking
	}
	if r.clickTrackingSet || r.ClickTracking {
		aux["click_tracking"] = r.ClickTracking
	}
	if r.Tls != "" {
		aux["tls"] = r.Tls
	}
	if r.TrackingSubdomain != "" {
		aux["tracking_subdomain"] = r.TrackingSubdomain
	}
	if r.subdomainsEnabledSet || r.SubdomainsEnabled {
		aux["subdomains_enabled"] = r.SubdomainsEnabled
	}
	return json.Marshal(aux)
}

type Domain struct {
	Id                string              `json:"id,omitempty"`
	Object            string              `json:"object,omitempty"`
	Name              string              `json:"name,omitempty"`
	CreatedAt         string              `json:"created_at,omitempty"`
	Status            string              `json:"status,omitempty"`
	Region            string              `json:"region,omitempty"`
	Records           []Record            `json:"records,omitempty"`
	OpenTracking      bool                `json:"open_tracking,omitempty"`
	ClickTracking     bool                `json:"click_tracking,omitempty"`
	TrackingSubdomain string              `json:"tracking_subdomain,omitempty"`
	Capabilities      *DomainCapabilities `json:"capabilities,omitempty"`
}

type DomainConnectLinkPurpose = string

const (
	DomainConnectLinkPurposeMail     DomainConnectLinkPurpose = "mail"
	DomainConnectLinkPurposeTracking DomainConnectLinkPurpose = "tracking"
)

type DomainConnectLink struct {
	Purpose DomainConnectLinkPurpose `json:"purpose"`
	Url     string                   `json:"url"`
}

// GetDomainConnectLinkResponse is returned by Domains.GetConnectLink.
// DnsProvider and Links are only set when Supported is true.
type GetDomainConnectLinkResponse struct {
	Object      string              `json:"object"`
	Supported   bool                `json:"supported"`
	DnsProvider string              `json:"dns_provider,omitempty"`
	Links       []DomainConnectLink `json:"links,omitempty"`
}

type Record struct {
	Record   RecordType  `json:"record"`
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Ttl      string      `json:"ttl"`
	Status   string      `json:"status"`
	Value    string      `json:"value"`
	Priority json.Number `json:"priority,omitempty"`
}

// UpdateWithContext updates an existing Domain entry based on the given params
// https://resend.com/docs/api-reference/domains/update-domain
func (s *DomainsSvcImpl) UpdateWithContext(ctx context.Context, domainId string, params *UpdateDomainRequest) (Domain, error) {
	path := "domains/" + domainId

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPatch, path, params)
	if err != nil {
		return Domain{}, errors.New("[ERROR]: Failed to create Domains.Update request")
	}

	domainUpdatedResp := new(Domain)

	// Send Request
	_, err = s.client.Perform(req, domainUpdatedResp)

	if err != nil {
		return Domain{}, err
	}

	return *domainUpdatedResp, nil
}

// Update is a wrapper around UpdateWithContext
func (s *DomainsSvcImpl) Update(domainId string, params *UpdateDomainRequest) (Domain, error) {
	return s.UpdateWithContext(context.Background(), domainId, params)
}

// CreateWithContext creates a new Domain entry based on the given params
// https://resend.com/docs/api-reference/domains/create-domain
func (s *DomainsSvcImpl) CreateWithContext(ctx context.Context, params *CreateDomainRequest) (CreateDomainResponse, error) {
	path := "domains"

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateDomainResponse{}, errors.New("[ERROR]: Failed to create Domains.Create request")
	}

	// Build response recipient obj
	domainsResp := new(CreateDomainResponse)

	// Send Request
	_, err = s.client.Perform(req, domainsResp)

	if err != nil {
		return CreateDomainResponse{}, err
	}

	return *domainsResp, nil
}

// Create creates a new Domain entry based on the given params
// https://resend.com/docs/api-reference/domains/create-domain
func (s *DomainsSvcImpl) Create(params *CreateDomainRequest) (CreateDomainResponse, error) {
	return s.CreateWithContext(context.Background(), params)
}

type VerifyDomainScope = string

const (
	VerifyDomainScopeForge VerifyDomainScope = "forge"
)

// VerifyDomainOptions limits which records a domain verification checks.
type VerifyDomainOptions struct {
	// Scope limits the check to specific records. Pass
	// []VerifyDomainScope{VerifyDomainScopeForge} to verify only the Forge
	// record and leave the other records untouched; this requires Forge to be
	// enabled on the domain. When omitted, all records are checked.
	Scope []VerifyDomainScope `json:"scope,omitempty"`
}

// VerifyWithOptions verifies a given domain Id, optionally limiting the check
// to specific records
// https://resend.com/docs/api-reference/domains/verify-domain
func (s *DomainsSvcImpl) VerifyWithOptions(ctx context.Context, domainId string, options *VerifyDomainOptions) (bool, error) {
	path := "domains/" + domainId + "/verify"

	var params any
	if options != nil && len(options.Scope) > 0 {
		params = options
	}

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return false, errors.New("[ERROR]: Failed to create Domains.Verify request")
	}

	// Send Request
	_, err = s.client.Perform(req, nil)

	if err != nil {
		return false, err
	}

	return true, nil
}

// VerifyWithContext verifies a given domain Id
// https://resend.com/docs/api-reference/domains/verify-domain
func (s *DomainsSvcImpl) VerifyWithContext(ctx context.Context, domainId string) (bool, error) {
	return s.VerifyWithOptions(ctx, domainId, nil)
}

// Verify verifies a given domain Id
// https://resend.com/docs/api-reference/domains/verify-domain
func (s *DomainsSvcImpl) Verify(domainId string) (bool, error) {
	return s.VerifyWithContext(context.Background(), domainId)
}

// ListWithOptions returns the list of all domains with pagination options
// https://resend.com/docs/api-reference/domains/list-domains
func (s *DomainsSvcImpl) ListWithOptions(ctx context.Context, options *ListOptions) (ListDomainsResponse, error) {
	path := "domains" + buildPaginationQuery(options)

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListDomainsResponse{}, errors.New("[ERROR]: Failed to create Domains.List request")
	}

	domains := new(ListDomainsResponse)

	// Send Request
	_, err = s.client.Perform(req, domains)

	if err != nil {
		return ListDomainsResponse{}, err
	}

	return *domains, nil
}

// ListWithContext returns the list of all domains
// https://resend.com/docs/api-reference/domains/list-domains
//
// From March 9, 2027, this returns only the first 20 items (check HasMore) instead of every item.
// Use ListWithOptions with a Limit and page with After.
// See https://resend.com/docs/api-reference/pagination
func (s *DomainsSvcImpl) ListWithContext(ctx context.Context) (ListDomainsResponse, error) {
	return s.ListWithOptions(ctx, nil)
}

// List returns the list of all domains
// https://resend.com/docs/api-reference/domains/list-domains
//
// From March 9, 2027, this returns only the first 20 items (check HasMore) instead of every item.
// Use ListWithOptions with a Limit and page with After.
// See https://resend.com/docs/api-reference/pagination
func (s *DomainsSvcImpl) List() (ListDomainsResponse, error) {
	return s.ListWithContext(context.Background())
}

// RemoveWithContext removes a given domain entry by id
// https://resend.com/docs/api-reference/domains/delete-domain
func (s *DomainsSvcImpl) RemoveWithContext(ctx context.Context, domainId string) (bool, error) {
	path := "domains/" + domainId

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return false, errors.New("[ERROR]: Failed to create Domains.Remove request")
	}

	// Send Request
	_, err = s.client.Perform(req, nil)

	if err != nil {
		return false, err
	}

	return true, nil
}

// Remove removes a given domain entry by id
// https://resend.com/docs/api-reference/domains/delete-domain
func (s *DomainsSvcImpl) Remove(domainId string) (bool, error) {
	return s.RemoveWithContext(context.Background(), domainId)
}

// GetWithContext retrieves a domain object
// https://resend.com/docs/api-reference/domains/get-domain
func (s *DomainsSvcImpl) GetWithContext(ctx context.Context, domainId string) (Domain, error) {
	path := "domains/" + domainId

	// Prepare request
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return Domain{}, errors.New("[ERROR]: Failed to create Domains.Get request")
	}

	domain := new(Domain)

	// Send Request
	_, err = s.client.Perform(req, domain)

	if err != nil {
		return Domain{}, err
	}

	return *domain, nil
}

// Get retrieves a domain object
// https://resend.com/docs/api-reference/domains/get-domain
func (s *DomainsSvcImpl) Get(domainId string) (Domain, error) {
	return s.GetWithContext(context.Background(), domainId)
}

// GetConnectLinkWithContext retrieves the Domain Connect links that set up the
// domain's DNS records at its DNS provider, when the provider supports it
// https://resend.com/docs/api-reference/domains/get-domain-connect-link
func (s *DomainsSvcImpl) GetConnectLinkWithContext(ctx context.Context, domainId string) (GetDomainConnectLinkResponse, error) {
	path := "domains/" + domainId + "/connect-link"

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetDomainConnectLinkResponse{}, ErrFailedToCreateDomainsGetConnectLinkRequest
	}

	link := new(GetDomainConnectLinkResponse)
	_, err = s.client.Perform(req, link)
	if err != nil {
		return GetDomainConnectLinkResponse{}, err
	}

	return *link, nil
}

// GetConnectLink retrieves the Domain Connect links that set up the domain's
// DNS records at its DNS provider, when the provider supports it
// https://resend.com/docs/api-reference/domains/get-domain-connect-link
func (s *DomainsSvcImpl) GetConnectLink(domainId string) (GetDomainConnectLinkResponse, error) {
	return s.GetConnectLinkWithContext(context.Background(), domainId)
}

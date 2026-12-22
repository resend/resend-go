package resend

import (
	"context"
	"net/http"
	"net/url"
)

type SecurityCheckId = string

const (
	SecurityCheckIdTeamMfaRequired         SecurityCheckId = "team.mfa_required"
	SecurityCheckIdTeamOwnerRatio          SecurityCheckId = "team.owner_ratio"
	SecurityCheckIdMembersMfaEnabled       SecurityCheckId = "members.mfa_enabled"
	SecurityCheckIdMembersRecentlySignedIn SecurityCheckId = "members.recently_signed_in"
	SecurityCheckIdApiKeysRecentlyUsed     SecurityCheckId = "api_keys.recently_used"
	SecurityCheckIdApiKeysLeastPrivilege   SecurityCheckId = "api_keys.least_privilege"
	SecurityCheckIdOAuthGrantsRecentlyUsed SecurityCheckId = "oauth_grants.recently_used"
	SecurityCheckIdSdksUpToDate            SecurityCheckId = "sdks.up_to_date"
)

type SecurityCheckSeverity = string

const (
	SecurityCheckSeverityHigh   SecurityCheckSeverity = "high"
	SecurityCheckSeverityMedium SecurityCheckSeverity = "medium"
	SecurityCheckSeverityLow    SecurityCheckSeverity = "low"
)

type SecurityCheckStatus = string

const (
	SecurityCheckStatusPassed  SecurityCheckStatus = "passed"
	SecurityCheckStatusFailed  SecurityCheckStatus = "failed"
	SecurityCheckStatusUnknown SecurityCheckStatus = "unknown"
)

// SecurityCheckFinding is one thing that makes a check fail.
// Object is "api_key", "oauth_grant" or "sdk_version". LatestVersion,
// ApiKeyNames and CallerCount are only set on "sdk_version", and are nil
// there for a result saved before the check recorded them.
type SecurityCheckFinding struct {
	Object        string   `json:"object"`
	Id            string   `json:"id"`
	Name          string   `json:"name"`
	LatestVersion *string  `json:"latest_version,omitempty"`
	ApiKeyNames   []string `json:"api_key_names,omitempty"`
	CallerCount   *int     `json:"caller_count,omitempty"`
}

type SecurityCheck struct {
	Object          string                `json:"object"`
	Id              SecurityCheckId       `json:"id"`
	Severity        SecurityCheckSeverity `json:"severity"`
	Status          SecurityCheckStatus   `json:"status"`
	Name            string                `json:"name"`
	Description     string                `json:"description"`
	Criteria        string                `json:"criteria"`
	DashboardUrl    *string               `json:"dashboard_url"`
	UpdatedAt       *string               `json:"updated_at"`
	StatusChangedAt *string               `json:"status_changed_at"`
	// FindingCount is how many API keys, apps, client versions, or members the check flags.
	// List the check's findings to see them. Members are only listed in the dashboard.
	FindingCount int `json:"finding_count"`
}

type ListSecurityChecksResponse struct {
	Object  string          `json:"object"`
	HasMore bool            `json:"has_more"`
	Data    []SecurityCheck `json:"data"`
}

// ListSecurityCheckFindingsResponse has up to 250 findings.
// FindingCount on the check is the full number.
type ListSecurityCheckFindingsResponse struct {
	Object  string                 `json:"object"`
	HasMore bool                   `json:"has_more"`
	Data    []SecurityCheckFinding `json:"data"`
}

type RecheckSecurityChecksResponse struct {
	Object string `json:"object"`
}

type SecurityChecksSvc interface {
	ListWithContext(ctx context.Context) (ListSecurityChecksResponse, error)
	List() (ListSecurityChecksResponse, error)
	GetWithContext(ctx context.Context, securityCheckId SecurityCheckId) (SecurityCheck, error)
	Get(securityCheckId SecurityCheckId) (SecurityCheck, error)
	ListFindingsWithContext(ctx context.Context, securityCheckId SecurityCheckId) (ListSecurityCheckFindingsResponse, error)
	ListFindings(securityCheckId SecurityCheckId) (ListSecurityCheckFindingsResponse, error)
	RecheckWithContext(ctx context.Context) (RecheckSecurityChecksResponse, error)
	Recheck() (RecheckSecurityChecksResponse, error)
}

type SecurityChecksSvcImpl struct {
	client *Client
}

// ListWithContext retrieves every security check of your team, with its status and number of findings.
// https://resend.com/docs/api-reference/security-checks/list-security-checks
func (s *SecurityChecksSvcImpl) ListWithContext(ctx context.Context) (ListSecurityChecksResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodGet, "security-checks", nil)
	if err != nil {
		return ListSecurityChecksResponse{}, ErrFailedToCreateSecurityChecksListRequest
	}

	resp := new(ListSecurityChecksResponse)

	_, err = s.client.Perform(req, resp)
	if err != nil {
		return ListSecurityChecksResponse{}, err
	}

	return *resp, nil
}

// List retrieves every security check of your team, with its status and number of findings.
// https://resend.com/docs/api-reference/security-checks/list-security-checks
func (s *SecurityChecksSvcImpl) List() (ListSecurityChecksResponse, error) {
	return s.ListWithContext(context.Background())
}

// GetWithContext retrieves one security check, like "api_keys.recently_used".
// https://resend.com/docs/api-reference/security-checks/retrieve-security-check
func (s *SecurityChecksSvcImpl) GetWithContext(ctx context.Context, securityCheckId SecurityCheckId) (SecurityCheck, error) {
	path := "security-checks/" + url.PathEscape(securityCheckId)

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return SecurityCheck{}, ErrFailedToCreateSecurityChecksGetRequest
	}

	check := new(SecurityCheck)

	_, err = s.client.Perform(req, check)
	if err != nil {
		return SecurityCheck{}, err
	}

	return *check, nil
}

// Get retrieves one security check, like "api_keys.recently_used".
// https://resend.com/docs/api-reference/security-checks/retrieve-security-check
func (s *SecurityChecksSvcImpl) Get(securityCheckId SecurityCheckId) (SecurityCheck, error) {
	return s.GetWithContext(context.Background(), securityCheckId)
}

// ListFindingsWithContext retrieves the API keys, apps, or client versions that a security check flags.
// Checks on members return a 403 error: view their findings in the dashboard, at the check's DashboardUrl.
// https://resend.com/docs/api-reference/security-checks/list-security-check-findings
func (s *SecurityChecksSvcImpl) ListFindingsWithContext(ctx context.Context, securityCheckId SecurityCheckId) (ListSecurityCheckFindingsResponse, error) {
	path := "security-checks/" + url.PathEscape(securityCheckId) + "/findings"

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListSecurityCheckFindingsResponse{}, ErrFailedToCreateSecurityChecksListFindingsRequest
	}

	resp := new(ListSecurityCheckFindingsResponse)

	_, err = s.client.Perform(req, resp)
	if err != nil {
		return ListSecurityCheckFindingsResponse{}, err
	}

	return *resp, nil
}

// ListFindings retrieves the API keys, apps, or client versions that a security check flags.
// https://resend.com/docs/api-reference/security-checks/list-security-check-findings
func (s *SecurityChecksSvcImpl) ListFindings(securityCheckId SecurityCheckId) (ListSecurityCheckFindingsResponse, error) {
	return s.ListFindingsWithContext(context.Background(), securityCheckId)
}

// RecheckWithContext runs every security check again, in the background.
// Results are usually ready within a minute: poll List until UpdatedAt changes.
// If a recheck was requested or finished in the last 15 seconds, no new run starts.
// https://resend.com/docs/api-reference/security-checks/run-security-checks
func (s *SecurityChecksSvcImpl) RecheckWithContext(ctx context.Context) (RecheckSecurityChecksResponse, error) {
	req, err := s.client.NewRequest(ctx, http.MethodPost, "security-checks/recheck", nil)
	if err != nil {
		return RecheckSecurityChecksResponse{}, ErrFailedToCreateSecurityChecksRecheckRequest
	}

	resp := new(RecheckSecurityChecksResponse)

	_, err = s.client.Perform(req, resp)
	if err != nil {
		return RecheckSecurityChecksResponse{}, err
	}

	return *resp, nil
}

// Recheck runs every security check again, in the background.
// https://resend.com/docs/api-reference/security-checks/run-security-checks
func (s *SecurityChecksSvcImpl) Recheck() (RecheckSecurityChecksResponse, error) {
	return s.RecheckWithContext(context.Background())
}

package resend

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListSecurityChecks(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{
			"object": "list",
			"has_more": false,
			"data": [
				{
					"object": "security_check",
					"id": "sdks.up_to_date",
					"severity": "medium",
					"status": "failed",
					"name": "Resend client versions",
					"description": "Some requests use an old Resend SDK or CLI.",
					"criteria": "Every SDK and CLI version needs to be current.",
					"dashboard_url": "https://resend.com/settings/security",
					"updated_at": "2026-12-10 03:00:00+00",
					"status_changed_at": "2026-12-03 03:00:00+00",
					"finding_count": 2
				},
				{
					"object": "security_check",
					"id": "api_keys.least_privilege",
					"severity": "medium",
					"status": "unknown",
					"name": "API key permissions",
					"description": "This check hasn't run yet.",
					"criteria": "Every API key needs the least access it uses.",
					"dashboard_url": null,
					"updated_at": null,
					"status_changed_at": null,
					"finding_count": 0
				}
			]
		}`)
	})

	resp, err := client.SecurityChecks.List()
	assert.NoError(t, err)
	assert.Equal(t, "list", resp.Object)
	assert.False(t, resp.HasMore)
	assert.Len(t, resp.Data, 2)

	sdk := resp.Data[0]
	assert.Equal(t, SecurityCheckStatusFailed, sdk.Status)
	assert.Equal(t, "Resend client versions", sdk.Name)
	assert.Equal(t, "2026-12-10 03:00:00+00", *sdk.UpdatedAt)
	assert.Equal(t, 2, sdk.FindingCount)

	unknown := resp.Data[1]
	assert.Equal(t, SecurityCheckStatusUnknown, unknown.Status)
	assert.Nil(t, unknown.DashboardUrl)
	assert.Nil(t, unknown.UpdatedAt)
	assert.Nil(t, unknown.StatusChangedAt)
}

func TestGetSecurityCheck(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/api_keys.recently_used", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{
			"object": "security_check",
			"id": "api_keys.recently_used",
			"severity": "low",
			"status": "failed",
			"name": "API key usage",
			"description": "Nobody used these keys in the last 30 days.",
			"criteria": "Every active API key older than 30 days needs to have been used in the last 30 days.",
			"dashboard_url": "https://resend.com/api-keys",
			"updated_at": "2026-12-10 03:00:00+00",
			"status_changed_at": "2026-12-03 03:00:00+00",
			"finding_count": 1
		}`)
	})

	check, err := client.SecurityChecks.Get("api_keys.recently_used")
	assert.NoError(t, err)
	assert.Equal(t, "api_keys.recently_used", check.Id)
	assert.Equal(t, SecurityCheckSeverityLow, check.Severity)
	assert.Equal(t, "API key usage", check.Name)
	assert.Equal(t, "2026-12-10 03:00:00+00", *check.UpdatedAt)
	assert.Equal(t, 1, check.FindingCount)
}

func TestGetSecurityCheckEscapesTheId(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/security-checks/a%2Fb%3Fc", r.URL.EscapedPath())
		assert.Empty(t, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"object": "security_check", "id": "a/b?c"}`)
	})

	_, err := client.SecurityChecks.Get("a/b?c")
	assert.NoError(t, err)
}

func TestListSecurityCheckFindings(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/api_keys.recently_used/findings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		assert.Empty(t, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{
			"object": "list",
			"has_more": false,
			"data": [
				{ "object": "api_key", "id": "4f1c2b9e-0ce1-4ea6-ab68-afcd6dc2e794", "name": "ci-deploy" }
			]
		}`)
	})

	resp, err := client.SecurityChecks.ListFindings(SecurityCheckIdApiKeysRecentlyUsed)
	assert.NoError(t, err)
	assert.Equal(t, ListSecurityCheckFindingsResponse{
		Object:  "list",
		HasMore: false,
		Data: []SecurityCheckFinding{
			{Object: "api_key", Id: "4f1c2b9e-0ce1-4ea6-ab68-afcd6dc2e794", Name: "ci-deploy"},
		},
	}, resp)
}

func TestListSecurityCheckFindingsSdkVersions(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/sdks.up_to_date/findings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{
			"object": "list",
			"has_more": false,
			"data": [
				{
					"object": "sdk_version",
					"id": "resend-node@5.1.0",
					"name": "Node.js SDK 5.1.0",
					"latest_version": "6.48.0",
					"api_key_names": ["billing-worker"],
					"caller_count": 1
				},
				{
					"object": "sdk_version",
					"id": "resend-python@1.0.0",
					"name": "Python SDK 1.0.0",
					"latest_version": null,
					"api_key_names": null,
					"caller_count": null
				}
			]
		}`)
	})

	resp, err := client.SecurityChecks.ListFindings(SecurityCheckIdSdksUpToDate)
	assert.NoError(t, err)
	assert.Len(t, resp.Data, 2)

	assert.Equal(t, "sdk_version", resp.Data[0].Object)
	assert.Equal(t, "resend-node@5.1.0", resp.Data[0].Id)
	assert.Equal(t, "6.48.0", *resp.Data[0].LatestVersion)
	assert.Equal(t, []string{"billing-worker"}, resp.Data[0].ApiKeyNames)
	assert.Equal(t, 1, *resp.Data[0].CallerCount)

	assert.Nil(t, resp.Data[1].LatestVersion)
	assert.Nil(t, resp.Data[1].ApiKeyNames)
	assert.Nil(t, resp.Data[1].CallerCount)
}

func TestListSecurityCheckFindingsReturnsErrorForMemberChecks(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/members.mfa_enabled/findings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"statusCode":403,"name":"validation_error","message":"Member findings aren't available through the API. View them in the dashboard, at the check's dashboard_url."}`)
	})

	resp, err := client.SecurityChecks.ListFindings(SecurityCheckIdMembersMfaEnabled)
	assert.Empty(t, resp)

	var apiErr *ResendError
	assert.True(t, errors.As(err, &apiErr))
	assert.Equal(t, &ResendError{
		StatusCode: http.StatusForbidden,
		Name:       "validation_error",
		Message:    "Member findings aren't available through the API. View them in the dashboard, at the check's dashboard_url.",
	}, apiErr)
}

func TestListSecurityCheckFindingsEscapesTheId(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/security-checks/a%2Fb%3Fc/findings", r.URL.EscapedPath())
		assert.Empty(t, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"object": "list", "has_more": false, "data": []}`)
	})

	_, err := client.SecurityChecks.ListFindings("a/b?c")
	assert.NoError(t, err)
}

func TestRecheckSecurityChecks(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/recheck", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"object": "security_check_recheck"}`)
	})

	resp, err := client.SecurityChecks.Recheck()
	assert.NoError(t, err)
	assert.Equal(t, "security_check_recheck", resp.Object)
}

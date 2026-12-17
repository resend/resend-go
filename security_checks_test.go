package resend

import (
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
					"title": "Resend client versions",
					"description": "Some requests use an old Resend SDK or CLI.",
					"criteria": "Every SDK and CLI version needs to be current.",
					"dashboard_url": "https://resend.com/settings/security",
					"evaluated_at": "2026-12-10 03:00:00+00",
					"status_changed_at": "2026-12-03 03:00:00+00",
					"finding_count": 2,
					"findings": [
						{
							"object": "sdk_version",
							"id": "resend-node@3.2.0",
							"name": "resend-node 3.2.0",
							"latest_version": "6.48.0",
							"api_key_names": ["ci-deploy"],
							"caller_count": 3
						},
						{
							"object": "sdk_version",
							"id": "resend-python@1.0.0",
							"name": "resend-python 1.0.0",
							"latest_version": null,
							"api_key_names": null,
							"caller_count": null
						}
					]
				},
				{
					"object": "security_check",
					"id": "api_keys.least_privilege",
					"severity": "medium",
					"status": "unknown",
					"title": "API key permissions",
					"description": "This check hasn't run yet.",
					"criteria": "Every API key needs the least access it uses.",
					"dashboard_url": null,
					"evaluated_at": null,
					"status_changed_at": null,
					"finding_count": 0,
					"findings": []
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
	assert.Equal(t, 2, sdk.FindingCount)
	assert.Equal(t, "6.48.0", *sdk.Findings[0].LatestVersion)
	assert.Equal(t, []string{"ci-deploy"}, sdk.Findings[0].ApiKeyNames)
	assert.Equal(t, 3, *sdk.Findings[0].CallerCount)
	assert.Nil(t, sdk.Findings[1].LatestVersion)
	assert.Nil(t, sdk.Findings[1].ApiKeyNames)
	assert.Nil(t, sdk.Findings[1].CallerCount)

	unknown := resp.Data[1]
	assert.Equal(t, SecurityCheckStatusUnknown, unknown.Status)
	assert.Nil(t, unknown.DashboardUrl)
	assert.Nil(t, unknown.EvaluatedAt)
	assert.Empty(t, unknown.Findings)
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
			"title": "API key usage",
			"description": "Nobody used these keys in the last 30 days.",
			"criteria": "Every active API key older than 30 days needs to have been used in the last 30 days.",
			"dashboard_url": "https://resend.com/api-keys",
			"evaluated_at": "2026-12-10 03:00:00+00",
			"status_changed_at": "2026-12-03 03:00:00+00",
			"finding_count": 1,
			"findings": [
				{ "object": "api_key", "id": "4f1c2b9e-0ce1-4ea6-ab68-afcd6dc2e794", "name": "ci-deploy" }
			]
		}`)
	})

	check, err := client.SecurityChecks.Get("api_keys.recently_used")
	assert.NoError(t, err)
	assert.Equal(t, "api_keys.recently_used", check.Id)
	assert.Equal(t, SecurityCheckSeverityLow, check.Severity)
	assert.Equal(t, "api_key", check.Findings[0].Object)
	assert.Equal(t, "ci-deploy", check.Findings[0].Name)
	assert.Nil(t, check.Findings[0].CallerCount)
}

func TestGetSecurityCheckEscapesTheId(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/security-checks/", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/security-checks/a%2Fb%3Fc", r.URL.EscapedPath())
		assert.Empty(t, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"object": "security_check", "id": "a/b?c", "findings": []}`)
	})

	_, err := client.SecurityChecks.Get("a/b?c")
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

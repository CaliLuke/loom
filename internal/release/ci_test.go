package release

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLatestRunDoesNotReuseOlderSuccess(t *testing.T) {
	runs := []ciRun{
		{ID: 1, SHA: "source", Branch: "main", Event: "push", Conclusion: "success"},
		{ID: 2, SHA: "source", Branch: "main", Event: "push", Conclusion: "failure"},
		{ID: 3, SHA: "other", Branch: "main", Event: "push", Conclusion: "success"},
		{ID: 4, SHA: "source", Branch: "main", Event: "pull_request", Conclusion: "success"},
	}
	run, err := latestRun(runs, "source")
	require.NoError(t, err)
	require.Equal(t, int64(2), run.ID)
	_, err = latestRun(runs, "missing")
	require.Error(t, err)
}

func TestRequiredJobs(t *testing.T) {
	for _, tc := range []struct {
		name string
		jobs []ciJob
		good bool
	}{
		{"complete", []ciJob{{"ci", "completed", "success"}, {"Release eligibility", "completed", "success"}}, true},
		{"skipped matrix entry", []ciJob{{"testdata-compile (expr)", "completed", "skipped"}, {"Release eligibility", "completed", "success"}}, false},
		{"cancelled", []ciJob{{"ci", "completed", "cancelled"}}, false},
		{"no gate", []ciJob{{"ci", "completed", "success"}}, false},
		{"empty", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.good, validateJobs("test.yml", tc.jobs) == nil) })
	}
}

func TestCheckCI(t *testing.T) {
	for _, tc := range []struct {
		name, status, conclusion string
		pending, bad             bool
	}{
		{"green", "completed", "success", false, false},
		{"pending", "in_progress", "", true, false},
		{"red", "completed", "failure", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := publisher{run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				require.Equal(t, "gh", name)
				if strings.Contains(args[1], "/workflows/") {
					return json.Marshal(map[string]any{"workflow_runs": []ciRun{{ID: 42, Attempt: 2, SHA: "source", Branch: "main", Event: "push", Status: tc.status, Conclusion: tc.conclusion}}})
				}
				require.Contains(t, args[1], "/attempts/2/jobs")
				return []byte(`[{"jobs":[{"name":"Release eligibility","status":"completed","conclusion":"success"}]}]`), nil
			}}
			evidence, pending, err := p.checkCI(context.Background(), "source")
			require.Equal(t, tc.bad, err != nil)
			require.Equal(t, tc.pending, pending)
			if !tc.bad && !tc.pending {
				require.Len(t, evidence.Runs, 2)
			}
		})
	}
}

func TestReleaseLookupDoesNotTreatNetworkFailureAsAbsence(t *testing.T) {
	p := publisher{run: func(context.Context, string, ...string) ([]byte, error) {
		return nil, errors.New("network unavailable")
	}}
	_, err := p.releaseIfExists(context.Background(), "v1.10.0-alpha.6")
	require.ErrorContains(t, err, "network unavailable")
}

func TestCheckSuiteJobsFallback(t *testing.T) {
	run := ciRun{ID: 42, CheckSuiteID: 81, Attempt: 1, SHA: "source", Branch: "main", Event: "push", Status: "completed", Conclusion: "success"}
	check := func(id int64, name string) ciCheck {
		result := ciCheck{
			ciJob:      ciJob{name, "completed", "success"},
			ID:         id,
			SHA:        run.SHA,
			DetailsURL: fmt.Sprintf("https://github.com/%s/actions/runs/42/job/%d", repository, id),
		}
		result.App.Slug = "github-actions"
		result.Suite.ID = run.CheckSuiteID
		return result
	}
	releaseGate := check(1, "Release eligibility")
	otherJob := check(2, "ci")
	skipped := otherJob
	skipped.Conclusion = "skipped"
	otherSource := otherJob
	otherSource.SHA = "wrong"
	otherRun := otherJob
	otherRun.DetailsURL = "https://github.com/CaliLuke/loom/actions/runs/99/job/2"
	otherSuite := otherJob
	otherSuite.Suite.ID = 82
	otherApp := otherJob
	otherApp.App.Slug = "another-app"

	for _, tc := range []struct {
		name        string
		checks      []ciCheck
		observed    int
		rootAttempt int
		showAttempt int
		want        string
	}{
		{name: "all jobs across pages", checks: []ciCheck{releaseGate, otherJob}, observed: 2},
		{name: "skipped job", checks: []ciCheck{releaseGate, skipped}, observed: 2, want: "CI job ci is not successful"},
		{name: "other source", checks: []ciCheck{releaseGate, otherSource}, observed: 2, want: "does not identify a unique job"},
		{name: "other run", checks: []ciCheck{releaseGate, otherRun}, observed: 2, want: "does not identify a unique job"},
		{name: "other suite", checks: []ciCheck{releaseGate, otherSuite}, observed: 2, want: "does not identify a unique job"},
		{name: "other app", checks: []ciCheck{releaseGate, otherApp}, observed: 2, want: "does not identify a unique job"},
		{name: "duplicate ID", checks: []ciCheck{releaseGate, releaseGate}, observed: 2, want: "does not identify a unique job"},
		{name: "incomplete suite", checks: []ciCheck{releaseGate}, observed: 2, want: "check suite job list is incomplete"},
		{name: "missing release gate", checks: []ciCheck{otherJob}, observed: 1, want: "no release eligibility gate"},
		{name: "already rerun", rootAttempt: 2, want: "Actions jobs API unavailable"},
		{name: "rerun during lookup", checks: []ciCheck{releaseGate, otherJob}, observed: 2, showAttempt: 2, want: "workflow run changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := run
			if tc.rootAttempt > 0 {
				selected.Attempt = tc.rootAttempt
			}
			p := publisher{run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				require.Equal(t, "gh", name)
				switch {
				case strings.Contains(args[1], "/attempts/"):
					return nil, errors.New("Actions jobs API unavailable")
				case strings.Contains(args[1], "/check-suites/"):
					require.Equal(t, 1, selected.Attempt)
					require.Equal(t, []string{"api", "repos/CaliLuke/loom/check-suites/81/check-runs?filter=all&per_page=100", "--paginate", "--slurp"}, args)
					var pages []map[string]any
					for _, check := range tc.checks {
						pages = append(pages, map[string]any{"total_count": tc.observed, "check_runs": []ciCheck{check}})
					}
					return json.Marshal(pages)
				default:
					require.Equal(t, []string{"api", "repos/CaliLuke/loom/actions/runs/42"}, args)
					current := selected
					if tc.showAttempt > 0 {
						current.Attempt = tc.showAttempt
					}
					return json.Marshal(current)
				}
			}}
			jobs, err := p.workflowJobs(context.Background(), selected)
			if err == nil {
				err = validateJobs("test.yml", jobs)
			}
			if tc.want == "" {
				require.NoError(t, err)
				require.Len(t, jobs, 2)
			} else {
				require.ErrorContains(t, err, tc.want)
			}
		})
	}
}

package release

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

type (
	ciRun struct {
		ID           int64  `json:"id"`
		CheckSuiteID int64  `json:"check_suite_id,omitempty"`
		Attempt      int    `json:"run_attempt"`
		SHA          string `json:"head_sha"`
		Branch       string `json:"head_branch"`
		Event        string `json:"event"`
		Status       string `json:"status"`
		Conclusion   string `json:"conclusion"`
		URL          string `json:"html_url"`
	}
	ciJob struct {
		Name       string `json:"name"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	}
	ciCheck struct {
		ciJob
		ID         int64  `json:"id"`
		SHA        string `json:"head_sha"`
		DetailsURL string `json:"details_url"`
		App        struct {
			Slug string `json:"slug"`
		} `json:"app"`
		Suite struct {
			ID int64 `json:"id"`
		} `json:"check_suite"`
	}
	ciEvidence struct {
		Source string           `json:"source"`
		Runs   map[string]ciRun `json:"runs"`
	}
)

func (p publisher) waitForCI(ctx context.Context, source string) (ciEvidence, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	for {
		evidence, pending, err := p.checkCI(ctx, source)
		if err != nil {
			return evidence, err
		}
		if !pending {
			return evidence, nil
		}
		fmt.Printf("Waiting for CI on %s\n", source)
		if err := pollPause(ctx); err != nil {
			return evidence, fmt.Errorf("CI did not complete: %w", err)
		}
	}
}

func (p publisher) checkCI(ctx context.Context, source string) (ciEvidence, bool, error) {
	evidence := ciEvidence{Source: source, Runs: map[string]ciRun{}}
	pending := false
	for _, workflow := range []string{"test.yml", "codeql.yml"} {
		data, err := p.run(ctx, "gh", "api", "repos/"+repository+"/actions/workflows/"+workflow+"/runs?head_sha="+source+"&event=push&per_page=100")
		if err != nil {
			return evidence, false, err
		}
		var result struct {
			Runs []ciRun `json:"workflow_runs"`
		}
		if err := json.Unmarshal(data, &result); err != nil {
			return evidence, false, err
		}
		run, err := latestRun(result.Runs, source)
		if err != nil {
			return evidence, false, fmt.Errorf("%s: %w", workflow, err)
		}
		if run.Status != "completed" {
			pending = true
			continue
		}
		if run.Conclusion != "success" {
			return evidence, false, fmt.Errorf("%s run %d is %s", workflow, run.ID, run.Conclusion)
		}
		jobs, err := p.workflowJobs(ctx, run)
		if err != nil {
			return evidence, false, fmt.Errorf("%s: %w", workflow, err)
		}
		if err := validateJobs(workflow, jobs); err != nil {
			return evidence, false, err
		}
		evidence.Runs[workflow] = run
	}
	return evidence, pending, nil
}

func (p publisher) workflowJobs(ctx context.Context, run ciRun) ([]ciJob, error) {
	path := fmt.Sprintf("repos/%s/actions/runs/%d/attempts/%d/jobs?per_page=100", repository, run.ID, run.Attempt)
	data, err := p.run(ctx, "gh", "api", path, "--paginate", "--slurp")
	if err != nil {
		// A first attempt owns every job in its check suite. After reruns the
		// suite can include jobs from multiple attempts, so only the Actions
		// endpoint can supply evidence for the selected attempt.
		if run.Attempt != 1 || run.CheckSuiteID <= 0 {
			return nil, err
		}
		jobs, checkErr := p.firstAttemptChecks(ctx, run)
		if checkErr != nil {
			return nil, errors.Join(err, checkErr)
		}
		return jobs, nil
	}
	var pages []struct {
		Jobs []ciJob `json:"jobs"`
	}
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	var jobs []ciJob
	for _, page := range pages {
		jobs = append(jobs, page.Jobs...)
	}
	return jobs, nil
}

func (p publisher) firstAttemptChecks(ctx context.Context, run ciRun) ([]ciJob, error) {
	path := fmt.Sprintf("repos/%s/check-suites/%d/check-runs?filter=all&per_page=100", repository, run.CheckSuiteID)
	data, err := p.run(ctx, "gh", "api", path, "--paginate", "--slurp")
	if err != nil {
		return nil, err
	}
	var pages []struct {
		Total int       `json:"total_count"`
		Runs  []ciCheck `json:"check_runs"`
	}
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, errors.New("check suite has no pages")
	}
	var jobs []ciJob
	seen := make(map[int64]bool)
	for _, page := range pages {
		if page.Total != pages[0].Total {
			return nil, errors.New("check suite total changed while reading")
		}
		for _, check := range page.Runs {
			url := fmt.Sprintf("https://github.com/%s/actions/runs/%d/job/%d", repository, run.ID, check.ID)
			if check.ID <= 0 || seen[check.ID] || check.SHA != run.SHA || check.Suite.ID != run.CheckSuiteID ||
				check.App.Slug != "github-actions" || check.DetailsURL != url {
				return nil, fmt.Errorf("check %d does not identify a unique job of workflow run %d", check.ID, run.ID)
			}
			seen[check.ID] = true
			jobs = append(jobs, check.ciJob)
		}
	}
	if len(jobs) == 0 || len(jobs) != pages[0].Total {
		return nil, errors.New("check suite job list is incomplete")
	}

	// A rerun can add checks while the suite is being read. Confirm the
	// workflow still describes the same first attempt after reading all pages.
	data, err = p.run(ctx, "gh", "api", fmt.Sprintf("repos/%s/actions/runs/%d", repository, run.ID))
	if err != nil {
		return nil, err
	}
	var current ciRun
	if err := json.Unmarshal(data, &current); err != nil {
		return nil, err
	}
	if current != run {
		return nil, errors.New("workflow run changed while reading its check suite")
	}
	return jobs, nil
}

func latestRun(runs []ciRun, source string) (ciRun, error) {
	var latest ciRun
	for _, run := range runs {
		if run.SHA == source && run.Branch == "main" && run.Event == "push" && run.ID > latest.ID {
			latest = run
		}
	}
	if latest.ID == 0 {
		return latest, errors.New("no main push CI evidence for selected source")
	}
	return latest, nil
}

func validateJobs(workflow string, jobs []ciJob) error {
	if len(jobs) == 0 {
		return errors.New("CI run has no jobs")
	}
	ready := workflow != "test.yml"
	for _, job := range jobs {
		if job.Status != "completed" || job.Conclusion != "success" {
			return fmt.Errorf("CI job %s is not successful", job.Name)
		}
		if job.Name == "Release eligibility" {
			ready = true
		}
	}
	if !ready {
		return errors.New("CI run has no release eligibility gate")
	}
	return nil
}

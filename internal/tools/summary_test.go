package tools

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-github/v72/github"
)

func TestSummarizeRepoDropsBloat(t *testing.T) {
	repo := &github.Repository{
		ID: github.Ptr(int64(1)), Name: github.Ptr("n"), FullName: github.Ptr("o/n"),
		Private: github.Ptr(true), DefaultBranch: github.Ptr("main"),
		Owner:    &github.User{Login: github.Ptr("octo")},
		Parent:   &github.Repository{FullName: github.Ptr("o/parent")},
		CloneURL: github.Ptr("https://example/clone.git"),
	}
	s := summarizeRepo(repo)
	if s == nil || s.ID == nil || *s.ID != 1 || s.FullName == nil || *s.FullName != "o/n" {
		t.Fatalf("summary lost core fields: %+v", s)
	}
	if s.Owner == nil || s.Owner.Login == nil || *s.Owner.Login != "octo" {
		t.Error("owner login must survive projection")
	}
	// Bloat must not survive.
	text, _ := json.Marshal(s)
	if strings.Contains(string(text), "parent") || strings.Contains(string(text), "clone_url") {
		t.Errorf("summary must drop parent and clone_url, got %s", text)
	}
}

func TestSummarizeRepoNilSafe(t *testing.T) {
	if summarizeRepo(nil) != nil {
		t.Error("nil repository must project to nil")
	}
	if summarizeRepos(nil) != nil {
		t.Error("nil list must project to nil")
	}
}

func TestSummarizeIssueBodyToggle(t *testing.T) {
	issue := &github.Issue{
		Number: github.Ptr(7), Title: github.Ptr("t"), Body: github.Ptr("b"),
		User: &github.User{Login: github.Ptr("octo")},
	}
	if s := summarizeIssue(issue, false); s != nil && s.Body != nil {
		t.Errorf("list-view summary must drop body, got %v", s.Body)
	}
	if s := summarizeIssue(issue, true); s == nil || s.Body == nil || *s.Body != "b" {
		t.Error("single-view summary must keep the body")
	}
}

func TestSummarizePRKeepsRefs(t *testing.T) {
	pr := &github.PullRequest{
		Number: github.Ptr(5), Title: github.Ptr("t"),
		Head: &github.PullRequestBranch{Ref: github.Ptr("feature"), SHA: github.Ptr("h")},
		Base: &github.PullRequestBranch{Ref: github.Ptr("main"), SHA: github.Ptr("b")},
	}
	s := summarizePR(pr, true)
	if s == nil || s.Number == nil || *s.Number != 5 {
		t.Fatalf("summary lost core fields: %+v", s)
	}
	if s.Head == nil || s.Head.Ref == nil || *s.Head.Ref != "feature" ||
		s.Base == nil || s.Base.Ref == nil || *s.Base.Ref != "main" {
		t.Errorf("head/base refs must survive: head=%+v base=%+v", s.Head, s.Base)
	}
	text, _ := json.Marshal(s)
	if strings.Contains(string(text), `"repo"`) || strings.Contains(string(text), "repo_url") {
		t.Errorf("nested repository objects must be dropped, got %s", text)
	}
}

func TestSummarizeCommitMeta(t *testing.T) {
	c := &github.RepositoryCommit{
		SHA: github.Ptr("sha"),
		Commit: &github.Commit{
			Message:   github.Ptr("msg"),
			Author:    &github.CommitAuthor{Name: github.Ptr("a"), Email: github.Ptr("e")},
			Committer: &github.CommitAuthor{Name: github.Ptr("c")},
		},
		Author:  &github.User{Login: github.Ptr("a")},
		Parents: []*github.Commit{{SHA: github.Ptr("p1")}},
	}
	s := summarizeCommit(c, false)
	if s == nil || s.SHA == nil || *s.SHA != "sha" || s.Commit == nil || s.Commit.Message == nil || *s.Commit.Message != "msg" {
		t.Fatalf("commit summary lost core fields: %+v", s)
	}
	if s.Commit.Committer == nil || s.Commit.Committer.Name == nil || *s.Commit.Committer.Name != "c" {
		t.Errorf("committer name must come from commit metadata, got %+v", s.Commit.Committer)
	}
	if len(s.Parents) != 1 || s.Parents[0].SHA == nil || *s.Parents[0].SHA != "p1" {
		t.Errorf("parent SHAs must survive: %+v", s.Parents)
	}
}

func TestSummarizeWorkflowRunDropsNestedRepo(t *testing.T) {
	run := &github.WorkflowRun{
		ID: github.Ptr(int64(9)), Name: github.Ptr("ci"),
		Status: github.Ptr("completed"), Conclusion: github.Ptr("success"),
		Repository: &github.Repository{FullName: github.Ptr("o/r")},
	}
	s := summarizeWorkflowRun(run)
	if s == nil || s.Status == nil || *s.Status != "completed" || s.Conclusion == nil || *s.Conclusion != "success" {
		t.Fatalf("run summary lost status fields: %+v", s)
	}
	text, _ := json.Marshal(s)
	if strings.Contains(string(text), "repository") {
		t.Errorf("nested repository object must be dropped, got %s", text)
	}
}

func TestSummarizeWorkflowRunsWrapper(t *testing.T) {
	runs := &github.WorkflowRuns{
		TotalCount:   github.Ptr(2),
		WorkflowRuns: []*github.WorkflowRun{{ID: github.Ptr(int64(1))}, {ID: github.Ptr(int64(2))}},
	}
	s := summarizeWorkflowRuns(runs)
	if s == nil || s.TotalCount == nil || *s.TotalCount != 2 || len(s.Runs) != 2 {
		t.Fatalf("wrapper summary wrong: %+v", s)
	}
	// The wrapper's empty-list shape must stay omitempty-friendly.
	empty := summarizeWorkflowRuns(&github.WorkflowRuns{TotalCount: github.Ptr(0)})
	text, _ := json.Marshal(empty)
	if strings.Contains(string(text), "workflow_runs") {
		t.Errorf("empty run list must be omitted, got %s", text)
	}
}

func TestSummarizeJobsWrapper(t *testing.T) {
	jobs := &github.Jobs{
		TotalCount: github.Ptr(1),
		Jobs: []*github.WorkflowJob{{
			ID: github.Ptr(int64(42)), Name: github.Ptr("build"),
			Steps: []*github.TaskStep{{Name: github.Ptr("s1"), Number: github.Ptr(int64(1))}},
		}},
	}
	s := summarizeJobs(jobs)
	if s == nil || s.TotalCount == nil || len(s.Jobs) != 1 {
		t.Fatalf("jobs summary wrong: %+v", s)
	}
	job := s.Jobs[0]
	if job.Name == nil || *job.Name != "build" || len(job.Steps) != 1 ||
		job.Steps[0].Number == nil || *job.Steps[0].Number != 1 {
		t.Errorf("job summary lost fields: %+v", job)
	}
}

func TestSummarizeReleaseAndTag(t *testing.T) {
	release := &github.RepositoryRelease{
		TagName: github.Ptr("v1"), Body: github.Ptr("notes"),
		Assets: []*github.ReleaseAsset{{Name: github.Ptr("a.zip"), Size: github.Ptr(10)}},
	}
	s := summarizeRelease(release, true)
	if s == nil || s.TagName == nil || *s.TagName != "v1" || s.Body == nil || len(s.Assets) != 1 ||
		s.Assets[0].Size == nil || *s.Assets[0].Size != 10 {
		t.Fatalf("release summary wrong: %+v", s)
	}
	if s2 := summarizeRelease(release, false); s2.Body != nil {
		t.Error("list-view release summary must drop the body")
	}

	tag := &github.RepositoryTag{Name: github.Ptr("v1"), Commit: &github.Commit{SHA: github.Ptr("csha")}}
	ts := summarizeTags([]*github.RepositoryTag{tag})
	if len(ts) != 1 || ts[0].Commit == nil || *ts[0].Commit.SHA != "csha" {
		t.Fatalf("tag summary wrong: %+v", ts)
	}
}

func TestSummarizeNotification(t *testing.T) {
	n := &github.Notification{
		ID: github.Ptr("123"), Unread: github.Ptr(true),
		Subject:    &github.NotificationSubject{Title: github.Ptr("t"), Type: github.Ptr("Issue")},
		Repository: &github.Repository{FullName: github.Ptr("o/r"), Owner: &github.User{Login: github.Ptr("o")}},
	}
	s := summarizeNotification(n)
	if s == nil || s.Unread == nil || !*s.Unread || s.Subject == nil || s.Repository == nil {
		t.Fatalf("notification summary wrong: %+v", s)
	}
	if s.Repository.Owner == nil || s.Repository.Owner.Login == nil || *s.Repository.Owner.Login != "o" {
		t.Errorf("repository owner must survive: %+v", s.Repository)
	}
}

func TestDetailArgDefaultSummary(t *testing.T) {
	if detailArg(reqWithArgs(map[string]any{})) {
		t.Error("absent detail must default to summary")
	}
	if !detailArg(reqWithArgs(map[string]any{"detail": "full"})) {
		t.Error("detail=full must select the full payload")
	}
	if detailArg(reqWithArgs(map[string]any{"detail": "verbose"})) {
		t.Error("unknown detail values must fall back to summary")
	}
}

func TestDetailPick(t *testing.T) {
	req := reqWithArgs(map[string]any{"detail": "full"})
	if got := detailPick(req, "full", "summary"); got != "full" {
		t.Errorf("detailPick full = %q", got)
	}
	if got := detailPick(reqWithArgs(nil), "full", "summary"); got != "summary" {
		t.Errorf("detailPick default = %q", got)
	}
}

// The compact default must drop per-item bodies from list results while
// detail=full keeps them.
func TestListIssuesDetailModes(t *testing.T) {
	client, _ := newFakeGitHub(t, func(_ *http.Request) (int, string, http.Header) {
		return http.StatusOK, `[{"number":1,"title":"bug","body":"long body"}]`, nil
	})
	r := newRecordingRegistrar()
	RegisterIssues(r, client)

	text, isErr := callTool(t, r, "list_issues", map[string]any{"owner": "o", "repo": "r"})
	if isErr {
		t.Fatalf("unexpected error: %s", text)
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatalf("content is not a JSON array: %v (%s)", err, text)
	}
	if items[0]["title"] != "bug" {
		t.Errorf("title must survive the summary, got %s", text)
	}
	if _, has := items[0]["body"]; has {
		t.Errorf("list summary must drop the body, got %s", text)
	}

	full, isErr := callTool(t, r, "list_issues", map[string]any{"owner": "o", "repo": "r", "detail": "full"})
	if isErr {
		t.Fatalf("unexpected error: %s", full)
	}
	if !strings.Contains(full, `"body":"long body"`) {
		t.Errorf("detail=full must keep the body, got %s", full)
	}
}

// A single issue fetch keeps its body in summary mode.
func TestGetIssueSummaryKeepsBody(t *testing.T) {
	client, _ := newFakeGitHub(t, func(_ *http.Request) (int, string, http.Header) {
		return http.StatusOK, `{"number":7,"title":"t","body":"detail"}`, nil
	})
	r := newRecordingRegistrar()
	RegisterIssues(r, client)

	text, isErr := callTool(t, r, "get_issue", map[string]any{"owner": "o", "repo": "r", "issue_number": float64(7)})
	if isErr {
		t.Fatalf("unexpected error: %s", text)
	}
	if !strings.Contains(text, `"body":"detail"`) {
		t.Errorf("single-issue summary must keep the body, got %s", text)
	}
}

// The list size cap must reject oversized pages with a remediation hint.
func TestListResultExceedingCapFails(t *testing.T) {
	bigBody := strings.Repeat("x", 18000)
	items := make([]string, 0, 30)
	for i := range 30 {
		items = append(items, fmt.Sprintf(`{"id":%d,"body":%q}`, i, bigBody))
	}
	client, _ := newFakeGitHub(t, func(_ *http.Request) (int, string, http.Header) {
		return http.StatusOK, "[" + strings.Join(items, ",") + "]", nil
	})
	r := newRecordingRegistrar()
	RegisterIssues(r, client)

	// The raw (full) result exceeds the cap and must fail with a hint.
	text, isErr := callTool(t, r, "list_issues", map[string]any{"owner": "o", "repo": "r", "detail": "full"})
	if !isErr {
		t.Fatalf("oversized full result must fail, got: %s", text)
	}
	if !strings.Contains(text, "reduce per_page") {
		t.Errorf("error must hint at the remedy, got: %s", text)
	}

	// The compact summary (no bodies) stays under the cap and succeeds.
	text, isErr = callTool(t, r, "list_issues", map[string]any{"owner": "o", "repo": "r"})
	if isErr {
		t.Fatalf("summary result must stay under the cap, got: %s", text)
	}
}

// get_repository must project away the nested bloat by default and return it
// verbatim with detail=full.
func TestGetRepositoryDetailModes(t *testing.T) {
	client, _ := newFakeGitHub(t, func(_ *http.Request) (int, string, http.Header) {
		return http.StatusOK, `{"id":1,"full_name":"o/r","clone_url":"https://x","parent":{"full_name":"o/p"}}`, nil
	})
	r := newRecordingRegistrar()
	RegisterRepos(r, client)

	text, isErr := callTool(t, r, "get_repository", map[string]any{"owner": "o", "repo": "r"})
	if isErr {
		t.Fatalf("unexpected error: %s", text)
	}
	if strings.Contains(text, "clone_url") || strings.Contains(text, "parent") {
		t.Errorf("summary must drop clone_url and parent, got %s", text)
	}
	if !strings.Contains(text, `"full_name":"o/r"`) {
		t.Errorf("summary must keep the full name, got %s", text)
	}

	full, isErr := callTool(t, r, "get_repository", map[string]any{"owner": "o", "repo": "r", "detail": "full"})
	if isErr {
		t.Fatalf("unexpected error: %s", full)
	}
	if !strings.Contains(full, "clone_url") {
		t.Errorf("detail=full must keep every field, got %s", full)
	}
}

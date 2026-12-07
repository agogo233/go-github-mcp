package tools

import "github.com/google/go-github/v72/github"

// Compact projections returned by the detail=summary default. Each struct
// keeps only the fields an agent typically needs and drops the URL fields,
// node IDs and nested full objects that dominate raw GitHub payloads.
// detail=full still returns the untouched API object.

// userSummary is the compact identity of a User: login, ID and kind.
type userSummary struct {
	Login *string `json:"login,omitempty"`
	ID    *int64  `json:"id,omitempty"`
	Type  *string `json:"type,omitempty"`
}

func summarizeUser(u *github.User) *userSummary {
	if u == nil {
		return nil
	}
	return &userSummary{Login: u.Login, ID: u.ID, Type: u.Type}
}

type labelSummary struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
}

func summarizeLabels(labels []*github.Label) []labelSummary {
	if labels == nil {
		return nil
	}
	out := make([]labelSummary, 0, len(labels))
	for _, l := range labels {
		if l == nil {
			continue
		}
		out = append(out, labelSummary{Name: l.Name, Color: l.Color})
	}
	return out
}

type milestoneSummary struct {
	Number *int    `json:"number,omitempty"`
	Title  *string `json:"title,omitempty"`
	State  *string `json:"state,omitempty"`
}

func summarizeMilestone(m *github.Milestone) *milestoneSummary {
	if m == nil {
		return nil
	}
	return &milestoneSummary{Number: m.Number, Title: m.Title, State: m.State}
}

// Repository projections.

type licenseSummary struct {
	Key    *string `json:"key,omitempty"`
	Name   *string `json:"name,omitempty"`
	SPDXID *string `json:"spdx_id,omitempty"`
}

func summarizeLicense(l *github.License) *licenseSummary {
	if l == nil {
		return nil
	}
	return &licenseSummary{Key: l.Key, Name: l.Name, SPDXID: l.SPDXID}
}

type repoSummary struct {
	ID              *int64            `json:"id,omitempty"`
	Name            *string           `json:"name,omitempty"`
	FullName        *string           `json:"full_name,omitempty"`
	Owner           *userSummary      `json:"owner,omitempty"`
	Description     *string           `json:"description,omitempty"`
	Private         *bool             `json:"private,omitempty"`
	Fork            *bool             `json:"fork,omitempty"`
	Archived        *bool             `json:"archived,omitempty"`
	DefaultBranch   *string           `json:"default_branch,omitempty"`
	Language        *string           `json:"language,omitempty"`
	Topics          []string          `json:"topics,omitempty"`
	StargazersCount *int              `json:"stargazers_count,omitempty"`
	ForksCount      *int              `json:"forks_count,omitempty"`
	OpenIssuesCount *int              `json:"open_issues_count,omitempty"`
	WatchersCount   *int              `json:"watchers_count,omitempty"`
	CreatedAt       *github.Timestamp `json:"created_at,omitempty"`
	PushedAt        *github.Timestamp `json:"pushed_at,omitempty"`
	UpdatedAt       *github.Timestamp `json:"updated_at,omitempty"`
	HTMLURL         *string           `json:"html_url,omitempty"`
	License         *licenseSummary   `json:"license,omitempty"`
}

func summarizeRepo(r *github.Repository) *repoSummary {
	if r == nil {
		return nil
	}
	return &repoSummary{
		ID: r.ID, Name: r.Name, FullName: r.FullName, Owner: summarizeUser(r.Owner),
		Description: r.Description, Private: r.Private, Fork: r.Fork, Archived: r.Archived,
		DefaultBranch: r.DefaultBranch, Language: r.Language, Topics: r.Topics,
		StargazersCount: r.StargazersCount, ForksCount: r.ForksCount,
		OpenIssuesCount: r.OpenIssuesCount, WatchersCount: r.WatchersCount,
		CreatedAt: r.CreatedAt, PushedAt: r.PushedAt, UpdatedAt: r.UpdatedAt,
		HTMLURL: r.HTMLURL, License: summarizeLicense(r.License),
	}
}

func summarizeRepos(rs []*github.Repository) []repoSummary {
	if rs == nil {
		return nil
	}
	out := make([]repoSummary, 0, len(rs))
	for _, r := range rs {
		if r == nil {
			continue
		}
		out = append(out, *summarizeRepo(r))
	}
	return out
}

type reposSearchSummary struct {
	Total             *int          `json:"total_count,omitempty"`
	IncompleteResults *bool         `json:"incomplete_results,omitempty"`
	Repositories      []repoSummary `json:"items,omitempty"`
}

// summarizeReposSearch projects a repositories search result, keeping the
// result counters and compacting the item list.
func summarizeReposSearch(r *github.RepositoriesSearchResult) *reposSearchSummary {
	if r == nil {
		return nil
	}
	return &reposSearchSummary{
		Total: r.Total, IncompleteResults: r.IncompleteResults,
		Repositories: summarizeRepos(r.Repositories),
	}
}

// Issue projections.

type issueSummary struct {
	ID          *int64            `json:"id,omitempty"`
	Number      *int              `json:"number,omitempty"`
	Title       *string           `json:"title,omitempty"`
	Body        *string           `json:"body,omitempty"`
	State       *string           `json:"state,omitempty"`
	StateReason *string           `json:"state_reason,omitempty"`
	Locked      *bool             `json:"locked,omitempty"`
	Draft       *bool             `json:"draft,omitempty"`
	User        *userSummary      `json:"user,omitempty"`
	Assignee    *userSummary      `json:"assignee,omitempty"`
	Assignees   []userSummary     `json:"assignees,omitempty"`
	Labels      []labelSummary    `json:"labels,omitempty"`
	Milestone   *milestoneSummary `json:"milestone,omitempty"`
	Comments    *int              `json:"comments,omitempty"`
	CreatedAt   *github.Timestamp `json:"created_at,omitempty"`
	UpdatedAt   *github.Timestamp `json:"updated_at,omitempty"`
	ClosedAt    *github.Timestamp `json:"closed_at,omitempty"`
	HTMLURL     *string           `json:"html_url,omitempty"`
}

func summarizeIssue(i *github.Issue, withBody bool) *issueSummary {
	if i == nil {
		return nil
	}
	var assignees []userSummary
	for _, a := range i.Assignees {
		if u := summarizeUser(a); u != nil {
			assignees = append(assignees, *u)
		}
	}
	out := &issueSummary{
		ID: i.ID, Number: i.Number, Title: i.Title, State: i.State,
		StateReason: i.StateReason, Locked: i.Locked, Draft: i.Draft,
		User: summarizeUser(i.User), Assignee: summarizeUser(i.Assignee),
		Assignees: assignees, Labels: summarizeLabels(i.Labels),
		Milestone: summarizeMilestone(i.Milestone), Comments: i.Comments,
		CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, ClosedAt: i.ClosedAt,
		HTMLURL: i.HTMLURL,
	}
	if withBody {
		out.Body = i.Body
	}
	return out
}

// summarizeIssues projects a list of issues. withBody is false for list and
// search views (30 full bodies would defeat the compaction) and true for
// single-issue views.
func summarizeIssues(issues []*github.Issue, withBody bool) []issueSummary {
	if issues == nil {
		return nil
	}
	out := make([]issueSummary, 0, len(issues))
	for _, i := range issues {
		if i == nil {
			continue
		}
		out = append(out, *summarizeIssue(i, withBody))
	}
	return out
}

type issuesSearchSummary struct {
	Total             *int           `json:"total_count,omitempty"`
	IncompleteResults *bool          `json:"incomplete_results,omitempty"`
	Issues            []issueSummary `json:"items,omitempty"`
}

// summarizeIssuesSearch projects an issues-or-pull-requests search result.
// Both search_issues and search_pull_requests return this shape.
func summarizeIssuesSearch(r *github.IssuesSearchResult) *issuesSearchSummary {
	if r == nil {
		return nil
	}
	return &issuesSearchSummary{
		Total: r.Total, IncompleteResults: r.IncompleteResults,
		Issues: summarizeIssues(r.Issues, false),
	}
}

// Pull request projections.

type prBranchSummary struct {
	Label *string `json:"label,omitempty"`
	Ref   *string `json:"ref,omitempty"`
	SHA   *string `json:"sha,omitempty"`
}

func summarizePRBranch(b *github.PullRequestBranch) *prBranchSummary {
	if b == nil {
		return nil
	}
	return &prBranchSummary{Label: b.Label, Ref: b.Ref, SHA: b.SHA}
}

type prSummary struct {
	ID                 *int64            `json:"id,omitempty"`
	Number             *int              `json:"number,omitempty"`
	Title              *string           `json:"title,omitempty"`
	Body               *string           `json:"body,omitempty"`
	State              *string           `json:"state,omitempty"`
	Draft              *bool             `json:"draft,omitempty"`
	Merged             *bool             `json:"merged,omitempty"`
	Mergeable          *bool             `json:"mergeable,omitempty"`
	MergeableState     *string           `json:"mergeable_state,omitempty"`
	User               *userSummary      `json:"user,omitempty"`
	Assignee           *userSummary      `json:"assignee,omitempty"`
	RequestedReviewers []userSummary     `json:"requested_reviewers,omitempty"`
	Labels             []labelSummary    `json:"labels,omitempty"`
	Milestone          *milestoneSummary `json:"milestone,omitempty"`
	Head               *prBranchSummary  `json:"head,omitempty"`
	Base               *prBranchSummary  `json:"base,omitempty"`
	Additions          *int              `json:"additions,omitempty"`
	Deletions          *int              `json:"deletions,omitempty"`
	ChangedFiles       *int              `json:"changed_files,omitempty"`
	Comments           *int              `json:"comments,omitempty"`
	Commits            *int              `json:"commits,omitempty"`
	ReviewComments     *int              `json:"review_comments,omitempty"`
	CreatedAt          *github.Timestamp `json:"created_at,omitempty"`
	UpdatedAt          *github.Timestamp `json:"updated_at,omitempty"`
	ClosedAt           *github.Timestamp `json:"closed_at,omitempty"`
	MergedAt           *github.Timestamp `json:"merged_at,omitempty"`
	MergeCommitSHA     *string           `json:"merge_commit_sha,omitempty"`
	HTMLURL            *string           `json:"html_url,omitempty"`
}

func summarizePR(p *github.PullRequest, withBody bool) *prSummary {
	if p == nil {
		return nil
	}
	var reviewers []userSummary
	for _, r := range p.RequestedReviewers {
		if u := summarizeUser(r); u != nil {
			reviewers = append(reviewers, *u)
		}
	}
	out := &prSummary{
		ID: p.ID, Number: p.Number, Title: p.Title, State: p.State,
		Draft: p.Draft, Merged: p.Merged, Mergeable: p.Mergeable,
		MergeableState: p.MergeableState, User: summarizeUser(p.User),
		Assignee: summarizeUser(p.Assignee), RequestedReviewers: reviewers,
		Labels: summarizeLabels(p.Labels), Milestone: summarizeMilestone(p.Milestone),
		Head: summarizePRBranch(p.Head), Base: summarizePRBranch(p.Base),
		Additions: p.Additions, Deletions: p.Deletions, ChangedFiles: p.ChangedFiles,
		Comments: p.Comments, Commits: p.Commits, ReviewComments: p.ReviewComments,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, ClosedAt: p.ClosedAt,
		MergedAt: p.MergedAt, MergeCommitSHA: p.MergeCommitSHA, HTMLURL: p.HTMLURL,
	}
	if withBody {
		out.Body = p.Body
	}
	return out
}

func summarizePRs(prs []*github.PullRequest, withBody bool) []prSummary {
	if prs == nil {
		return nil
	}
	out := make([]prSummary, 0, len(prs))
	for _, p := range prs {
		if p == nil {
			continue
		}
		out = append(out, *summarizePR(p, withBody))
	}
	return out
}

// mergePullRequestSummary is the compact merge result returned by
// merge_pull_request (github.PullRequestMergeResult: sha, merged, message).
type mergePullRequestSummary struct {
	SHA     *string `json:"sha,omitempty"`
	Merged  *bool   `json:"merged,omitempty"`
	Message *string `json:"message,omitempty"`
}

func summarizeMergeResult(r *github.PullRequestMergeResult) *mergePullRequestSummary {
	if r == nil {
		return nil
	}
	return &mergePullRequestSummary{SHA: r.SHA, Merged: r.Merged, Message: r.Message}
}

// Commit projections.

type commitAuthorSummary struct {
	Name  *string           `json:"name,omitempty"`
	Email *string           `json:"email,omitempty"`
	Date  *github.Timestamp `json:"date,omitempty"`
}

func summarizeCommitAuthor(a *github.CommitAuthor) *commitAuthorSummary {
	if a == nil {
		return nil
	}
	return &commitAuthorSummary{Name: a.Name, Email: a.Email, Date: a.Date}
}

type commitMetaSummary struct {
	Message   *string              `json:"message,omitempty"`
	Author    *commitAuthorSummary `json:"author,omitempty"`
	Committer *commitAuthorSummary `json:"committer,omitempty"`
}

type commitParentSummary struct {
	SHA *string `json:"sha,omitempty"`
}

type commitSummary struct {
	SHA       *string               `json:"sha,omitempty"`
	HTMLURL   *string               `json:"html_url,omitempty"`
	Commit    *commitMetaSummary    `json:"commit,omitempty"`
	Author    *userSummary          `json:"author,omitempty"`
	Committer *userSummary          `json:"committer,omitempty"`
	Parents   []commitParentSummary `json:"parents,omitempty"`
	Stats     *github.CommitStats   `json:"stats,omitempty"`
}

func summarizeCommitParents(cs []*github.Commit) []commitParentSummary {
	if cs == nil {
		return nil
	}
	out := make([]commitParentSummary, 0, len(cs))
	for _, c := range cs {
		if c == nil {
			continue
		}
		out = append(out, commitParentSummary{SHA: c.SHA})
	}
	return out
}

// summarizeCommit projects a single commit. withStats is set for get_commit
// (diff stats are its documented purpose); per-file patches are omitted in
// summary mode either way - use compare_commits or get_file_contents for
// those.
func summarizeCommit(c *github.RepositoryCommit, withStats bool) *commitSummary {
	if c == nil {
		return nil
	}
	out := &commitSummary{
		SHA: c.SHA, HTMLURL: c.HTMLURL,
		Author: summarizeUser(c.Author), Committer: summarizeUser(c.Committer),
		Parents: summarizeCommitParents(c.Parents),
	}
	if c.Commit != nil {
		out.Commit = &commitMetaSummary{
			Message:   c.Commit.Message,
			Author:    summarizeCommitAuthor(c.Commit.Author),
			Committer: summarizeCommitAuthor(c.Commit.Committer),
		}
	}
	if withStats {
		out.Stats = c.Stats
	}
	return out
}

// summarizeCommits projects a commit list (list view: no stats, no files).
func summarizeCommits(cs []*github.RepositoryCommit) []commitSummary {
	if cs == nil {
		return nil
	}
	out := make([]commitSummary, 0, len(cs))
	for _, c := range cs {
		if c == nil {
			continue
		}
		out = append(out, *summarizeCommit(c, false))
	}
	return out
}

// Branch projections.

type branchCommitSummary struct {
	SHA *string `json:"sha,omitempty"`
}

type branchSummary struct {
	Name      *string              `json:"name,omitempty"`
	Protected *bool                `json:"protected,omitempty"`
	Commit    *branchCommitSummary `json:"commit,omitempty"`
}

func summarizeBranch(b *github.Branch) *branchSummary {
	if b == nil {
		return nil
	}
	out := &branchSummary{Name: b.Name, Protected: b.Protected}
	if b.Commit != nil {
		out.Commit = &branchCommitSummary{SHA: b.Commit.SHA}
	}
	return out
}

func summarizeBranches(bs []*github.Branch) []branchSummary {
	if bs == nil {
		return nil
	}
	out := make([]branchSummary, 0, len(bs))
	for _, b := range bs {
		if b == nil {
			continue
		}
		out = append(out, *summarizeBranch(b))
	}
	return out
}

// Workflow projections.

type workflowSummary struct {
	ID        *int64            `json:"id,omitempty"`
	Name      *string           `json:"name,omitempty"`
	Path      *string           `json:"path,omitempty"`
	State     *string           `json:"state,omitempty"`
	CreatedAt *github.Timestamp `json:"created_at,omitempty"`
	UpdatedAt *github.Timestamp `json:"updated_at,omitempty"`
	HTMLURL   *string           `json:"html_url,omitempty"`
}

func summarizeWorkflow(w *github.Workflow) *workflowSummary {
	if w == nil {
		return nil
	}
	return &workflowSummary{
		ID: w.ID, Name: w.Name, Path: w.Path, State: w.State,
		CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt, HTMLURL: w.HTMLURL,
	}
}

func summarizeWorkflowList(ws []*github.Workflow) []workflowSummary {
	if ws == nil {
		return nil
	}
	out := make([]workflowSummary, 0, len(ws))
	for _, w := range ws {
		if w == nil {
			continue
		}
		out = append(out, *summarizeWorkflow(w))
	}
	return out
}

// summarizeWorkflows projects the list wrapper returned by list_workflows
// (total_count + workflows), matching the raw JSON shape.
func summarizeWorkflows(w *github.Workflows) *workflowsSummary {
	if w == nil {
		return nil
	}
	return &workflowsSummary{
		TotalCount: w.TotalCount,
		Workflows:  summarizeWorkflowList(w.Workflows),
	}
}

type workflowsSummary struct {
	TotalCount *int              `json:"total_count,omitempty"`
	Workflows  []workflowSummary `json:"workflows,omitempty"`
}

// Workflow run projections.

type workflowRunSummary struct {
	ID              *int64            `json:"id,omitempty"`
	Name            *string           `json:"name,omitempty"`
	WorkflowID      *int64            `json:"workflow_id,omitempty"`
	RunNumber       *int              `json:"run_number,omitempty"`
	RunAttempt      *int              `json:"run_attempt,omitempty"`
	Event           *string           `json:"event,omitempty"`
	DisplayTitle    *string           `json:"display_title,omitempty"`
	Status          *string           `json:"status,omitempty"`
	Conclusion      *string           `json:"conclusion,omitempty"`
	HeadBranch      *string           `json:"head_branch,omitempty"`
	HeadSHA         *string           `json:"head_sha,omitempty"`
	CreatedAt       *github.Timestamp `json:"created_at,omitempty"`
	RunStartedAt    *github.Timestamp `json:"run_started_at,omitempty"`
	UpdatedAt       *github.Timestamp `json:"updated_at,omitempty"`
	HTMLURL         *string           `json:"html_url,omitempty"`
	Actor           *userSummary      `json:"actor,omitempty"`
	TriggeringActor *userSummary      `json:"triggering_actor,omitempty"`
	PullRequests    []prSummary       `json:"pull_requests,omitempty"`
}

func summarizeWorkflowRun(run *github.WorkflowRun) *workflowRunSummary {
	if run == nil {
		return nil
	}
	return &workflowRunSummary{
		ID: run.ID, Name: run.Name, WorkflowID: run.WorkflowID,
		RunNumber: run.RunNumber, RunAttempt: run.RunAttempt, Event: run.Event,
		DisplayTitle: run.DisplayTitle, Status: run.Status, Conclusion: run.Conclusion,
		HeadBranch: run.HeadBranch, HeadSHA: run.HeadSHA,
		CreatedAt: run.CreatedAt, RunStartedAt: run.RunStartedAt, UpdatedAt: run.UpdatedAt,
		HTMLURL: run.HTMLURL,
		Actor:   summarizeUser(run.Actor), TriggeringActor: summarizeUser(run.TriggeringActor),
		PullRequests: summarizePRs(run.PullRequests, false),
	}
}

// summarizeWorkflowRuns projects the list wrapper returned by
// list_workflow_runs (total_count + runs), matching the raw JSON shape.
func summarizeWorkflowRuns(runs *github.WorkflowRuns) *workflowRunsSummary {
	if runs == nil {
		return nil
	}
	return &workflowRunsSummary{
		TotalCount: runs.TotalCount,
		Runs:       summarizeWorkflowRunList(runs.WorkflowRuns),
	}
}

type workflowRunsSummary struct {
	TotalCount *int                 `json:"total_count,omitempty"`
	Runs       []workflowRunSummary `json:"workflow_runs,omitempty"`
}

func summarizeWorkflowRunList(list []*github.WorkflowRun) []workflowRunSummary {
	if list == nil {
		return nil
	}
	out := make([]workflowRunSummary, 0, len(list))
	for _, r := range list {
		if r == nil {
			continue
		}
		out = append(out, *summarizeWorkflowRun(r))
	}
	return out
}

// Job projections.

type jobStepSummary struct {
	Name       *string `json:"name,omitempty"`
	Number     *int64  `json:"number,omitempty"`
	Status     *string `json:"status,omitempty"`
	Conclusion *string `json:"conclusion,omitempty"`
}

func summarizeJobSteps(steps []*github.TaskStep) []jobStepSummary {
	if steps == nil {
		return nil
	}
	out := make([]jobStepSummary, 0, len(steps))
	for _, s := range steps {
		if s == nil {
			continue
		}
		out = append(out, jobStepSummary{Name: s.Name, Number: s.Number, Status: s.Status, Conclusion: s.Conclusion})
	}
	return out
}

type jobSummary struct {
	ID              *int64            `json:"id,omitempty"`
	RunID           *int64            `json:"run_id,omitempty"`
	Name            *string           `json:"name,omitempty"`
	Status          *string           `json:"status,omitempty"`
	Conclusion      *string           `json:"conclusion,omitempty"`
	Labels          []string          `json:"labels,omitempty"`
	RunnerName      *string           `json:"runner_name,omitempty"`
	RunnerGroupName *string           `json:"runner_group_name,omitempty"`
	StartedAt       *github.Timestamp `json:"started_at,omitempty"`
	CompletedAt     *github.Timestamp `json:"completed_at,omitempty"`
	HTMLURL         *string           `json:"html_url,omitempty"`
	Steps           []jobStepSummary  `json:"steps,omitempty"`
}

func summarizeJob(j *github.WorkflowJob) *jobSummary {
	if j == nil {
		return nil
	}
	return &jobSummary{
		ID: j.ID, RunID: j.RunID, Name: j.Name, Status: j.Status,
		Conclusion: j.Conclusion, Labels: j.Labels,
		RunnerName: j.RunnerName, RunnerGroupName: j.RunnerGroupName,
		StartedAt: j.StartedAt, CompletedAt: j.CompletedAt, HTMLURL: j.HTMLURL,
		Steps: summarizeJobSteps(j.Steps),
	}
}

// summarizeJobs projects the list wrapper returned by list_workflow_jobs
// (total_count + jobs), matching the raw JSON shape.
func summarizeJobs(jobs *github.Jobs) *jobsSummary {
	if jobs == nil {
		return nil
	}
	out := make([]jobSummary, 0, len(jobs.Jobs))
	for _, j := range jobs.Jobs {
		if j == nil {
			continue
		}
		out = append(out, *summarizeJob(j))
	}
	return &jobsSummary{TotalCount: jobs.TotalCount, Jobs: out}
}

type jobsSummary struct {
	TotalCount *int         `json:"total_count,omitempty"`
	Jobs       []jobSummary `json:"jobs,omitempty"`
}

// Notification projections.

type notificationSubjectSummary struct {
	Title *string `json:"title,omitempty"`
	Type  *string `json:"type,omitempty"`
	URL   *string `json:"url,omitempty"`
}

type notificationRepoSummary struct {
	FullName *string      `json:"full_name,omitempty"`
	Owner    *userSummary `json:"owner,omitempty"`
}

type notificationSummary struct {
	ID         *string                     `json:"id,omitempty"`
	Unread     *bool                       `json:"unread,omitempty"`
	Reason     *string                     `json:"reason,omitempty"`
	UpdatedAt  *github.Timestamp           `json:"updated_at,omitempty"`
	Subject    *notificationSubjectSummary `json:"subject,omitempty"`
	Repository *notificationRepoSummary    `json:"repository,omitempty"`
	URL        *string                     `json:"url,omitempty"`
}

func summarizeNotification(n *github.Notification) *notificationSummary {
	if n == nil {
		return nil
	}
	var subject *notificationSubjectSummary
	if n.Subject != nil {
		subject = &notificationSubjectSummary{Title: n.Subject.Title, Type: n.Subject.Type, URL: n.Subject.URL}
	}
	var repo *notificationRepoSummary
	if n.Repository != nil {
		repo = &notificationRepoSummary{FullName: n.Repository.FullName, Owner: summarizeUser(n.Repository.Owner)}
	}
	return &notificationSummary{
		ID: n.ID, Unread: n.Unread, Reason: n.Reason, UpdatedAt: n.UpdatedAt,
		Subject: subject, Repository: repo, URL: n.URL,
	}
}

func summarizeNotifications(list []*github.Notification) []notificationSummary {
	if list == nil {
		return nil
	}
	out := make([]notificationSummary, 0, len(list))
	for _, n := range list {
		if n == nil {
			continue
		}
		out = append(out, *summarizeNotification(n))
	}
	return out
}

// Release projections.

type releaseAssetSummary struct {
	ID                 *int64  `json:"id,omitempty"`
	Name               *string `json:"name,omitempty"`
	ContentType        *string `json:"content_type,omitempty"`
	Size               *int    `json:"size,omitempty"`
	DownloadCount      *int    `json:"download_count,omitempty"`
	BrowserDownloadURL *string `json:"browser_download_url,omitempty"`
}

func summarizeReleaseAssets(assets []*github.ReleaseAsset) []releaseAssetSummary {
	if assets == nil {
		return nil
	}
	out := make([]releaseAssetSummary, 0, len(assets))
	for _, a := range assets {
		if a == nil {
			continue
		}
		out = append(out, releaseAssetSummary{
			ID: a.ID, Name: a.Name, ContentType: a.ContentType,
			Size: a.Size, DownloadCount: a.DownloadCount, BrowserDownloadURL: a.BrowserDownloadURL,
		})
	}
	return out
}

type releaseSummary struct {
	ID              *int64                `json:"id,omitempty"`
	TagName         *string               `json:"tag_name,omitempty"`
	TargetCommitish *string               `json:"target_commitish,omitempty"`
	Name            *string               `json:"name,omitempty"`
	Body            *string               `json:"body,omitempty"`
	Draft           *bool                 `json:"draft,omitempty"`
	Prerelease      *bool                 `json:"prerelease,omitempty"`
	CreatedAt       *github.Timestamp     `json:"created_at,omitempty"`
	PublishedAt     *github.Timestamp     `json:"published_at,omitempty"`
	HTMLURL         *string               `json:"html_url,omitempty"`
	Author          *userSummary          `json:"author,omitempty"`
	Assets          []releaseAssetSummary `json:"assets,omitempty"`
}

func summarizeRelease(r *github.RepositoryRelease, withBody bool) *releaseSummary {
	if r == nil {
		return nil
	}
	out := &releaseSummary{
		ID: r.ID, TagName: r.TagName, TargetCommitish: r.TargetCommitish,
		Name: r.Name, Draft: r.Draft, Prerelease: r.Prerelease,
		CreatedAt: r.CreatedAt, PublishedAt: r.PublishedAt, HTMLURL: r.HTMLURL,
		Author: summarizeUser(r.Author), Assets: summarizeReleaseAssets(r.Assets),
	}
	if withBody {
		out.Body = r.Body
	}
	return out
}

func summarizeReleases(list []*github.RepositoryRelease, withBody bool) []releaseSummary {
	if list == nil {
		return nil
	}
	out := make([]releaseSummary, 0, len(list))
	for _, r := range list {
		if r == nil {
			continue
		}
		out = append(out, *summarizeRelease(r, withBody))
	}
	return out
}

// Tag projections.

type tagCommitSummary struct {
	SHA *string `json:"sha,omitempty"`
}

type tagSummary struct {
	Name   *string           `json:"name,omitempty"`
	Commit *tagCommitSummary `json:"commit,omitempty"`
}

func summarizeTag(t *github.RepositoryTag) *tagSummary {
	if t == nil {
		return nil
	}
	out := &tagSummary{Name: t.Name}
	if t.Commit != nil {
		out.Commit = &tagCommitSummary{SHA: t.Commit.SHA}
	}
	return out
}

func summarizeTags(tags []*github.RepositoryTag) []tagSummary {
	if tags == nil {
		return nil
	}
	out := make([]tagSummary, 0, len(tags))
	for _, t := range tags {
		if t == nil {
			continue
		}
		out = append(out, *summarizeTag(t))
	}
	return out
}

package state

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lanternfold/prd-pr/internal/fsguard"
)

const (
	// SchemaVersion is the P1 snapshot format. No migrations yet.
	SchemaVersion = 1

	DirName        = ".project"
	StateFileName  = "state.json"
	EventsFileName = "events.jsonl"
	LockFileName   = "LOCK"

	StatusCreated          = "PROJECT_CREATED"
	StatusProjectCompleted = "PROJECT_COMPLETED"

	KindIntent = "intent"
	KindResult = "result"

	EventProjectInitialized        = "project_initialized"
	EventRunStarted                = "run_started"
	EventStateChanged              = "state_changed"
	EventRunEnded                  = "run_ended"
	EventWorkerInvoked             = "worker_invoked"
	EventWorkerFinished            = "worker_finished"
	EventWorkerRefused             = "worker_refused"
	EventPrepared                  = "prepared"
	EventPrepareRefused            = "prepare_refused"
	EventVerificationStarted       = "verification_started"
	EventVerificationTestCompleted = "verification_test_completed"
	EventVerificationPassed        = "verification_passed"
	EventVerificationFailed        = "verification_failed"
	EventReviewStarted             = "review_started"
	EventReviewCompleted           = "review_completed"
	EventReviewFailed              = "review_failed"
	EventRepairStarted             = "repair_started"
	EventRepairAttempt             = "repair_attempt"
	EventRepairExhausted           = "repair_exhausted"
	EventHumanRequested            = "human_requested"
	EventHumanResolved             = "human_resolved"
	EventHumanTimeout              = "human_timeout"
	EventPhaseCompleted            = "phase_completed"
	EventCommitCreated             = "commit_created"
	EventPushSkipped               = "push_skipped"
	EventPushSucceeded             = "push_succeeded"
	EventPushFailed                = "push_failed"
	EventRepoDiscovered            = "repo_discovered"
	EventRepoCreated               = "repo_created"
	EventRepoBootstrapped          = "repo_bootstrapped"
	EventRepoSkipped               = "repo_skipped"
	EventPROpened                  = "pr_opened"
	EventPRReused                  = "pr_reused"
	EventBranchCreated             = "branch_created"
	EventBranchReused              = "branch_reused"
	EventMergeBlocked              = "merge_blocked"
	EventMergeCompleted            = "merge_completed"
	EventBranchDeleted             = "branch_deleted"
	EventGitHubBlocked             = "github_blocked"
	EventKnowledgeUpdated          = "knowledge_updated"
	EventCostRecorded              = "cost_recorded"
	EventSubagentDecision          = "subagent_decision"
	EventRecovered                 = "recovered"
	EventBootstrapStarted          = "bootstrap_started"
	EventBootstrapCompleted        = "bootstrap_completed"
	EventProjectTypeSelected       = "project_type_selected"
	EventRulesetConfigured         = "ruleset_configured"
	EventRulesetConflict           = "ruleset_conflict"
	EventCursorRulesWritten        = "cursor_rules_written"
	EventCompletenessReviewed      = "completeness_reviewed"
	EventRuntimeStarted            = "runtime_started"
	EventRuntimeReady              = "runtime_ready"
	EventRuntimeFailed             = "runtime_failed"
	EventRuntimeSkipped            = "runtime_skipped"
	EventSelfDevelopmentAuthorized = "self_development_authorized"
	EventSelfDevelopmentRefused    = "self_development_refused"
	EventTargetResolved            = "target_resolved"
	EventPreflightReviewed         = "preflight_reviewed"
	EventExistingInspected         = "existing_product_inspected"
	EventPRReviewed                = "pr_reviewed"
	EventPostMergeVerified         = "post_merge_verified"
	EventReleaseBlocked            = "release_blocked"
	EventReleasePublished          = "release_published"

	LifecycleBootstrap = "bootstrap"
	LifecycleContinue  = "continue"

	AgentReviewApproved = "APPROVED"
	AgentReviewChanges  = "CHANGES_REQUIRED"

	ExecutionModeNormal          = "NORMAL"
	ExecutionModeSelfDevelopment = "SELF_DEVELOPMENT"
	SelfDevStatusRefused         = "SELF_DEVELOPMENT_REFUSED"
	SelfDevStatusRunning         = "SELF_DEVELOPMENT_RUNNING"
	SelfDevStatusCompleted       = "SELF_DEVELOPMENT_COMPLETED"
	SelfDevStatusFailed          = "SELF_DEVELOPMENT_FAILED"

	BootstrapPending     = "pending"
	BootstrapPlaced      = "placed"
	BootstrapGit         = "git"
	BootstrapGitHub      = "github"
	BootstrapRuleset     = "ruleset"
	BootstrapCursorRules = "cursor_rules"
	BootstrapComplete    = "complete"

	RuntimePending = "pending"
	RuntimeReady   = "ready"
	RuntimeFailed  = "failed"
	RuntimeSkipped = "skipped"
	RuntimeRunning = "running"

	RulesetCreated  = "created"
	RulesetExists   = "exists"
	RulesetSkipped  = "skipped"
	RulesetConflict = "conflict"

	StatePrepared               = "PREPARED"
	StateWorkerRunning          = "WORKER_RUNNING"
	StateWorkerClaimedDone      = "WORKER_CLAIMED_DONE"
	StateVerifying              = "VERIFYING"
	StateVerified               = "VERIFIED"
	StateWorkerRefused          = "WORKER_REFUSED"
	StateVerificationFailed     = "VERIFICATION_FAILED"
	StateVerificationIncomplete = "VERIFICATION_INCOMPLETE"
	StateReviewing              = "REVIEWING"
	StateRepairing              = "REPAIRING"
	StateWaitingForHuman        = "WAITING_FOR_HUMAN"
	StateFailed                 = "FAILED"
	StateCompleted              = "COMPLETED"

	PushSkipped = "skipped"
	PushPending = "pending"
	PushPushed  = "pushed"
	PushFailed  = "PUSH_FAILED"

	GitHubDisabled    = "disabled"
	GitHubUnavailable = "unavailable"
	GitHubExists      = "exists"
	GitHubCreated     = "created"
	GitHubMissing     = "missing"
	GitHubSkipped     = "skipped"

	RepoTypeLocal  = "local"
	RepoTypeGitHub = "github"

	PROpen            = "PR_OPEN"
	PRChecking        = "PR_CHECKING"
	PRWaitingForMerge = "PR_WAITING_FOR_MERGE"
	PRReadyToMerge    = "PR_READY_TO_MERGE"
	PRMerged          = "PR_MERGED"
	MergeMerged       = PRMerged
	MergeBlocked      = "blocked"

	GitHubActionBlocked = "GITHUB ACTION BLOCKED"
)

// State is the current-project snapshot. It is the source of truth for resume.
type State struct {
	SchemaVersion       int             `json:"schema_version"`
	ProjectID           string          `json:"project_id"`
	ProductRoot         string          `json:"product_root"`
	ProjectStatus       string          `json:"project_status"`
	CurrentRunID        string          `json:"current_run_id"`
	CurrentPhaseID      string          `json:"current_phase_id"`
	CurrentState        string          `json:"current_state"`
	CurrentCommit       string          `json:"current_commit"`
	LastKnownGoodCommit string          `json:"last_known_good_commit"`
	PRDPath             string          `json:"prd_path,omitempty"`
	ProjectType         string          `json:"project_type,omitempty"`
	ProjectLocation     string          `json:"project_location,omitempty"`
	StudioCategory      string          `json:"studio_category,omitempty"`
	ExecutionMode       string          `json:"execution_mode,omitempty"`
	LifecyclePath       string          `json:"lifecycle_path,omitempty"`
	TargetCase          string          `json:"target_case,omitempty"`
	InspectedExisting   bool            `json:"inspected_existing,omitempty"`
	SelfDevelopment     SelfDevelopment `json:"self_development,omitempty"`
	Repository          Repository      `json:"repository,omitempty"`
	Bootstrap           Bootstrap       `json:"bootstrap,omitempty"`
	Runtime             Runtime         `json:"runtime,omitempty"`
	CreatedAt           string          `json:"created_at"`
	UpdatedAt           string          `json:"updated_at"`
}

// SelfDevelopment is the persisted P1 self-development authorization and lifecycle record.
type SelfDevelopment struct {
	Mode                 string `json:"mode,omitempty"`
	TargetIdentity       string `json:"target_identity,omitempty"`
	Authorized           bool   `json:"authorized"`
	AuthorizationResult  string `json:"authorization_result,omitempty"`
	ImplementationResult string `json:"implementation_result,omitempty"`
	VerificationResult   string `json:"verification_result,omitempty"`
	Status               string `json:"status,omitempty"`
}

// Bootstrap is resumable PRD-only project placement. It never stores secrets.
type Bootstrap struct {
	Status          string `json:"status,omitempty"`
	SourcePRD       string `json:"source_prd,omitempty"`
	Destination     string `json:"destination,omitempty"`
	GitDone         bool   `json:"git_done,omitempty"`
	GitHubDone      bool   `json:"github_done,omitempty"`
	RulesetDone     bool   `json:"ruleset_done,omitempty"`
	CursorRulesDone bool   `json:"cursor_rules_done,omitempty"`
}

// Runtime is local application startup state. It never stores secrets.
type Runtime struct {
	Status     string `json:"status,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Command    string `json:"command,omitempty"`
	URL        string `json:"url,omitempty"`
	Ready      bool   `json:"ready,omitempty"`
	Attempts   int    `json:"attempts,omitempty"`
	LastError  string `json:"last_error,omitempty"`
	IncidentID string `json:"incident_id,omitempty"`
}

// Repository is the product Git/GitHub lifecycle snapshot. It never stores credentials.
type Repository struct {
	Type                string            `json:"type,omitempty"`
	LocalRoot           string            `json:"local_root,omitempty"`
	RemoteName          string            `json:"remote_name,omitempty"`
	RemoteURL           string            `json:"remote_url,omitempty"`
	Branch              string            `json:"branch,omitempty"`
	InitialCommitSHA    string            `json:"initial_commit_sha,omitempty"`
	LatestCheckpointSHA string            `json:"latest_checkpoint_sha,omitempty"`
	CommitStatus        string            `json:"commit_status,omitempty"`
	PushStatus          string            `json:"push_status,omitempty"`
	GitHubStatus        string            `json:"github_status,omitempty"`
	SkipReason          string            `json:"skip_reason,omitempty"`
	PhaseCheckpoints    map[string]string `json:"phase_checkpoints,omitempty"`
	BaseBranch          string            `json:"base_branch,omitempty"`
	FeatureBranch       string            `json:"feature_branch,omitempty"`
	BranchState         string            `json:"branch_state,omitempty"`
	BranchSHA           string            `json:"branch_sha,omitempty"`
	PRNumber            string            `json:"pr_number,omitempty"`
	PRURL               string            `json:"pr_url,omitempty"`
	PRHead              string            `json:"pr_head,omitempty"`
	PRBase              string            `json:"pr_base,omitempty"`
	PRSHA               string            `json:"pr_sha,omitempty"`
	PRCreatedAt         string            `json:"pr_created_at,omitempty"`
	MergeSHA            string            `json:"merge_sha,omitempty"`
	MergeMethod         string            `json:"merge_method,omitempty"`
	MergeAt             string            `json:"merge_at,omitempty"`
	MergeStatus         string            `json:"merge_status,omitempty"`
	MergeBranch         string            `json:"merge_branch,omitempty"`
	MergeRepository     string            `json:"merge_repository,omitempty"`
	ChecksStatus        string            `json:"checks_status,omitempty"`
	GitHubBlock         string            `json:"github_block,omitempty"`
	RulesetName         string            `json:"ruleset_name,omitempty"`
	RulesetID           string            `json:"ruleset_id,omitempty"`
	RulesetStatus       string            `json:"ruleset_status,omitempty"`
	AgentReview         string            `json:"agent_review,omitempty"`
	AgentReviewReason   string            `json:"agent_review_reason,omitempty"`
	ReviewIterations    int               `json:"review_iterations,omitempty"`
	PROriginPRD         string            `json:"pr_origin_prd,omitempty"`
	PRRunID             string            `json:"pr_run_id,omitempty"`
	PRPhaseID           string            `json:"pr_phase_id,omitempty"`
	PostMergeVerified   bool              `json:"post_merge_verified,omitempty"`
	ReleaseState        string            `json:"release_state,omitempty"`
	ReleaseVersion      string            `json:"release_version,omitempty"`
	LocalUpdateCommand  string            `json:"local_update_command,omitempty"`
}

// Event is one append-only journal line. It is not the source of truth.
type Event struct {
	SchemaVersion int             `json:"schema_version"`
	Timestamp     string          `json:"timestamp"`
	Kind          string          `json:"kind"`
	Name          string          `json:"name"`
	RunID         string          `json:"run_id,omitempty"`
	PhaseID       string          `json:"phase_id,omitempty"`
	Payload       json.RawMessage `json:"payload,omitempty"`
}

// Options injects filesystem and process behavior for tests.
type Options struct {
	Rename   func(oldpath, newpath string) error
	PID      func() int
	Alive    func(pid int) bool
	Now      func() time.Time
	Hostname func() string
	NewID    func() string
}

// Store persists orchestration metadata under <product>/.project/.
type Store struct {
	jail     *fsguard.Jail
	rename   func(oldpath, newpath string) error
	pid      func() int
	alive    func(pid int) bool
	now      func() time.Time
	hostname func() string
	newID    func() string
}

// Open returns a store jailed to productRoot.
func Open(productRoot string) (*Store, error) {
	return OpenWith(productRoot, Options{})
}

// OpenWith is Open with injectable behavior.
func OpenWith(productRoot string, opts Options) (*Store, error) {
	jail, err := fsguard.New(productRoot)
	if err != nil {
		return nil, err
	}
	s := &Store{jail: jail}
	s.rename = os.Rename
	if opts.Rename != nil {
		s.rename = opts.Rename
	}
	s.pid = os.Getpid
	if opts.PID != nil {
		s.pid = opts.PID
	}
	s.alive = pidAlive
	if opts.Alive != nil {
		s.alive = opts.Alive
	}
	s.now = func() time.Time { return time.Now().UTC() }
	if opts.Now != nil {
		s.now = opts.Now
	}
	s.hostname = func() string {
		h, _ := os.Hostname()
		return h
	}
	if opts.Hostname != nil {
		s.hostname = opts.Hostname
	}
	s.newID = randomID
	if opts.NewID != nil {
		s.newID = opts.NewID
	}
	return s, nil
}

// Root is the jailed product directory.
func (s *Store) Root() string {
	return s.jail.Root()
}

func (s *Store) resolve(rel string) (string, error) {
	return s.jail.Resolve(rel)
}

func (s *Store) statePath() (string, error) {
	return s.resolve(filepath.Join(DirName, StateFileName))
}

func (s *Store) eventsPath() (string, error) {
	return s.resolve(filepath.Join(DirName, EventsFileName))
}

func (s *Store) lockPath() (string, error) {
	return s.resolve(filepath.Join(DirName, LockFileName))
}

func (s *Store) projectDir() (string, error) {
	return s.resolve(DirName)
}

func (s *Store) timestamp() string {
	return s.now().UTC().Format(time.RFC3339Nano)
}

func randomID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("prj_%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func marshalState(st State) ([]byte, error) {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

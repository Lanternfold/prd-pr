# P2 traceability

Maps each `TEST-*` item in [PRD-prd-pr-P2-orchestrator-v3.md](../PRD-prd-pr-P2-orchestrator-v3.md) to the automated tests that cover it. Run everything with `go test ./...`.

| Test | Behavior | Automated coverage |
|---|---|---|
| TEST-001 | P1 orchestrator guard regression | `engine.TestRefuseOrchestratorRepo`, `engine.TestOrdinaryPrepareOrchestratorWithProjectStillRefused` |
| TEST-002 | Go regression | `testeng.TestGoProjectPassing`, `testeng.TestGoProjectFailing`, `stack.TestDetectMultiStack` |
| TEST-003 | React/Vite verification | `testeng.TestReactViteVerifiedWithoutGoMod`, `stack.TestDetectMultiStack` |
| TEST-004 | Node/TypeScript verification | `testeng.TestNodeUsesDeclaredPackageManager`, `testeng.TestNodeProjectPassing` |
| TEST-005 | Unsupported project classification | `testeng.TestUnsupportedProject`, `stack.TestDetectMultiStack` |
| TEST-006 | Blocking artifact and human-wait/resume | `gaps.TestMissingCurrentArtifactBlocksAndSupplyResumes`, `engine.TestMissingArtifactPausesThenResumes` |
| TEST-007 | Deferred dependency/configuration | `gaps.TestLaterOnlyInputsAreDeferred` |
| TEST-008 | Technology conflict requiring a human decision | `gaps.TestTechnologyConflictRequiresDecision`, `stack.TestDetectConflictsAreReported`, `engine.TestDecisionAnswerPersistsIntoExecutionContract` |
| TEST-009 | Complete PRD with no speculative critique | `gaps.TestCompletePRDHasNoFindings`, `gaps.TestNoConflictNoBlocker` |
| TEST-010 | Human review persistence | `gaps.TestDecisionsPersist`, `engine.TestMissingArtifactPausesThenResumes` |
| TEST-011 | Execution Contract persistence and consumption | `engine.TestDecisionAnswerPersistsIntoExecutionContract`, `testeng.TestVerificationConsumesExecutionContractStack` |
| TEST-012 | Review pack and selective ADRs | `reviewpack.TestSmallPRDProducesOnlyTech`, `reviewpack.TestRichPRDProducesArchitectureJourneysDataFlowAndSelectiveADRs` |
| TEST-013 | Short product-level feature inventory | `features.TestExtractDoesNotInventOneFeaturePerRequirement` |
| TEST-014 | Feature mapping to REQ/AC evidence | `features.TestEveryFeatureLinksToEvidence` |
| TEST-015 | VERIFIED only with verification evidence | `features.TestVerifiedRequiresAllLinkedEvidence` |
| TEST-016 | Final feature completion report | `features.TestCompletionReport`, `cli.TestFeaturesReportCLI` |
| TEST-017 | Affected docs updated in the implementation PR | `docsync.TestAffectedDocsMustBeUpdated`, `prreview.TestMissingDocsRequireChanges` |
| TEST-018 | Release updates README and User Guide versions | `release.TestReleaseDocsCarryActualVersion`, `release.TestGitDepsReleaseEndToEnd` |
| TEST-019 | Versioned `go install` is the primary path | `doccheck.TestInstallPathIsPrimary` |
| TEST-020 | Branch and PR for implementation changes | `engine.TestBranchCreatedForGitHubPRWorkflow`, `engine.TestProductWorkDoesNotPushBaseBranch` |
| TEST-021 | Agent PR review and CHANGES_REQUIRED loop | `engine.TestReviewFixIterationUpdatesPRAndReReviews`, `prreview.TestReviewApprovedAndChangesRequired` |
| TEST-022 | Merge blocked until gates pass; then ordered release | `engine.TestEvaluateMergeGates`, `engine.TestEvaluateMergeChangesRequiredBlocks`, `release.TestSelfReleaseFollowsRequiredOrdering` |
| TEST-023 | Installed version matches; mismatch fails | `release.TestSelfReleaseFollowsRequiredOrdering`, `release.TestInstalledVersionMismatchFails` |
| TEST-024 | Secrets absent from logs, artifacts, PRs | `state.TestEventsRedactSecrets`, `engine.TestFeedbackDoesNotStoreSecretShapedTextUnredactedInEvents`, `preflight.TestCredentialsNeverLeak`, `prd.TestContractRedactsSecrets`, `prreview.TestReviewDataBoundary`, `gaps.TestDecisionsAreRedacted` |
| TEST-025 | Missing credentials fail closed | `engine.TestGitHubUnavailableBlocksPR`, `engine.TestOpenFromPRDGitHubAuthRequestsHumanAndResumes`, `ci.TestMissingGHSkips`; least-privilege CI permissions are declared in `.github/workflows/*.yml` (manual review) |
| TEST-026 | Self-release ordering | `release.TestSelfReleaseFollowsRequiredOrdering` |
| TEST-027 | Docs version references synchronized | `release.TestReleaseDocsCarryActualVersion`, `doccheck.TestDocumentationVersionConsistency` |
| TEST-028 | Nonexistent target bootstraps after VALID contract | `engine.TestOpenFromPRDCreatesStudioProjectAndPrepares`, `engine.TestRejectedContractStillBlocksOpenFromPRD` |
| TEST-029 | Existing target continues | `engine.TestOpenFromPRDContinuesExistingDestination`, `engine.TestPrepareExistingProductContinues` |
| TEST-030 | Existing repositories not recreated | `engine.TestOpenFromPRDContinuesExistingDestination`, `engine.TestOpenFromPRDGitHubCreateAndReuse` |
| TEST-031 | Existing state inspected before implementation | `engine.TestPrepareExistingProductContinues` |
| TEST-032 | Existing product runs contract validation and preflight | `engine.TestExistingProductRunsContractValidationAndPreflight` |
| TEST-033 | Target resolution from PRD or matching workspace | `target.TestResolveExistingIntended`, `target.TestResolveNoneWhenDestinationMissing` |
| TEST-034 | Ambiguous identity asks a human | `target.TestResolveAmbiguousTwoProducts`, `engine.TestOpenFromPRDAmbiguousStudioAsksHuman` |
| TEST-035 | Mismatched repository not used | `target.TestResolveMismatch`, `engine.TestOpenFromPRDMismatchAsksHuman` |
| TEST-036 | Ordinary execution against `prd-pr` refused | `engine.TestOrdinaryPrepareOrchestratorWithProjectStillRefused`, `target.TestResolveOrchestrator` |
| TEST-037 | Explicit SELF_DEVELOPMENT proceeds | `engine.TestSelfDevelopmentStillWorksWhenProjectExists` |
| TEST-038 | `prepare` on initialized non-orchestrator succeeds | `engine.TestPrepareInitializedNonOrchestratorDoesNotRefuseExistence` |
| TEST-039 | `prepare` still refuses orchestrator | `engine.TestOrdinaryPrepareOrchestratorWithProjectStillRefused` |
| TEST-040 | Existing-product execution persistent and resumable | `engine.TestPrepareExistingProductContinues`, `engine.TestMissingArtifactPausesThenResumes` |
| TEST-041 | Dedicated implementation branch | `engine.TestBranchCreatedForGitHubPRWorkflow`, `vcs.TestEnsureOwnedBranchCreateReuseConflict` |
| TEST-042 | PR creation | `engine.TestDuplicatePRIsReused`, `engine.TestReviewFixIterationUpdatesPRAndReReviews` |
| TEST-043 | PR metadata includes PRD, run, phase | `engine.TestReviewFixIterationUpdatesPRAndReReviews` |
| TEST-044 | Configured checks run and gate merge | `engine.TestInspectChecksPersistsPendingAndUnknown`, `engine.TestEvaluateMergeGates`, `ci.TestRequiredVerdictMissingFailedPending` |
| TEST-045 | APPROVED continues the merge-gate path | `prreview.TestReviewApprovedAndChangesRequired`, `engine.TestAutoMergeSuccessAndCleanup` |
| TEST-046 | CHANGES_REQUIRED prevents merge | `engine.TestEvaluateMergeChangesRequiredBlocks` |
| TEST-047 | Review-fix updates PR, reruns checks and review | `engine.TestReviewFixIterationUpdatesPRAndReReviews` |
| TEST-048 | Unresolved decisions escalate | `engine.TestReviewEscalatesUnresolvedDecision`, `prreview.TestReviewEscalatesToHuman` |
| TEST-049 | Merge blocked until review, checks, approvals | `engine.TestEvaluateMergeGates` |
| TEST-050 | Successful merge recorded | `engine.TestAutoMergeSuccessAndCleanup`, `engine.TestReconcileMergeAndPRWithoutRepeating` |
| TEST-051 | Post-merge verification failure blocks release | `release.TestReleaseBlockedBeforeVerifiedMerge`, `release.TestGitDepsPostMergeFailureBlocksRelease` |
| TEST-052 | Version bump follows policy | `release.TestVersionBumpFollowsPolicy` |
| TEST-053 | Docs synchronized for implementation changes | `docsync.TestAffectedDocsMustBeUpdated`, `docsync.TestRepositoryMapAddsRules` |
| TEST-054 | Release docs carry the actual version | `release.TestReleaseDocsCarryActualVersion`, `release.TestGitDepsReleaseEndToEnd` |
| TEST-055 | No publish before verified merge | `release.TestReleaseBlockedBeforeVerifiedMerge` |
| TEST-056 | Full self-release ordering | `release.TestSelfReleaseFollowsRequiredOrdering`, `release.TestGitDepsReleaseEndToEnd` |
| TEST-057 | Local install uses detected method | `release.TestDetectInstallMethodFromEvidence` |
| TEST-058 | Local `prdpr --version` matches | `release.TestGitDepsReleaseEndToEnd` |
| TEST-059 | Version mismatch fails | `release.TestInstalledVersionMismatchFails` |
| TEST-060 | Docs distinguish the four lifecycle paths | `doccheck.TestLifecycleDocumentationDistinguishesFourPaths` |
| TEST-061 | P1 safety with existing `.project` | `engine.TestOrdinaryPrepareOrchestratorWithProjectStillRefused`, `engine.TestSelfDevelopmentStillWorksWhenProjectExists` |

## Manual verification

- **AC-018, AC-019, AC-063, AC-064 on a real machine.** The release lifecycle is tested against local Git remotes with a stubbed installer. The first real `prdpr release --self-development` must be watched by a human: it pushes a tag that publishes a public GitHub Release.
- **TEST-025 least privilege.** Workflow `permissions:` blocks are reviewed by hand.

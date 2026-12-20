# PRD-prd-pr-P2-orchestrator-v3.md

# Product Overview

This is the merged and validator-compatible P2 v3 contract. It combines the substantive P2 requirements from the v2 and v3 drafts and applies the PRD Authoring Contract: stable IDs, explicit runtime and outputs, explicit security and credential constraints, testable acceptance criteria, explicit phase dependencies, and no unresolved product decisions hidden as implementation choices.

This revision extends that contract so `/prdpr` is a **product-lifecycle orchestrator**, not a bootstrap-only command. The engine MUST support both new-product creation and existing-product continuation, then continue through the same validation, preflight, review, Execution Contract, implementation, verification, Git PR, merge, documentation, release, and local-update pipeline.

This PRD is the second stage of the `prd-pr` evolution.

P1 has already added a controlled `SELF_DEVELOPMENT` execution arm to the existing `prd-pr` repository. P2 is intended to be executed by the improved `prdpr` itself against the `prd-pr` repository.

Execution mode: SELF_DEVELOPMENT

P2 evolves the orchestrator into a technology-agnostic, reasoning-assisted PRD-to-PR system with:
- product-lifecycle orchestration for new and existing products
- target repository identity resolution
- intelligent PRD preflight
- conservative material-gap critique
- artifact and dependency discovery
- human review
- concise project-understanding documents
- persistent Execution Contracts
- multi-stack verification
- implementation Git PR, agent/LLM review, merge gates, and post-merge verification
- controlled delivery/release
- `prd-pr` self-release
- exact local update instructions

P2 MUST preserve the P1 self-development safety boundary.

# Goals

1. Support Go, Node.js, JavaScript, TypeScript, and browser/web projects.
2. Preserve existing Go behavior.
3. Add structured technology/tool declarations.
4. Add high-reasoning PRD preflight.
5. Report only material gaps.
6. Discover artifacts and phase-aware dependencies.
7. Ask humans only when materially necessary.
8. Generate concise review documents.
9. Persist an Execution Contract.
10. Add stack-aware verification.
11. Add policy-controlled delivery/release.
12. Create a concise product-level feature list from every PRD.
13. Track each feature from planned through implementation and verification.
14. Create a reviewable Git PR for every implementation change.
15. Review the generated PR using an agent/LLM before merge.
16. Merge only after the PR review approves it and all required checks pass.
17. Enable safe automatic self-release of `prd-pr` after approved merge.
18. Report the exact local update command after self-release.
19. Install the released version locally and verify the installed CLI version matches the release.
20. Keep relevant documentation synchronized with every change and release.
21. Make versioned `go install github.com/lanternfold/prd-pr/cmd/prdpr@<version>` the primary user installation path.
22. Preserve P1's explicit self-development authorization and normal orchestrator guard.
23. Make `/prdpr` inspect the intended product and continue existing products instead of treating every invocation as a new bootstrap.
24. Resolve target repository identity without guessing when multiple materially different targets are plausible.
25. Keep ordinary execution against the `prd-pr` orchestrator repository refused while allowing explicit `SELF_DEVELOPMENT` to continue on the dedicated path.

# Non-Goals

1. Rewrite `prd-pr`.
2. Remove or weaken P1 safety boundaries.
3. Support every language in one delivery.
4. Invent product requirements.
5. Produce generic improvement lists.
6. Require Figma when supplied design inputs are sufficient.
7. Block an early phase on later dependencies.
8. Automatically publish arbitrary target projects.
9. Automatically update the user's local CLI for arbitrary projects.
10. Invent repository names.
11. Treat repository existence as authorization.
12. Recreate or duplicate a product merely because its repository already exists.
13. Invent a versioning policy, release credential, release target, or installation method when the repository configuration does not define one.
14. Invent a new authentication or credential architecture.
15. Create an isolated extra release phase solely because release behavior exists.

# Users and Use Cases

Actor: product engineer using `/prdpr` or the `prdpr` CLI.

1. New product: the intended target does not exist. The engine bootstraps/creates the product according to Studio conventions, then continues the pipeline.
2. Existing product: the intended target already exists. The engine inspects current project state, applies the PRD as an update, and continues the pipeline without creating a second project.
3. Ambiguous target: PRD, workspace, Studio discovery, and repository metadata conflict or leave multiple materially different targets plausible. The engine asks the human rather than guessing.
4. Identity mismatch: a repository exists but is not the intended product. The engine MUST NOT apply the PRD to it.
5. Ordinary execution against `prd-pr`: refused.
6. Explicit `SELF_DEVELOPMENT` against `prd-pr`: continues on the dedicated self-development path, including the implementation → PR → review → merge → post-merge verification → version/release → local update lifecycle.

# Stack

Language: Go

Toolchain: Go 1.24+

Repository: existing `prd-pr` repository

CLI: existing `prdpr` CLI

Reasoning: existing model/provider abstraction

Supported target project types:
- Go
- Node.js
- JavaScript
- TypeScript
- Browser/Web, including React and Vue

# Product Lifecycle Orchestration

Whenever `/prdpr` is invoked, the engine MUST first determine the intended product/repository and inspect its current state. The same lifecycle applies to the engine commands `/prdpr` uses (`prdpr <PRD.md>` and `prdpr prepare`). The engine MUST NOT assume that every invocation represents a new project.

Required lifecycle:

```text
/prdpr
  ↓
Read PRD
  ↓
Resolve intended product/repository
  ↓
Does target product/repository exist?
  ├── NO  → bootstrap/create product (only after the PRD contract is VALID)
  └── YES → inspect existing product and continue
  ↓
Validate PRD contract (must remain a mutation gate)
  ↓
Preflight
  ↓
Human review when materially required
  ↓
Execution Contract
  ↓
Implementation / verification / delivery
```

Contract validation MUST remain a gate that prevents project creation and implementation when the status is REJECTED. Existence inspection MUST NOT bypass that gate. Bootstrap/create MUST NOT occur for a REJECTED PRD.

Repository existence and repository identity are separate decisions. The engine MUST distinguish:

1. No target repository exists.
2. An existing repository is the intended target product.
3. An existing repository exists but does not match the intended product.
4. The existing repository is the `prd-pr` orchestrator repository.

For `prd-pr` self-development, ordinary execution remains refused; explicit `SELF_DEVELOPMENT` continues on the dedicated path:

```text
target = prd-pr
        ↓
ordinary execution
        → REFUSE

target = prd-pr
        ↓
explicit SELF_DEVELOPMENT
        ↓
dedicated self-development path
        → CONTINUE
```

The current behavior where an existing `.project` causes `prepare` to categorically refuse because `product_root` already points to the orchestrator repository MUST NOT remain the generic behavior for all existing repositories. That decision belongs in the orchestration/target-resolution layer. The engine MUST NOT use "repository already exists" as a generic implementation refusal.

# Security

This product handles source repositories, Git credentials, Git hosting credentials, release credentials, model-provider credentials, execution state, and generated project artifacts. The following constraints are mandatory. The implementation agent MUST NOT invent additional security architecture without human approval.

1. Secrets MUST NOT be committed to Git, stored in PRs, stored in generated documentation, stored in `FEATURES.md`, stored in execution logs, or included in error messages.
2. Git/GitHub credentials MUST be obtained only from the user's configured secure mechanism, such as the Git credential helper, environment variables, or an approved OS credential store. `prdpr` MUST NOT write plaintext credentials to its own project/state files.
3. Model-provider API keys and other provider credentials MUST be obtained from the configured environment/credential mechanism and MUST NOT be persisted in execution state.
4. Execution state MAY persist non-secret identifiers and decisions, but MUST redact tokens, API keys, passwords, cookies, private keys, authorization headers, and equivalent credential material.
5. Sensitive data MUST be transported over authenticated TLS/HTTPS when communicating with Git hosting, model providers, package registries, or other remote services. Plain HTTP MUST NOT be used for credential-bearing operations.
6. `prdpr` does not require end-user password authentication and MUST NOT introduce password storage as part of this PRD. Therefore password hashing is not part of this delivery. If future functionality introduces stored passwords, that MUST be a separate human-reviewed requirement with an explicit password-hashing design.
7. Release and repository operations MUST use least-privilege credentials and MUST request only the permissions required for the configured operation.
8. The agent/LLM PR reviewer MUST receive only the repository/PR/PRD information necessary for review. Secrets and unrelated private files MUST be excluded.
9. Local command output and logs MUST redact sensitive values. Commands containing credentials or secret-bearing arguments MUST NOT be recorded verbatim.
10. Failed authentication, missing credentials, invalid credentials, or insufficient permissions MUST fail closed. The engine MUST NOT fall back to insecure credential handling or ask the implementation agent to invent a workaround.
11. The engine MUST NOT upload repository contents, PRD contents, source files, or generated artifacts to an external model/provider unless that provider is explicitly configured/approved for the execution.
12. Payments and payment-card data are out of scope for this product. No payment credentials or card data may be introduced by this PRD.
13. Personal data is not a required product data domain. If a target project's PRD introduces PII handling, that must be surfaced as a material security/privacy decision for human approval rather than inferred by this PRD.
14. Repository existence MUST NOT be treated as authorization. Authorization to modify the `prd-pr` orchestrator repository MUST continue to require explicit `SELF_DEVELOPMENT`.

# Credentials

The following logical credentials may be required. The PRD declares their purpose and secure sourcing without embedding secret values.

- `GIT_HOSTING_CREDENTIAL`: repository/PR operations; human-configured secure credential mechanism.
- `MODEL_PROVIDER_CREDENTIAL`: reasoning/PR-review provider access when required by the configured provider; human-configured secure credential mechanism.
- `RELEASE_CREDENTIAL`: release publication when repository policy requires a distinct credential; human-configured secure credential mechanism.

The engine MUST request missing credentials through its supported human-interaction mechanism and MUST NOT ask the human to paste secret values into the PRD or generated artifacts.

# Dependencies

- Git hosting (GitHub when the repository is configured to use it): required for branch/PR creation, configured automated checks observation, merge, and release publication when those operations are enabled by repository policy. Failure MUST fail closed and MUST NOT invent an alternative hosting provider.
- Configured model/provider: required only when reasoning or agent/LLM PR review is enabled by configuration. Failure MUST fail closed.
- Studio layout discovery (`PRDPR_STUDIO` or a discovered Studio layout): used for new-product placement. The engine MUST NOT invent a personal filesystem path.

# Local Runtime

Product type: CLI/orchestration engine.

The executable product is the existing `prdpr` Go CLI in the `prd-pr` repository.

Local success is recognized when:
- the repository builds successfully;
- the automated test suite passes;
- `prdpr --version` is runnable from the installed/configured CLI after a successful self-release;
- self-development execution remains protected by the explicit `SELF_DEVELOPMENT` authorization and repository guard;
- ordinary execution against the orchestrator repository remains refused.

# Project Outputs

A successful P2 implementation produces, as applicable:
- the updated `prdpr` CLI;
- product-lifecycle orchestration for new-product bootstrap and existing-product continuation;
- target identity resolution and human-wait on material ambiguity;
- multi-stack project detection and verifier support;
- persistent preflight/review/Execution Contract state;
- concise review-pack documentation;
- persisted feature inventory and verification-backed feature status;
- implementation Git branches and PRs;
- agent PR review results and merge-gate state;
- release/update state and exact local update instructions;
- synchronized user/developer documentation that distinguishes new-product bootstrap, existing-product continuation, protected orchestrator repository, and explicitly authorized self-development;
- automated regression and feature tests.

# Delivery Policy

For normal target-product execution, release is policy-controlled and local `prdpr` installation MUST NOT be modified.

For `prd-pr` SELF_DEVELOPMENT:
- release is permitted only after the implementation PR is approved, required checks and approvals pass, and the post-merge default branch is verified;
- versioning and release target MUST follow the repository's configured release policy;
- the engine MUST not invent a versioning scheme, release credential, release target, or installation method when the repository configuration does not define one;
- after a successful self-release, the actual configured/detected local installation method determines the exact update command;
- a failed release or local version verification MUST stop the release/update lifecycle.

Required self-development ordering:

```text
implementation
    ↓
PR creation
    ↓
PR review
    ↓
review fixes if required
    ↓
automated checks
    ↓
PR merge
    ↓
post-merge verification
    ↓
determine version bump
    ↓
update version
    ↓
update release documentation
    ↓
verify release state
    ↓
publish release
    ↓
install/update local prdpr
    ↓
verify installed version
```

# Requirements

### REQ-054: Security constraints

The implementation MUST comply with the `Security Constraints` section.

Security-sensitive values MUST be sourced, transported, persisted, logged, and redacted according to those constraints. The implementation MUST NOT invent password storage, authentication, encryption, credential persistence, or PII handling beyond the stated contract.

### REQ-001: Preserve P1 self-development safety

P2 MUST preserve explicit `SELF_DEVELOPMENT` authorization, repository identity validation, the dedicated self-development path, and the normal orchestrator-repository guard.

### REQ-002: Technology-agnostic orchestration

The core state machine MUST NOT require `go.mod` or another stack-specific artifact for non-Go projects.

### REQ-003: Structured Stack section

The PRD contract MUST support:
- language
- runtime
- framework
- build tool
- package manager
- testing tools
- deployment target

### REQ-004: Project detection

The engine MUST detect Go, Node/JS/TS, and Browser/Web projects using PRD and workspace evidence. Conflicting evidence MUST create a review finding.

### REQ-005: Extensible verifier registry

Verification MUST select a verifier by project type without requiring core state-machine rewrites for future stacks.

### REQ-006: PRD preflight

Before implementation, preflight MUST inspect requirements, acceptance criteria, phases, stack, workspace, artifacts, dependencies, configuration, tooling, design inputs, verification, and delivery policy.

### REQ-007: Conservative reasoning

The reasoning reviewer MUST report only material gaps affecting correctness, architecture, security/privacy, required inputs, dependencies, technology compatibility, design execution, verification, or consequential decisions.

It MUST NOT produce generic best-practice or optional-improvement lists.

### REQ-008: Finding severity

Support:
- BLOCKING
- DECISION_REQUIRED
- DEFERRED
- INFORMATIONAL

Only BLOCKING and DECISION_REQUIRED normally pause execution.

### REQ-009: Artifact discovery

Preflight MUST check actual workspace availability of required artifacts such as PDF, PNG, SVG, Figma exports, APIs, datasets, and configuration files.

### REQ-010: Human artifact gate

A missing artifact needed by the current phase MUST create a persistent human-wait state and allow resume after supply.

### REQ-011: Dependency timing

Dependencies MUST record when they are first required. Later-only dependencies MUST NOT block earlier phases.

### REQ-012: Configuration timing

Later-only credentials, databases, cloud resources, APIs, domains, and environment configuration MUST be deferred rather than blocking earlier phases.

### REQ-013: Technology review

Preflight MUST compare declared, implied, and detected technologies and surface material conflicts or consequential missing choices.

### REQ-014: Design review

Preflight MUST identify material design dependencies including Figma, screenshots, PDF/PNG/SVG, brand assets, and visual approval.

### REQ-015: Human review

The workflow MUST provide a persistent review stage before implementation showing material gaps, blocking inputs, decisions, deferred dependencies, technology/design issues, verification, and delivery implications.

### REQ-016: Question discipline

The engine MUST ask only questions whose answers materially affect the workflow.

### REQ-017: Review pack

Generate only the useful project-understanding documents:
- `TECH.md`
- `ARCHITECTURE.md`
- `JOURNEY.md`
- `DATA-FLOW.md`

Scale documentation to project complexity.

### REQ-018: Selective ADRs

Generate ADRs only for meaningful architectural decisions.

### REQ-019: Execution Contract

After human review, persist a contract containing resolved stack, tools, artifacts, dependencies, decisions, deferred items, verification, implementation constraints, phase readiness, and delivery policy.

Implementation and verification MUST consume this contract.

### REQ-020: Persistent state machine

Preflight, human review, artifact waiting, execution contract, implementation, verification, delivery, and release MUST be persistent and resumable.

New-product bootstrap and existing-product continuation MUST both be first-class persistent, resumable paths in this state machine.

Existing-product execution MUST preserve the same contract/preflight/review/verification guarantees as newly bootstrapped products.

### REQ-021: Verification states

Distinguish:
- VERIFIED
- VERIFICATION_FAILED
- VERIFICATION_UNSUPPORTED
- VERIFICATION_BLOCKED

### REQ-022: Browser verification

React/TypeScript/Vite projects MUST be verifiable without `go.mod`, using declared project verification commands.

### REQ-023: Node verification

Node/JS/TS projects MUST use their declared package manager and verification commands.

### REQ-024: Documentation synchronization

Every implementation PR MUST update all relevant documentation affected by the change.

Relevant documentation includes, where applicable:
- README.md
- User Guide
- CLI help/reference
- architecture/technical documentation
- configuration documentation
- installation documentation
- release documentation
- contributor/developer documentation

The implementation PR MUST NOT intentionally leave documentation stale when the changed behavior affects documented behavior, commands, configuration, installation, workflow, or user-facing output.

### REQ-025: Release documentation update

Every release MUST update release-relevant documentation before the release is finalized.

At minimum, README.md and User Guide MUST reflect the released version wherever a version is explicitly referenced.

Release documentation changes MUST be included in the same release PR or an explicitly linked release-preparation change.

### REQ-026: Primary user installation path

README.md and User Guide MUST present the simplest supported user installation method first.

For released versions, the primary installation example MUST use:

`go install github.com/lanternfold/prd-pr/cmd/prdpr@<version>`

The documentation MUST use the actual release version rather than a placeholder in the released documentation.

Clone/build-from-source instructions MUST be clearly labeled as contributor, developer, fork, or source-development instructions and MUST NOT be presented as the primary installation path for ordinary users.

### REQ-027: Local release installation

After a successful `prd-pr` self-release, the workflow MUST install/update the newly released version on the local machine using the configured/detected installation method.

For a Go-installed CLI, this SHOULD use:

`go install github.com/lanternfold/prd-pr/cmd/prdpr@<released-version>`

The workflow MUST NOT assume an installation method that is not actually configured or detected.

### REQ-028: Local release verification

After installing/updating the released version locally, the workflow MUST invoke the installed CLI and verify that its reported version exactly matches the released version.

For example:

`prdpr --version`

A mismatch MUST result in a failed release/update verification state.

### REQ-029: Feature inventory

During PRD preflight, `prd-pr` MUST extract a concise product-level feature inventory from the PRD.

The feature inventory MUST:
- use short human-readable bullet points;
- represent meaningful user/product capabilities rather than individual low-level requirements;
- avoid duplicating every `REQ-*`;
- avoid inventing capabilities not supported by the PRD;
- map each feature internally to the relevant `REQ-*` and `AC-*` items.

The inventory SHOULD normally be small enough to scan in seconds.

### REQ-030: Feature lifecycle

Each feature MUST have a persisted lifecycle status.

At minimum support:
- PLANNED
- IN_PROGRESS
- IMPLEMENTED
- VERIFIED
- VERIFICATION_FAILED
- NOT_IMPLEMENTED
- BLOCKED

A feature MUST NOT be marked VERIFIED solely because an implementation agent claims it is complete.

### REQ-031: Feature verification mapping

Each feature MUST be linked to one or more acceptance criteria and, where applicable, tests.

The final feature status MUST be derived from implementation and verification evidence.

### REQ-032: Feature completion report

After verification, `prd-pr` MUST produce a concise feature completion report showing:
- feature
- final status
- relevant verification evidence
- optionally the linked REQ/AC identifiers

The report MUST make it immediately clear which planned features were delivered and verified.

### REQ-033: Feature artifact

The feature inventory and final status MUST be persisted in a machine-readable or structured artifact suitable for later reporting.

A human-readable `FEATURES.md` MAY be generated from that source.

### REQ-034: Change isolation and PR creation

Every implementation run that changes a Git repository MUST create a dedicated branch and a Git PR containing the implementation changes.

The PR MUST identify the originating PRD and execution/phase context.

Direct commits to the protected/default branch MUST NOT be the normal implementation path.

### REQ-035: Agent PR review

Before merge, `prd-pr` MUST review the generated PR using an agent/LLM against:
- the PRD requirements
- acceptance criteria
- implementation intent
- relevant tests
- unintended scope changes
- security or correctness risks

The review MUST produce an explicit APPROVED or CHANGES_REQUIRED result.

### REQ-036: Review iteration

If the agent/LLM review returns CHANGES_REQUIRED, the PR MUST NOT merge.

The workflow MUST either:
- return to implementation for another iteration, or
- enter a human-review state when the issue requires a human decision.

After changes, the PR MUST be reviewed again.

### REQ-037: Merge gate

A PR MUST NOT be self-merged unless:
- agent/LLM review is APPROVED
- required automated checks pass
- required human approvals, if configured, are complete
- the PR is mergeable
- no unresolved blocking review findings remain

### REQ-038: Self-merge

When all merge gates pass, `prd-pr` MAY merge the PR automatically according to repository policy.

The merge action MUST be recorded in execution state.

### REQ-039: Post-merge verification

After merge, `prd-pr` MUST verify the resulting default branch state before release.

Release MUST NOT occur against an unverified post-merge state.

### REQ-040: Delivery policy

PRDs MUST support release enabled/disabled, release target, versioning policy, approvals, and post-release instructions.

### REQ-041: Safe release lifecycle

Release MUST require successful implementation, verification, required approvals, and satisfied release prerequisites.

### REQ-042: Self-release

The `prd-pr` repository MUST support automatic release after successful verified `SELF_DEVELOPMENT`, according to repository release policy.

### REQ-043: Local update command

After self-release, report the exact command required to update the user's local `prdpr` installation based on actual installation configuration.

Never invent the command.

### REQ-044: No arbitrary local update

Normal target-product execution MUST NOT modify the user's local `prdpr` installation.

### REQ-045: Release lifecycle states

Distinguish:
- IMPLEMENTED
- VERIFIED
- RELEASE_READY
- RELEASED
- RELEASE_FAILED
- UPDATE_COMMAND_AVAILABLE

### REQ-046: Test requirements

The implementation MUST provide automated verification coverage for the material behaviors listed in the Testing section, including P1 safety regression, supported-stack verification, artifact/dependency gates, human review and resume, Execution Contract persistence, feature lifecycle truth, documentation synchronization, PR review and merge gates, release ordering, local installation/version verification, product-lifecycle orchestration, target identity resolution, existing-product continuation, and security constraints. Any acceptance criterion that cannot be automated MUST be explicitly identified as manual verification.

### REQ-047: Credential handling

Authentication credentials, GitHub tokens, release credentials, model-provider credentials, and other secrets MUST be supplied through supported secure configuration mechanisms and MUST NOT be hard-coded in source, PRDs, tests, generated documents, commits, or PR descriptions.

### REQ-048: Secret logging prohibition

Secrets, access tokens, private keys, credentials, and sensitive environment values MUST NOT be written to normal logs, review artifacts, execution contracts, feature reports, or generated documentation.

### REQ-049: Least privilege

Git/GitHub and release operations MUST use the minimum permissions required for the requested operation. The engine MUST NOT require broader repository permissions merely for convenience.

### REQ-050: Fail closed

If required authentication or authorization is missing, invalid, expired, or ambiguous, the engine MUST stop the affected operation and report a human-actionable failure. It MUST NOT guess credentials or silently downgrade to an unsafe operation.

### REQ-051: LLM review data boundary

The PR review agent MUST receive only the repository/PR/PRD information needed for review and MUST NOT expose secrets or unrelated sensitive workspace data to the model.

### REQ-052: Version and release ordering

For `prd-pr` self-development, the release workflow MUST:
1. merge the approved PR;
2. verify the post-merge default branch;
3. determine and apply the next version/tag according to repository policy;
4. publish the release;
5. install/update the released version locally;
6. verify the local CLI reports exactly the released version.

A release MUST NOT be tagged or published before the required post-merge verification succeeds.

### REQ-053: Documentation version consistency

When README.md, User Guide, release documentation, or installation examples contain an explicit product version, those references MUST be updated consistently as part of the corresponding release.

Released documentation MUST NOT contain placeholders such as `<version>` when an actual release version is known.

### REQ-055: Product-lifecycle entry

Whenever `/prdpr` is invoked, the engine MUST read the PRD, resolve the intended product/repository, and inspect whether that target exists.

The engine MUST NOT assume that every invocation represents a new project.

This lifecycle MUST apply to `/prdpr` and to the engine commands it uses (`prdpr <PRD.md>` and `prdpr prepare`).

### REQ-056: Target product identity resolution

The engine MUST resolve target identity from available evidence:
- PRD-declared product/repository identity when the PRD clearly identifies the target;
- repository/project metadata;
- Studio discovery;
- workspace/project context when an existing workspace/project clearly matches the PRD.

The engine MUST NOT invent repository names.

If the PRD clearly identifies the target repository, the engine MUST use it.
If an existing workspace/project clearly matches the PRD, the engine MUST use it.

### REQ-057: Repository identity cases

The engine MUST distinguish these cases as separate decisions:

1. No target repository exists.
2. An existing repository is the intended target product.
3. An existing repository exists but does not match the intended product.
4. The existing repository is the `prd-pr` orchestrator repository.

Repository existence and repository identity MUST NOT be collapsed into a single decision.

### REQ-058: Ambiguous identity requires a human

If the repository identity cannot be resolved confidently and multiple materially different targets are plausible, the engine MUST create a human decision rather than guessing.

### REQ-059: New-product bootstrap

When the intended target product/repository does not exist, `/prdpr` MUST bootstrap/create the required product/repository according to the existing project/Studio conventions, and only after the PRD contract is VALID.

After bootstrap, execution MUST continue through validation, preflight, human review when materially required, Execution Contract, implementation, verification, and delivery.

### REQ-060: Existing-product continuation

When the intended target product/repository already exists, `/prdpr` MUST treat the PRD as an update/change to that product and continue from the discovered project state.

The existence of a repository MUST NOT, by itself, cause `/prdpr` or `prdpr prepare` to refuse execution.

The engine MUST NOT create a second project merely because the target repository already exists.

### REQ-061: Inspect existing product before change

For an existing target product repository, the engine MUST inspect its current project state and understand the existing product before making changes.

The engine MUST preserve existing project behavior unless the PRD explicitly changes it.

### REQ-062: Existing-product pipeline guarantees

Existing-product execution MUST go through the same PRD contract validation, preflight, human review when materially required, Execution Contract, implementation, verification, Git PR, review, merge, and delivery controls as newly bootstrapped products.

### REQ-063: Prepare existing products

`prdpr prepare` MUST NOT refuse solely because `product_root` already exists or the product is already initialized.

Existing-product preparation MUST be supported for normal target products.

This MUST NOT be implemented by deleting the orchestrator-repository guard.

### REQ-064: Orchestrator protection at resolution layer

The existing-repository guard MUST distinguish ordinary execution from explicitly authorized self-development.

Ordinary product execution against the `prd-pr` orchestrator repository MUST remain refused.

The fact that the orchestrator repository or its `.project` already exists MUST NOT remain the generic refusal for all existing repositories.

That decision MUST be made in the orchestration/target-resolution layer rather than as a generic "repository already exists" implementation refusal.

### REQ-065: Authorized self-development on the orchestrator repository

When the target repository is the `prd-pr` orchestrator repository:

- ordinary product execution MUST remain refused;
- an explicit `SELF_DEVELOPMENT` authorization/mode MUST be required;
- an explicit self-development PRD MUST be allowed to proceed through the dedicated self-development path;
- the engine MUST NOT bypass the safety guard merely because the repository already exists.

Repository existence MUST NOT be treated as authorization.

### REQ-066: First-class bootstrap and continuation states

The persistent state machine MUST represent new-product bootstrap and existing-product continuation as first-class paths.

Both paths MUST remain resumable without losing prior identity, review, contract, or verification decisions.

### REQ-067: PR metadata

A generated implementation PR MUST identify:
- originating PRD;
- execution/run context;
- relevant phase;
- implemented requirements/features where useful.

### REQ-068: Automated checks

The workflow MUST run the configured automated checks on the generated PR.

Required automated checks MUST be a merge gate.

### REQ-069: Lifecycle recording

The engine MUST record in persistent execution state:
- branch creation;
- PR creation;
- review results;
- review iterations;
- checks;
- approvals;
- merge state.

### REQ-070: Unresolved review decisions escalate to a human

If the PR review identifies a material product decision that cannot be resolved from the PRD or Execution Contract, the engine MUST enter human review instead of guessing.

### REQ-071: Version bump follows repository policy

For changes that require a product release, the release workflow MUST determine the required version bump according to the repository's configured versioning policy.

The engine MUST NOT invent a versioning policy.

If the repository already defines a versioning scheme, the workflow MUST follow it.

The engine MUST NOT create arbitrary version bumps merely to satisfy this requirement.

If the repository's versioning policy requires a separate release-preparation commit/PR, the workflow MUST follow that policy.

If release preparation is performed in the implementation PR, that is also acceptable when consistent with repository policy.

### REQ-072: Authoritative version update

When a release is required, the workflow MUST:
1. determine the next release version according to repository policy;
2. update the authoritative version source;
3. update all relevant explicit version references;
4. update release documentation;
5. update README/User Guide installation examples when they contain an explicit version;
6. ensure documentation references are internally consistent;
7. create the required release/version change;
8. verify the version before publishing the release.

### REQ-073: Determine affected documentation

The engine MUST determine which documentation is materially affected by the implementation change.

It MUST NOT leave documented behavior, commands, configuration, installation instructions, workflow instructions, or user-facing behavior intentionally stale.

Documentation changes MUST be included in the implementation PR whenever they are part of that implementation change.

### REQ-074: Self-development release ordering

For `prd-pr` self-development, the workflow MUST enforce this ordering:

implementation → PR creation → PR review → review fixes if required → automated checks → PR merge → post-merge verification → determine version bump → update version → update release documentation → verify release state → publish release → install/update local `prdpr` → verify installed version.

### REQ-075: No release before verified merge

A release MUST NOT be tagged or published before the approved implementation has been merged and the merged default branch has passed required post-merge verification.

The merged repository state MUST be the source of truth for the subsequent release.

Do not begin release/version publication if post-merge verification fails.

### REQ-076: Detect local installation method

After a successful `prd-pr` self-release, the workflow MUST:
1. determine the actual local installation method;
2. install/update the released version using that method;
3. report the exact command used/required to update the local installation.

The engine MUST NOT invent an installation or update command.

For a Go-installed CLI, the expected form is:

`go install github.com/lanternfold/prd-pr/cmd/prdpr@<released-version>`

The engine MUST use the actual configured/detected installation method.

### REQ-077: Local version mismatch failure

After invoking the installed CLI, if the reported version does not exactly match the released version, the workflow MUST enter a failed update/release-verification state.

### REQ-078: Identity mismatch refusal

If an existing repository exists but does not match the intended product, the engine MUST NOT treat it as the target and MUST NOT apply the PRD to it.

The engine MUST ask the human or refuse according to identity-resolution rules rather than guessing.

### REQ-079: Lifecycle documentation

The implementation MUST document the distinction between:
- new product bootstrap;
- existing product continuation;
- protected orchestrator repository;
- explicitly authorized self-development.

That distinction MUST appear in the documentation affected by this change, including user/CLI/workflow documentation where those documents describe `/prdpr` or `prdpr prepare`.

### REQ-080: Existing-product persistence

Existing-product execution MUST remain persistent and resumable from the discovered project state.

A later `/prdpr` or `prdpr prepare` invocation against the same intended product MUST continue from persisted state rather than restarting as a new bootstrap.

# Acceptance Criteria

### AC-001: P1 safety preserved

Verifies REQ-001.

PASS when ordinary orchestrator execution remains refused and explicit SELF_DEVELOPMENT remains the only permitted path for modifying the orchestrator repository.

### AC-002: Multi-stack support

Verifies REQ-002 through REQ-005.

PASS when Go, Node/TS, and React/Vite fixtures are detected and verified with appropriate verifiers, without requiring Go artifacts for non-Go projects.

### AC-003: Preflight

Verifies REQ-006.

PASS when preflight executes after PRD parsing and before implementation and persists its result.

### AC-004: Conservative critique

Verifies REQ-007, REQ-008.

PASS when complete fixtures produce no speculative improvement list and material findings use the supported severity categories.

### AC-005: Artifact discovery

Verifies REQ-009, REQ-010.

PASS when missing current-phase artifacts pause execution and supplied artifacts allow resume.

### AC-006: Dependency timing

Verifies REQ-011, REQ-012.

PASS when later-only dependencies/configuration do not block earlier phases.

### AC-007: Technology/design review

Verifies REQ-013, REQ-014.

PASS when material technology or design dependencies are surfaced and non-material choices do not create unnecessary blockers.

### AC-008: Human review

Verifies REQ-015, REQ-016.

PASS when only material questions are presented and responses persist.

### AC-009: Review pack

Verifies REQ-017, REQ-018.

PASS when useful TECH, architecture, journey, and data-flow documents are generated proportionally and ADRs are selective.

### AC-010: Execution Contract

Verifies REQ-019.

PASS when human review produces a persisted contract consumed by implementation and verification.

### AC-011: Resume

Verifies REQ-020.

PASS when human-wait states resume without losing prior decisions.

### AC-012: Verification states

Verifies REQ-021.

PASS when unsupported, blocked, failed, and verified outcomes are distinguishable.

### AC-013: Browser verification

Verifies REQ-022.

PASS when React/TypeScript/Vite reaches VERIFIED without `go.mod` when its declared verification succeeds.

### AC-014: Node verification

Verifies REQ-023.

PASS when Node/TypeScript fixtures use their declared package manager and verification commands.

### AC-015: Documentation synchronization

Verifies REQ-024.

PASS when a PR changing documented behavior also updates all affected relevant documentation and no affected user-facing instructions remain stale.

### AC-016: Release documentation

Verifies REQ-025.

PASS when every release updates README.md and User Guide version references and those documentation changes are part of the release-preparation change.

### AC-017: Primary installation path

Verifies REQ-026.

PASS when README.md and User Guide present `go install github.com/lanternfold/prd-pr/cmd/prdpr@<released-version>` as the first/simple installation method and place clone/source-build instructions under contributor/developer guidance.

### AC-018: Local installation

Verifies REQ-027.

PASS when a successful self-release installs/updates the released version on the local machine using the actual configured/detected installation method.

### AC-019: Local version verification

Verifies REQ-028.

PASS when the locally installed `prdpr --version` exactly matches the release version; mismatch fails the workflow.

### AC-020: Feature inventory

Verifies REQ-029.

PASS when a representative PRD produces a short feature inventory containing meaningful product capabilities, without one feature per requirement and without invented capabilities.

### AC-021: Feature mapping

Verifies REQ-030, REQ-031.

PASS when every generated feature has persisted status and links to relevant REQ/AC evidence.

### AC-022: Feature verification truth

Verifies REQ-030, REQ-031.

PASS when a feature is marked VERIFIED only after its linked acceptance criteria/tests provide successful verification evidence.

### AC-023: Feature completion report

Verifies REQ-032, REQ-033.

PASS when the final report clearly shows each planned feature and whether it was implemented and verified, and the underlying feature state is persisted.

### AC-024: PR creation

Verifies REQ-034.

PASS when every implementation that changes Git creates a dedicated branch and PR and does not directly commit the normal implementation changes to the protected/default branch.

### AC-025: Agent PR review

Verifies REQ-035, REQ-036.

PASS when the generated PR is reviewed against the PRD and produces explicit APPROVED or CHANGES_REQUIRED output, and CHANGES_REQUIRED prevents merge.

### AC-026: Merge gate

Verifies REQ-037, REQ-038.

PASS when self-merge is impossible until agent review is approved and all configured checks/approvals pass, and successful merge is recorded.

### AC-027: Post-merge verification

Verifies REQ-039.

PASS when the merged default branch is verified before release and release cannot proceed from an unverified post-merge state.

### AC-028: Delivery policy

Verifies REQ-040, REQ-044, REQ-045.

PASS when release is policy-controlled, arbitrary target projects do not update local `prdpr`, and lifecycle states are distinguishable.

### AC-029: Self-release

Verifies REQ-041, REQ-042.

PASS when successfully merged and post-merge-verified self-development can produce the configured release and failed checks cannot release.

### AC-030: Update command

Verifies REQ-043.

PASS when successful self-release reports the exact update command for the actual local installation method.

### AC-031: Test coverage

Verifies REQ-046.

PASS when all material behaviors listed in the Testing section have automated verification coverage, with any non-automatable acceptance criteria explicitly marked for manual verification.

### AC-032: Credential and secret handling

Verifies REQ-047 through REQ-051 and REQ-054.

PASS when secrets are sourced only from secure configuration, never appear in generated artifacts/logs/PRs, least privilege is used, missing credentials fail closed, and the LLM review boundary excludes secrets and unrelated sensitive data.

### AC-033: Release ordering and local verification

Verifies REQ-052.

PASS when self-development merges first, post-merge verification succeeds, then version/tag and release occur, then the released version is installed locally and `prdpr --version` exactly matches the released version.

### AC-034: Documentation version consistency

Verifies REQ-053.

PASS when every release updates explicit version references consistently across README, User Guide, and release/install documentation, and released documentation does not retain `<version>` placeholders when the actual release version is known.

### AC-035: Nonexistent target bootstraps

Verifies REQ-055, REQ-059.

PASS when `/prdpr` against a VALID PRD whose intended target does not exist creates/bootstraps that product according to Studio conventions and does not skip later pipeline gates.

### AC-036: Existing target continues

Verifies REQ-055, REQ-060.

PASS when `/prdpr` against a VALID PRD whose intended target already exists continues against that product from discovered state and does not refuse solely because the repository exists.

### AC-037: Existing repositories are not recreated

Verifies REQ-060.

PASS when an existing intended target is not replaced by a second project/repository merely because it already exists.

### AC-038: Existing repository inspected before implementation

Verifies REQ-061.

PASS when existing-product execution inspects current project state before implementation changes and preserves existing behavior that the PRD does not explicitly change.

### AC-039: Existing-product contract validation and preflight

Verifies REQ-062.

PASS when existing-product execution runs PRD contract validation and preflight before implementation.

### AC-040: Ambiguous identity asks a human

Verifies REQ-056, REQ-058.

PASS when conflicting or materially ambiguous target evidence produces a human decision and does not select a target by guess.

### AC-041: Ordinary execution against prd-pr remains refused

Verifies REQ-001, REQ-057, REQ-064.

PASS when ordinary execution whose resolved target is the `prd-pr` orchestrator repository is refused even if that repository and `.project` already exist.

### AC-042: Explicit SELF_DEVELOPMENT continues

Verifies REQ-065.

PASS when an explicit `SELF_DEVELOPMENT` request whose target is the `prd-pr` orchestrator repository proceeds through the dedicated self-development path.

### AC-043: Prepare does not generically refuse initialized repositories

Verifies REQ-063.

PASS when `prdpr prepare` on an already initialized normal target product is allowed, and refusal occurs only for applicable safety/identity/self-development/preflight/contract reasons rather than generic repository existence.

### AC-044: Existing-product execution is persistent and resumable

Verifies REQ-020, REQ-066, REQ-080.

PASS when existing-product continuation state is persisted and a later invocation resumes without treating the product as a new bootstrap.

### AC-045: Existing-product retains delivery controls

Verifies REQ-062.

PASS when existing-product execution still enforces verification, PR, review, merge, and delivery controls.

### AC-046: Existence is not a self-development bypass

Verifies REQ-065, REQ-001.

PASS when an existing orchestrator repository cannot enter ordinary product execution, and self-development still requires explicit authorization.

### AC-047: Identity mismatch is not treated as the target

Verifies REQ-057, REQ-078.

PASS when a repository that exists but does not match the intended product is not used as the implementation target.

### AC-048: PRs are created for implementation changes

Verifies REQ-034.

PASS when implementation repository changes are delivered through a dedicated branch and Git PR.

### AC-049: PRs contain required context

Verifies REQ-067.

PASS when the generated PR identifies originating PRD, execution/run context, relevant phase, and implemented requirements/features where useful.

### AC-050: Review produces APPROVED or CHANGES_REQUIRED

Verifies REQ-035.

PASS when agent/LLM PR review produces an explicit `APPROVED` or `CHANGES_REQUIRED` result.

### AC-051: CHANGES_REQUIRED prevents merge

Verifies REQ-036.

PASS when a `CHANGES_REQUIRED` review result blocks merge.

### AC-052: Review-fix iterations work

Verifies REQ-036.

PASS when `CHANGES_REQUIRED` returns to implementation, updates the PR, reruns required checks, and reruns PR review.

### AC-053: Required checks and approvals gate merge

Verifies REQ-037, REQ-068.

PASS when merge is impossible while required automated checks or configured human approvals are unsatisfied.

### AC-054: Merge happens only after all gates pass

Verifies REQ-037, REQ-038, REQ-069.

PASS when merge occurs only after agent/LLM review is `APPROVED`, required checks pass, configured human approvals are satisfied, no unresolved blocking findings remain, and the PR is mergeable, and that merge is recorded.

### AC-055: Merged state is verified before release

Verifies REQ-039, REQ-075.

PASS when post-merge verification of the default branch succeeds before any release/version publication starts.

### AC-056: Version bump follows repository policy

Verifies REQ-071.

PASS when the next version is determined from the repository's configured versioning policy and no invented or arbitrary bump is applied.

### AC-057: Authoritative version is updated

Verifies REQ-072.

PASS when a required release updates the authoritative version source and relevant explicit version references before publication.

### AC-058: Affected documentation is updated

Verifies REQ-024, REQ-073.

PASS when documentation materially affected by the implementation is updated in the implementation PR.

### AC-059: Release documentation contains the actual released version

Verifies REQ-025, REQ-053, REQ-072.

PASS when release-relevant documentation that contains explicit product versions references the actual release version and does not retain `<version>` placeholders once that version is known.

### AC-060: README and User Guide installation instructions remain correct

Verifies REQ-026, REQ-053.

PASS when README and User Guide keep `go install github.com/lanternfold/prd-pr/cmd/prdpr@<released-version>` as the primary user installation method with the actual released version substituted, and keep clone/build instructions clearly separated as contributor/developer instructions.

### AC-061: Release cannot happen before post-merge verification

Verifies REQ-075.

PASS when tagging or publishing a release is impossible if post-merge verification has not succeeded.

### AC-062: Self-release follows the required ordering

Verifies REQ-074, REQ-052.

PASS when self-development follows implementation → PR → review → review fixes if required → checks → merge → post-merge verification → version bump → documentation update → release → local installation → exact version verification.

### AC-063: Local released version is installed

Verifies REQ-027, REQ-076.

PASS when a successful self-release installs/updates the local CLI using the actual configured/detected method and reports the exact command used/required.

### AC-064: Installed CLI version matches the release

Verifies REQ-028.

PASS when `prdpr --version` from the installed CLI exactly matches the released version.

### AC-065: Version mismatch causes release/update verification failure

Verifies REQ-077, REQ-028.

PASS when a local installed version that does not exactly match the released version enters a failed update/release-verification state.

### AC-066: Lifecycle documentation distinguishes the four paths

Verifies REQ-079.

PASS when user/CLI/workflow documentation describes new-product bootstrap, existing-product continuation, protected orchestrator repository, and explicitly authorized self-development as distinct behaviors.

### AC-067: Repository existence is not authorization

Verifies REQ-065.

PASS when an existing repository does not grant permission to modify the orchestrator repository without explicit `SELF_DEVELOPMENT`.

### AC-068: Orchestrator guard is not a generic exists refusal

Verifies REQ-064, REQ-063.

PASS when a non-orchestrator initialized repository can be prepared, while ordinary execution against the orchestrator repository remains refused.

### AC-069: Unresolved review decisions escalate to a human

Verifies REQ-070.

PASS when a PR review that identifies a material product decision not resolvable from the PRD or Execution Contract enters human review and does not guess the decision.

# Phases

## P2: Intelligent Orchestration and Controlled Delivery

Objective: Use the P1 self-development capability to implement the remaining P2 orchestration, existing-product continuation, and controlled-delivery features inside the `prd-pr` repository.

Dependencies:
- None. P2 is the single implementation phase in this PRD.

Requirements: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-016, REQ-017, REQ-018, REQ-019, REQ-020, REQ-021, REQ-022, REQ-023, REQ-024, REQ-025, REQ-026, REQ-027, REQ-028, REQ-029, REQ-030, REQ-031, REQ-032, REQ-033, REQ-034, REQ-035, REQ-036, REQ-037, REQ-038, REQ-039, REQ-040, REQ-041, REQ-042, REQ-043, REQ-044, REQ-045, REQ-046, REQ-047, REQ-048, REQ-049, REQ-050, REQ-051, REQ-052, REQ-053, REQ-054, REQ-055, REQ-056, REQ-057, REQ-058, REQ-059, REQ-060, REQ-061, REQ-062, REQ-063, REQ-064, REQ-065, REQ-066, REQ-067, REQ-068, REQ-069, REQ-070, REQ-071, REQ-072, REQ-073, REQ-074, REQ-075, REQ-076, REQ-077, REQ-078, REQ-079, REQ-080

Acceptance Criteria: AC-001, AC-002, AC-003, AC-004, AC-005, AC-006, AC-007, AC-008, AC-009, AC-010, AC-011, AC-012, AC-013, AC-014, AC-015, AC-016, AC-017, AC-018, AC-019, AC-020, AC-021, AC-022, AC-023, AC-024, AC-025, AC-026, AC-027, AC-028, AC-029, AC-030, AC-031, AC-032, AC-033, AC-034, AC-035, AC-036, AC-037, AC-038, AC-039, AC-040, AC-041, AC-042, AC-043, AC-044, AC-045, AC-046, AC-047, AC-048, AC-049, AC-050, AC-051, AC-052, AC-053, AC-054, AC-055, AC-056, AC-057, AC-058, AC-059, AC-060, AC-061, AC-062, AC-063, AC-064, AC-065, AC-066, AC-067, AC-068, AC-069

Implementation Tasks:
- Inspect the current P1 self-development architecture before changing it.
- Move orchestrator-repository protection into the orchestration/target-resolution layer without deleting the guard.
- Implement target product identity resolution from PRD, metadata, Studio discovery, and workspace context.
- Implement new-product bootstrap and existing-product continuation as first-class persistent paths.
- Make `/prdpr` and `prdpr prepare` continue existing intended products instead of refusing solely because `product_root` exists.
- Preserve ordinary refusal against the `prd-pr` orchestrator repository.
- Allow explicit `SELF_DEVELOPMENT` to continue on the dedicated path when the target is the orchestrator repository.
- Ask a human when target identity is materially ambiguous or mismatched.
- Extend the PRD contract with Stack and Delivery sections.
- Implement multi-stack project detection and verifier registry.
- Implement high-reasoning material-gap preflight.
- Implement artifact and dependency timing analysis.
- Implement human review and resumable inputs.
- Implement technology and design review.
- Generate concise review-pack documents and selective ADRs.
- Implement the persistent Execution Contract.
- Implement stack-aware verification.
- Implement concise feature extraction and persisted feature lifecycle tracking.
- Implement feature-to-REQ/AC/test mapping and verification-backed status.
- Implement final feature completion reporting.
- Determine and update documentation affected by each implementation change.
- Document the distinction between new-product bootstrap, existing-product continuation, protected orchestrator repository, and explicitly authorized self-development.
- Make the simple versioned `go install github.com/lanternfold/prd-pr/cmd/prdpr@<version>` path primary in user documentation.
- Move clone/source-build instructions into contributor/developer guidance.
- Implement Git branch/PR creation for every implementation change.
- Include originating PRD, execution/run context, phase, and useful requirement/feature identifiers in PR metadata.
- Run configured automated checks.
- Implement agent/LLM PR review with explicit APPROVED/CHANGES_REQUIRED results.
- Implement review-fix iterations, human escalation for unresolved product decisions, and merge gates.
- Record branch, PR, review, check, approval, and merge state.
- Implement self-merge according to repository policy.
- Implement post-merge verification and refuse release until it succeeds.
- Determine version bumps from repository policy and update the authoritative version source.
- Implement delivery/release policy.
- Implement self-release in the required order, including release documentation updates.
- Detect the actual local installation method, install/update after self-release, and verify `prdpr --version`.
- Preserve P1 safety behavior.
- Add regression, lifecycle-orchestration, identity-resolution, PR lifecycle, merge-gate, release, and feature tests.

Tests: TEST-001, TEST-002, TEST-003, TEST-004, TEST-005, TEST-006, TEST-007, TEST-008, TEST-009, TEST-010, TEST-011, TEST-012, TEST-013, TEST-014, TEST-015, TEST-016, TEST-017, TEST-018, TEST-019, TEST-020, TEST-021, TEST-022, TEST-023, TEST-024, TEST-025, TEST-026, TEST-027, TEST-028, TEST-029, TEST-030, TEST-031, TEST-032, TEST-033, TEST-034, TEST-035, TEST-036, TEST-037, TEST-038, TEST-039, TEST-040, TEST-041, TEST-042, TEST-043, TEST-044, TEST-045, TEST-046, TEST-047, TEST-048, TEST-049, TEST-050, TEST-051, TEST-052, TEST-053, TEST-054, TEST-055, TEST-056, TEST-057, TEST-058, TEST-059, TEST-060, TEST-061

Definition of Done:
- All requirements and acceptance criteria pass.
- P1 self-development safety remains intact.
- `/prdpr` bootstraps nonexistent intended targets and continues existing intended targets.
- Ordinary execution against `prd-pr` remains refused; explicit `SELF_DEVELOPMENT` uses the dedicated path.
- Go workflows remain compatible.
- React/Vite and Node/TS projects can be verified.
- Preflight is conservative and material-gap-only.
- Human review is persistent and resumable.
- Artifacts and dependencies are phase-aware.
- Execution Contract is persisted and consumed.
- Review-pack documentation is useful and proportional.
- Implementation follows implementation → PR → review → checks → merge → post-merge verification → version bump → documentation update → release → local installation → exact version verification.
- Release is policy-controlled.
- `prd-pr` can self-release after successful verified self-development.
- The correct local update command is reported.
- The released version is installed locally and `prdpr --version` matches the release version.
- Relevant documentation is synchronized with implementation changes and releases.
- User installation documentation presents versioned `go install github.com/lanternfold/prd-pr/cmd/prdpr@<version>` first, with source-cloning instructions for contributors.
- Security constraints are enforced and secrets are not exposed.
- All tests pass.

# Testing

Cover Go regression, React/Vite, Node/TS, unsupported projects, artifact gates, deferred dependencies, technology conflicts, no-gap review, human review, resume, Execution Contract, existing-product continuation, target resolution, release policy, self-release, update commands, and P1 safety regression.

TEST-001: P1 orchestrator guard regression.

TEST-002: Go regression.

TEST-003: React/Vite verification.

TEST-004: Node/TypeScript verification.

TEST-005: Unsupported project classification.

TEST-006: Blocking artifact and human-wait/resume.

TEST-007: Deferred dependency/configuration.

TEST-008: Technology conflict requiring human decision.

TEST-009: Complete PRD with no speculative critique.

TEST-010: Human review persistence.

TEST-011: Execution Contract persistence and consumption.

TEST-012: Review-pack and selective ADR behavior.

TEST-013: Feature extraction produces a short product-level inventory.

TEST-014: Feature mapping links features to REQ/AC evidence.

TEST-015: Feature status cannot become VERIFIED without successful verification evidence.

TEST-016: Final feature completion report correctly reflects implementation and verification state.

TEST-017: Documentation affected by a change is updated in the implementation PR.

TEST-018: Release preparation updates README and User Guide version references.

TEST-019: README and User Guide present versioned `go install github.com/lanternfold/prd-pr/cmd/prdpr@<version>` as the primary user installation path and separate contributor clone/build instructions.

TEST-020: Git branch and PR creation for implementation changes.

TEST-021: Agent PR review and CHANGES_REQUIRED loop.

TEST-022: Self-merge is blocked until review approval and required checks pass, then post-merge verification and release occur in order.

TEST-023: Released version is installed locally and `prdpr --version` exactly matches the release version; mismatch fails the workflow.

TEST-024: Secrets do not appear in logs, generated artifacts, PR descriptions, or source.

TEST-025: Missing/invalid credentials fail closed and least-privilege permissions are enforced.

TEST-026: Self-development release ordering is merge → post-merge verify → version/tag → release → local install → local version verify.

TEST-027: Documentation version references are synchronized during release.

TEST-028: `/prdpr` with a nonexistent intended target bootstraps the product after a VALID contract.

TEST-029: `/prdpr` with an existing intended target continues against that product.

TEST-030: Existing repositories are not recreated unnecessarily.

TEST-031: Existing repository state is inspected before implementation.

TEST-032: Existing-product execution runs contract validation and preflight.

TEST-033: Target resolution uses a clearly identified PRD repository or a clearly matching workspace.

TEST-034: Ambiguous repository identity results in human review rather than guessing.

TEST-035: An existing repository that does not match the intended product is not used as the target.

TEST-036: Ordinary execution against `prd-pr` remains refused when the repository already exists.

TEST-037: Explicit `SELF_DEVELOPMENT` against `prd-pr` proceeds through the dedicated self-development path.

TEST-038: `prdpr prepare` succeeds for an already initialized non-orchestrator target product.

TEST-039: `prdpr prepare` still refuses ordinary execution against the orchestrator repository.

TEST-040: Existing-product execution remains persistent and resumable.

TEST-041: Dedicated implementation branch creation.

TEST-042: Git PR creation for implementation changes.

TEST-043: PR metadata includes originating PRD, execution/run context, and relevant phase.

TEST-044: Configured automated checks are run and gate merge.

TEST-045: Agent/LLM review APPROVED allows the merge-gate path to continue.

TEST-046: Agent/LLM review CHANGES_REQUIRED prevents merge.

TEST-047: Review-fix iteration updates the PR, reruns checks, and reruns review.

TEST-048: Unresolved material review decisions escalate to a human.

TEST-049: Merge gate blocks merge until review, checks, and configured approvals pass.

TEST-050: Successful merge is recorded after all gates pass.

TEST-051: Post-merge verification failure blocks release.

TEST-052: Version bump follows the repository's configured versioning policy.

TEST-053: Documentation synchronization for implementation changes.

TEST-054: Release documentation contains the actual released version.

TEST-055: Release ordering forbids publish before verified merge.

TEST-056: Self-release follows the required full ordering.

TEST-057: Local installation uses the actual configured/detected method.

TEST-058: Local `prdpr --version` exactly matches the released version.

TEST-059: Local version mismatch enters failed update/release-verification.

TEST-060: Documentation distinguishes bootstrap, continuation, protected orchestrator, and authorized self-development.

TEST-061: P1 self-development safety regression remains covered when `.project` already exists.

# Testing Expectations

Automated verification is required for all TEST-* items that are technically automatable.

For this Go CLI repository, the implementation MUST keep the existing repository test suite passing and MUST provide automated coverage for the listed TEST-* behaviors. Test file layout may follow the existing repository conventions.

At minimum, local verification MUST include:
- the repository's Go test suite;
- build verification;
- targeted tests for multi-stack detection and verifier selection;
- state persistence/resume tests;
- existing-product continuation and target-resolution tests;
- security/secret-redaction tests;
- Git PR/merge-gate tests;
- self-release ordering and local-version verification tests.

Manual verification is permitted only for acceptance criteria that cannot be objectively automated, and those criteria MUST be explicitly identified as manual.

# Definition of Done

P2 is complete when:
- the PRD contract validates without structural or security blockers;
- the P1 self-development arm remains safe and functional;
- `/prdpr` is a product-lifecycle orchestrator for both new and existing products;
- ordinary execution against `prd-pr` remains refused and explicit `SELF_DEVELOPMENT` remains the dedicated authorized path;
- `prdpr prepare` does not generically refuse initialized non-orchestrator repositories;
- the orchestrator supports conservative preflight, material-gap-only review, artifact/dependency timing, human review, resume, and persistent Execution Contracts;
- Go, Node/JS/TS, and React/Vite projects are correctly detected and verified without requiring unrelated stack artifacts;
- feature inventory and verification-backed lifecycle status are persisted and reported;
- relevant documentation is synchronized;
- implementation changes are isolated in Git branches and PRs;
- agent PR review, review-fix iteration, merge gates, and post-merge verification are enforced;
- the complete lifecycle is implementation → PR → review → checks → merge → post-merge verification → version bump → documentation update → release → local installation → exact version verification;
- release is policy-controlled and self-release follows the required ordering;
- the released version is installed locally using the actual configured/detected method and `prdpr --version` exactly matches it;
- exact update instructions are reported;
- security constraints are enforced and secrets are not exposed;
- all required automated tests pass.

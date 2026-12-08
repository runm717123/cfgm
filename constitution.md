<!--
Sync Impact Report
Version change: 1.0.0 → 1.1.0
Sections amended: Engineering Standards and Review and Verification
Rationale: keep maintainer-only setup out of public materials and avoid
standalone tests for CI workflow files.
Transition: check open changes against these rules before merge.
Sections removed: None
Follow-up TODOs: None
-->
# Code Constitution

## Core Principles

### I. Readability First

Code MUST use names that express intent and control flow that a reviewer can follow directly.
When a compact expression obscures intent, authors MUST prefer named intermediate values or
explicit steps, even when that takes more lines. Comments MUST explain constraints or decisions
that are difficult to infer from the code.

### II. Maintainable Design

Changes MUST follow established project conventions and reuse existing behavior when its contract
fits. Extract shared logic when it gives a rule a single clear owner. Any new abstraction MUST
have a current use case and a responsibility that reviewers can identify from its interface.

### III. Behavior-Based Testing

Changes that introduce or alter behavior MUST have automated coverage at the lowest layer that can
verify the affected contract. Tests MUST assert observable outcomes and cover relevant failure
paths and boundary conditions. When behavior depends on interactions between components, coverage
MUST exercise the affected boundary through a supported entry point.

### IV. Regression Verification

Bug fixes MUST include a regression test that reproduces the failure on the prior implementation
and passes with the fix. When automated reproduction is impractical, the change record MUST explain
why and provide repeatable verification steps with their observed results.

### V. Compatibility

Changes MUST preserve supported interfaces and existing data unless the specification explicitly
changes the contract. A breaking change MUST identify affected callers or data and document the
steps needed to migrate them before release.

## Engineering Standards

Changed files MUST follow the project's configured formatting, linting, and type-checking rules
where applicable. Refactoring MUST preserve behavior. Changes to setup, commands, configuration, or
public contracts MUST update the affected documentation in the same change.

Public documentation and pull request descriptions MUST describe only
contributor-visible behavior and validation. They MUST NOT include private
maintainer setup, including credential values or names, account configuration,
private endpoints, or deployment details. Keep those instructions in a private
maintainer runbook. Workflow files MAY reference the credentials by name when
required to run, but MUST NOT contain their values.

## Review and Verification

Before merge, authors MUST run the tests and configured checks relevant to the change and record the
results in the change record. If a check cannot run, the record MUST explain the blocker and list
the verification performed. Reviewers MUST check that the implementation is readable, that coverage
matches the affected behavior, and that any compatibility impact is documented.

Do not add standalone tests for CI workflow files.

## Governance

This constitution governs feature specifications, implementation plans, and code reviews. Amendments
MUST describe the proposed change, its rationale, and any transition for existing work. Project
maintainers MUST approve amendments before they take effect. Reviewers MUST resolve violations
before merge. Any exception MUST record the affected rule, its justification, maintainer approval,
and the condition for revisiting it.

Constitution versions use semantic versioning. Incompatible removals or redefinitions require a
major bump. New principles or materially expanded requirements require a minor bump. Wording fixes
that leave obligations intact require a patch bump. Each amendment MUST update the version and
last-amended date and preserve the original ratification date.

**Version**: 1.1.0 | **Ratified**: 2026-11-24 | **Last Amended**: 2026-12-08

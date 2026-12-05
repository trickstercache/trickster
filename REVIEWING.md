# Trickster Reviewing Guide

This document covers who may review Pull Requests for the Trickster project, how many approvals a Pull Request needs, and how to conduct a review that meets the project's standards. Everyone who reviews a Pull Request, whether the review is binding or unofficial, is expected to read and follow it.

## Who Reviews

Binding reviews are provided by two roles, both described in the [Contributor Ladder](./CONTRIBUTOR_LADDER.md):

- **Maintainers**, listed in the [MAINTAINERS](./MAINTAINERS.md) file, review Pull Requests across the project.
- **Reviewers**, members of the [@trickstercache/reviewers](https://github.com/orgs/trickstercache/teams/reviewers/members) team, review Pull Requests in their areas of expertise, generally when engaged by a Maintainer or the author.

### Unofficial Review Guidelines

Any Community Participant or Contributor is welcome to leave an unofficial, non-binding review on a Pull Request, so long as it follows these guidelines:

- The review adheres to the [Values](#values) below, including [Inclusion](#inclusion) and [Sustainability](#sustainability).
- An unofficial review can point out issues, bugs, best practices and other concerns, but should not directly ask the author to make changes.
  - Good: "I found a few issues that might warrant further review:"
  - Bad: "Please make the following changes:"
- An unofficial review should not include priority designations on its findings (e.g., P1, P2). Official reviews may or may not include them.
- Reviews should not be left on draft Pull Requests. A draft, by definition, is not yet ready for review.

## Approval Requirements

- A Pull Request requires **one** approving review before it can be merged.
- **Final merge approval is limited to Maintainers.** A Reviewer's approval is a binding technical review of the change, but it does not by itself authorize a merge. A Maintainer gives the final approval and performs the merge.
- All required CI checks must pass before a Pull Request is merged.
- Every commit must carry a DCO sign-off.

These requirements are enforced by the branch protection rules on the `main` branch. If this document and the repository's settings ever disagree, the Maintainers will correct whichever is out of date.

## Values

All reviewers must abide by the [Code of Conduct](./CODE_OF_CONDUCT.md), and are protected by it. The following describes how it applies to reviewing.

### Inclusion

Be welcoming, and help the author succeed. Not every Pull Request will be merged, but every author should come away willing to contribute again. Answer the questions they did not know to ask, and offer concrete help when they appear stuck.

### Sustainability

Reviewing is done as time permits, and reviewers are encouraged to keep healthy boundaries:

- Authors are expected to meet the baseline in the [Contributing Guidelines](./CONTRIBUTING.md) before asking for a review, including tests, the DCO sign-off and the AI disclosure. It is fine to ask for these before reviewing further.
- Draft Pull Requests are not ready for review. Wait until the author marks them ready.
- If your availability changes, say so on the Pull Request so that someone else can pick it up.
- If an author's conduct does not follow the Code of Conduct, you are not obliged to continue the review. Raise it with the Maintainers.

### Trust

A review builds or erodes the trust the community places in the project:

- **Transparency**: If a Pull Request will not be merged, say why clearly and close it. If it will not be reviewed for a while, let the author know.
- **Integrity**: Put the project's interests ahead of personal relationships and company affiliations when deciding whether a change should be merged.
- **Stability**: Approve only when the change will not harm the project's correctness, performance or security. A delayed review or a deadline is not a reason to lower the bar.

## Process

1. **Request.** Opening a Pull Request automatically requests a review from the Maintainers through the [CODEOWNERS](./CODEOWNERS) file. A Maintainer may also engage one or more Reviewers who have expertise in the area being changed. Authors may ask for a review on the Pull Request or in the `#trickster` channel on the CNCF Slack instance.
2. **Review.** Reviewers read the change against the checklist below and leave feedback on the Pull Request, so that the discussion stays public. Be specific about what needs to change and why, and distinguish what must be fixed before merging from what is a suggestion. Official reviews may attach priority designations to findings.
3. **Iterate.** The author responds to feedback and pushes changes. Review the updates promptly where you can, and re-approve if a previous approval was made against an earlier revision.
4. **Approve.** When the change is ready, approve it. A Reviewer's approval signals to the Maintainers that the change is technically sound in the Reviewer's area.
5. **Merge.** A Maintainer gives final approval and merges once the approval requirements above are met.

A reviewer should not be the approver for a change they authored or co-authored.

## Checklist

**Scope and fit**

- [ ] Does the change belong in Trickster, and is it useful to the broader community?
- [ ] Is the Pull Request focused on one change, and targeting the correct branch?
- [ ] Does the description explain what changed and why, and include the AI disclosure?
- [ ] Are all commits signed off?

**Correctness**

- [ ] Does the change do what it says, including in error paths and edge cases?
- [ ] Is it safe under concurrency? Would the race detector have a chance to catch a problem here?
- [ ] Does it change existing behavior or configuration in a way that would break current users? If so, is that intended, documented and reflected in the release notes?

**Performance**

Trickster is a proxy cache, and a cache that is slower than the origin is of no use.

- [ ] Does the change add work to the request path? If so, is it necessary?
- [ ] Does it avoid needless heap allocations, repeated work inside loops and quadratic patterns?
- [ ] For changes to performance-sensitive code, are there benchmarks or measurements to support it?

**Security**

- [ ] Does the change handle untrusted input from clients and origins safely?
- [ ] Does it avoid logging or exposing credentials and other sensitive values?
- [ ] Do new dependencies come from reputable sources under licenses compatible with Apache 2.0?

**Tests and documentation**

- [ ] Does new and changed code have accompanying tests, maintaining the project's coverage rate?
- [ ] Do the tests assert on behavior, and would they fail if the change were reverted?
- [ ] Is user-facing behavior documented under `docs/`, and are new configuration options reflected in the example configurations?
- [ ] Do code comments make the intent clear where it is not obvious from the code itself?

## Changes to This Guide

Changes to this guide, including the approval requirements, are made by Pull Request and decided by the Maintainers following the decision-making process in the [Governance](./GOVERNANCE.md) document.

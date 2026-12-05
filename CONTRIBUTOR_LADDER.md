# Trickster Contributor Ladder

This document describes the roles in the Trickster community, what each role is responsible for, and how a community member moves from one role to the next, up to and including Maintainer. It elaborates on the [Governance](./GOVERNANCE.md) document, which remains authoritative if the two ever disagree.

Everyone participating in the Trickster community, in any role, is expected to follow the [Code of Conduct](./CODE_OF_CONDUCT.md).

## Roles at a Glance

| Role | Summary | How it is attained |
|---|---|---|
| [Community Participant](#community-participant) | Uses Trickster and takes part in the community | Show up |
| [Contributor](#contributor) | Has had a contribution accepted into the project | First merged Pull Request or equivalent accepted contribution |
| [Reviewer](#reviewer) | Provides binding reviews of Pull Requests in their areas of expertise | Nomination and consensus of the Maintainers |
| [Maintainer](#maintainer) | Stewards the project, its direction, releases and community | Nomination by a sitting Maintainer and a vote of the Maintainers |
| [Project Lead](#project-lead) | Maintainer holding the final say when consensus cannot be reached | Election by the Maintainers |

Advancement is based on sustained, demonstrated contribution and good judgment. It is never based on employer, and no company is entitled to a seat in any role. The time frames and contribution counts below are guidelines that describe what a typical successful nomination looks like. They are not quotas, and, apart from the Maintainer verification requirement, are not hard rules; Maintainers weigh the quality and impact of contributions over their quantity.

Contributions of every kind count toward advancement: code, tests, documentation, issue triage, design discussion, release work, deployment artifacts, community support and advocacy.

## Community Participant

Anyone who uses Trickster or engages with the project is a Community Participant. No approval is needed.

Participants are encouraged to:

- Ask and answer questions in the `#trickster` channel on the CNCF Slack instance and in GitHub Issues
- File detailed bug reports and feature requests
- Try out release candidates and beta releases, and report what they find
- Add their organization to the [Adopters](./ADOPTERS.md) list

## Contributor

A Contributor is anyone who has had a contribution accepted into a repository in the `trickstercache` GitHub organization.

**Responsibilities**

- Follow the [Contributing Guidelines](./CONTRIBUTING.md), including the DCO sign-off and the policy on AI-assisted development tools
- Respond to review feedback on their own Pull Requests
- Be available, within reason, to help with defects found in their contributions

**How to become a Contributor**

- Have a Pull Request merged, or make an equivalent non-code contribution that the Maintainers accept

## Reviewer

A Reviewer is a Contributor with proven expertise in one or more areas of the project, whose Pull Request reviews are binding. Reviewers are members of the [@trickstercache/reviewers](https://github.com/orgs/trickstercache/teams/reviewers/members) GitHub team.

**Responsibilities**

- Review Pull Requests in their areas of expertise, as time permits, following the [Reviewing Guide](./REVIEWING.md)
- Hold contributions to the project's standards for correctness, performance, test coverage and security
- Help Contributors get their Pull Requests into a mergeable state
- Help triage Issues in their areas of expertise

**Privileges**

- May approve Pull Requests
- May be assigned Issues and requested as a reviewer directly

**What a typical nomination looks like**

- Active in the project for about six months or more
- Author of several merged, non-trivial Pull Requests
- A record of helpful, constructive unofficial reviews on other Contributors' Pull Requests
- Working knowledge of the code base in at least one area of the project
- Two-factor authentication enabled on their GitHub account

**How to become a Reviewer**

1. A Maintainer nominates the Contributor, or the Contributor nominates themselves or is nominated by anyone in the community by emailing <cncf-trickster-maintainers@lists.cncf.io>.
2. The Maintainers discuss the nomination and decide by consensus, following the decision-making process in the [Governance](./GOVERNANCE.md) document.
3. On acceptance, a Maintainer adds the new Reviewer to the `@trickstercache/reviewers` team.

## Maintainer

Maintainers are the stewards of the Trickster project. They are listed in the [MAINTAINERS](./MAINTAINERS.md) file and are members of the [@trickstercache/maintainers](https://github.com/orgs/trickstercache/teams/maintainers) GitHub team.

**Responsibilities**

- Everything expected of a Reviewer, across the project or within their stated focus areas
- Engage with Issues and Pull Requests as time permits, and be especially responsive to @mentions
- Take part in decisions about project direction, the roadmap, releases and governance
- Respond to security reports and help coordinate fixes and disclosure
- Mentor Contributors and Reviewers, and identify candidates for advancement
- Vote on Project Lead elections, governance changes and Emeritus nominations
- Represent the project to the CNCF and the wider community in a vendor-neutral way
- Keep their own entry in the MAINTAINERS file accurate, updating their listed affiliation within 30 days of a change in employment

**Privileges**

- Merge rights on the project's repositories
- Binding votes as described in the [Governance](./GOVERNANCE.md) document
- Membership on the Maintainers mailing list
- May cut releases and administer the project's GitHub organization and other project infrastructure

**What a typical nomination looks like**

- Active in the project for one year or more, including being active as a Reviewer (or contributing at an equivalent level) for the last 6 months.
- A sustained record of substantial contributions to the project
- A record of thorough, sound reviews of other Contributors' work
- Demonstrated good judgment about the project's scope, design principles and performance goals
- Constructive and respectful collaboration with the community
- Intent to remain involved with the project for the foreseeable future
- Expertise in a domain where the project needs help

**Identity and competency verification**

Unlike the guidelines above, this is a requirement. Maintainers hold merge rights, binding votes and administrative access to the project, so every nomination must be made by a sitting Maintainer who affirms, from their own direct knowledge, that:

- a real person is behind the nominee's GitHub account, and
- that person holds the general and project-specific competencies needed to serve as a Maintainer.

In practice, this means the nominating Maintainer has met the nominee in person, or has had enough video conferences and other direct interactions with them that there is no doubt on either point. A contribution history alone, however strong, does not satisfy this requirement.

### How to become a Maintainer

1. **Nomination.** A sitting Maintainer nominates a Contributor or Reviewer to the other Maintainers, describing the nominee's contributions and the focus areas they would cover. By making the nomination, the Maintainer makes the affirmations described under identity and competency verification above.
2. **Recommendation.** A nomination can also begin outside the Maintainers. Qualified Contributors may recommend themselves by emailing <cncf-trickster-maintainers@lists.cncf.io> with the recommendation and an affirmation that they meet the criteria in this document. A recommendation is not itself a nomination: a sitting Maintainer who can make the required affirmations on the candidate's behalf must sponsor it by formally nominating the candidate. A recommendation that no Maintainer sponsors is declined.
3. **Vote.** Every nomination is brought to a vote of the Maintainers to either Accept or Decline, following the decision-making process in the [Governance](./GOVERNANCE.md) document. Candidates who are declined, at either the recommendation or the vote, are given feedback on what would strengthen a future attempt, and may be recommended or nominated again.
4. **Public record.** On acceptance, a Pull Request is opened adding the new Maintainer to the [MAINTAINERS](./MAINTAINERS.md) file with their name, contact information, affiliation and focus areas. Current Maintainers record their agreement on that Pull Request before it is merged.
5. **Onboarding.** Once the Pull Request merges, the Project Lead or another Maintainer:
   - confirms the new Maintainer has two-factor authentication enabled on their GitHub account
   - adds them to the `@trickstercache/maintainers` GitHub team
   - adds them to the Maintainers mailing list
   - updates the Maintainer list in the organization's [.project](https://github.com/trickstercache/.project) repository
   - updates the project's `security-insights.yml` file

## Project Lead

The Project Lead is a Maintainer elected by the Maintainers to a one-year term. The role, its term and the election process are defined in the [Governance](./GOVERNANCE.md) document. Any Maintainer is eligible to stand for Project Lead.

## Stepping Down and Emeritus Status

Circumstances change, and stepping back from a role is a normal part of a healthy project.

- A Reviewer or Maintainer may step down at any time by notifying the Maintainers.
- When a Reviewer or Maintainer has not been active in the project for about six months, the Maintainers will reach out to ask whether they wish to continue in the role.
- Outgoing Maintainers who have made significant contributions to the project remain in the MAINTAINERS file with Emeritus status, unless they decline the designation. Emeritus status is determined by nomination and a majority vote of the remaining Maintainers.
- Emeritus Maintainers hold no merge rights or binding votes, but their history with the project is valued and they are welcome to return to an active role through the nomination process above.
- A Reviewer or Maintainer is only removed involuntarily under the conditions set out in the [Governance](./GOVERNANCE.md) document.

**Offboarding**

When a Maintainer steps down or is removed, a Pull Request is opened updating the [MAINTAINERS](./MAINTAINERS.md) file, and the Project Lead or another Maintainer:

- removes them from the `@trickstercache/maintainers` GitHub team and from any other project infrastructure they administer
- removes them from the Maintainers mailing list
- updates the Maintainer list in the organization's [.project](https://github.com/trickstercache/.project) repository
- updates the project's `security-insights.yml` file

When a Reviewer steps down, a Maintainer removes them from the `@trickstercache/reviewers` team.

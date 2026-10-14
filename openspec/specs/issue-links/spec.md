# issue-links Specification

## Purpose

Links tie an issue to where it came from or what it depends on (a pull request, a Linear issue, a Slack thread, a file), each with a canonical ref so the same thing is recognised wherever it is linked.

## Requirements

### Requirement: Recognising a link
Adding a link SHALL take a URL or path and derive its kind and ref:

| Input | Kind | Ref |
|---|---|---|
| `https://github.com/{owner}/{repo}/pull/{n}` (any trailing path) | `github_pr` | `{owner}/{repo}#{n}` |
| `https://github.com/{owner}/{repo}/issues/{n}` | `github_issue` | `{owner}/{repo}#{n}` |
| `https://linear.app/{workspace}/issue/{KEY-n}` (any trailing slug) | `linear_issue` | `{KEY-n}` |
| `https://{workspace}.slack.com/archives/{channel}/p{digits}`, with `thread_ts` when present | `slack_thread` | `{channel}/{ts}`, ts written as seconds.microseconds, the thread's root when `thread_ts` is given |
| An absolute path, a `~/` path or a `file://` URL | `file` | the absolute path |
| Any other `http` or `https` URL | `url` | the URL without its fragment |

Owner and repo in GitHub refs SHALL be lower-cased. Anything else SHALL be rejected. The URL as given SHALL be kept.

#### Scenario: Pull request
- **WHEN** `https://github.com/Acme/Repo/pull/12/files` is added
- **THEN** the link is `github_pr` with ref `acme/repo#12`

#### Scenario: Linear issue
- **WHEN** `https://linear.app/acme/issue/ABC-123/fix-the-thing` is added
- **THEN** the link is `linear_issue` with ref `ABC-123`

#### Scenario: Slack reply in a thread
- **WHEN** `https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=1699999999.000100` is added
- **THEN** the link is `slack_thread` with ref `C0123/1699999999.000100`

#### Scenario: Not a link
- **WHEN** `see the thing` is added as a link
- **THEN** it is rejected

### Requirement: Links on an issue
An issue SHALL have any number of links. Adding a link whose ref the issue already has SHALL be rejected. The same ref MAY be linked from several issues. Removing a link SHALL delete it from that issue only.

#### Scenario: Same ref twice
- **WHEN** issue 4 links to `acme/repo#12` and `https://github.com/acme/repo/pull/12` is added to it again
- **THEN** it is rejected

#### Scenario: Shared ref
- **WHEN** issues 4 and 7 both link to `ABC-123`
- **THEN** both links are stored

### Requirement: Cached link state
Each link SHALL hold a cached title, a short state, a detail document and the time it was last checked. All four SHALL be empty for a new link. This change SHALL NOT fill them.

#### Scenario: New link
- **WHEN** a link is added
- **THEN** its title, state, detail and checked time are empty

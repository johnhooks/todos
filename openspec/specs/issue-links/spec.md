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

Owner and repo in GitHub refs SHALL be lower-cased, and `{n}` SHALL be written without leading zeros. A GitHub URL with an empty owner or repo or a number of zero, and a Slack URL with an empty channel, SHALL be recognised as a plain `url`. A `thread_ts` that is not digits, a dot and six digits SHALL be ignored, so the ref names the linked message itself. Input that holds a line break or another control character SHALL be rejected, as SHALL input whose ref would begin or end with a space, and input that matches no row. The rejection SHALL name the input. The URL as given, without surrounding space, SHALL be kept.

#### Scenario: Pull request
- **WHEN** `https://github.com/Acme/Repo/pull/12/files` is added
- **THEN** the link is `github_pr` with ref `acme/repo#12`

#### Scenario: Leading zeros
- **WHEN** `https://github.com/acme/repo/pull/012` is added
- **THEN** the link is `github_pr` with ref `acme/repo#12`

#### Scenario: GitHub URL without a repo
- **WHEN** `https://github.com/acme//pull/1` is added
- **THEN** the link is `url` with that URL as its ref

#### Scenario: Linear issue
- **WHEN** `https://linear.app/acme/issue/ABC-123/fix-the-thing` is added
- **THEN** the link is `linear_issue` with ref `ABC-123`

#### Scenario: Slack reply in a thread
- **WHEN** `https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=1699999999.000100` is added
- **THEN** the link is `slack_thread` with ref `C0123/1699999999.000100`

#### Scenario: Thread timestamp that is not one
- **WHEN** `https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=soon` is added
- **THEN** the link is `slack_thread` with ref `C0123/1700000000.123456`

#### Scenario: Line break
- **WHEN** a path holding a line break is added
- **THEN** it is rejected

#### Scenario: Not a link
- **WHEN** `see the thing` is added as a link
- **THEN** it is rejected with a message naming `see the thing`

### Requirement: Links on an issue
An issue SHALL have any number of links, and keeps them whatever its status. Links SHALL be added to and removed from an issue that is not deleted, whatever its status. Adding a link whose ref the issue already has SHALL be rejected. The same ref MAY be linked from several issues. Links given when an issue is added SHALL be stored in the same write as the issue: if any is rejected, including two with the same ref, neither the issue nor any link is stored. Removing a link SHALL name the issue and the link's URL, path or ref, matched as in Matching a link, and SHALL delete it from that issue only. Naming a link the issue does not have SHALL fail with a not-found error.

#### Scenario: Same ref twice
- **WHEN** issue 4 links to `acme/repo#12` and `https://github.com/acme/repo/pull/12` is added to it again
- **THEN** it is rejected

#### Scenario: Shared ref
- **WHEN** issues 4 and 7 both link to `ABC-123`
- **THEN** both links are stored

#### Scenario: Link on a done issue
- **WHEN** issue 4 is done and `https://github.com/acme/repo/pull/12` is added to it
- **THEN** the link is stored and issue 4 stays done

#### Scenario: Links with a new issue
- **WHEN** an issue is added with `https://github.com/acme/repo/pull/12` and `https://linear.app/acme/issue/ABC-123`
- **THEN** the issue is stored with both links, in one changeset

#### Scenario: Bad link with a new issue
- **WHEN** an issue is added with `https://github.com/acme/repo/pull/12` and `see the thing`
- **THEN** it is rejected, and neither the issue nor a link is stored

#### Scenario: Remove by ref
- **WHEN** issues 4 and 7 link to `https://github.com/acme/repo/pull/12` and `acme/repo#12` is removed from issue 4
- **THEN** issue 4 no longer has the link, and issue 7 still does

#### Scenario: Remove a link the issue lacks
- **WHEN** `ABC-123` is removed from issue 4 and issue 4 does not link to it
- **THEN** it fails with a not-found error

### Requirement: Cached link state
Each link SHALL hold a cached title, a short state, a detail document and the time it was last checked. All four SHALL be empty for a new link. This change SHALL NOT fill them.

#### Scenario: New link
- **WHEN** a link is added
- **THEN** its title, state, detail and checked time are empty
### Requirement: Matching a link
A URL, path or ref given to find a link SHALL match the link whose ref it names. Input recognised as a link SHALL match by its ref. Otherwise, a GitHub ref `{owner}/{repo}#{n}` SHALL match whatever the case of owner and repo and with leading zeros dropped from `{n}`, a Linear key SHALL match whatever its case, and anything else SHALL match a ref exactly. Filtering issues by link and removing a link SHALL both match this way.

#### Scenario: Typed GitHub ref in another case
- **WHEN** issue 4 links to `https://github.com/acme/repo/pull/12` and issues are listed with the link `ACME/Repo#12`
- **THEN** issue 4 is returned

#### Scenario: Typed Linear key in lower case
- **WHEN** issue 4 links to `https://linear.app/acme/issue/ABC-123` and `abc-123` is removed from issue 4
- **THEN** issue 4 no longer has the link

#### Scenario: URL matches its ref
- **WHEN** issue 4 links to `https://github.com/acme/repo/pull/12` and issues are listed with the link `https://github.com/acme/repo/pull/12/files`
- **THEN** issue 4 is returned

### Requirement: Command line
`todos link <id> <url>...` SHALL add each URL or path as a link on the issue. `todos unlink <id> <url-or-ref>...` SHALL remove each named link from the issue. Each link SHALL be its own write, so a rejected one does not stop the rest. Both commands SHALL then print the issue's links as `todos show` prints them, or `No links.` when it has none. When any link was rejected, the command SHALL print each error and exit 1 after printing the links. An issue that does not exist or is deleted SHALL be reported once and nothing printed after it.

#### Scenario: Link from the command line
- **WHEN** `todos link 4 https://github.com/acme/repo/pull/12 https://linear.app/acme/issue/ABC-123` is run
- **THEN** issue 4 links to both, its links are printed, and it exits 0

#### Scenario: One bad link
- **WHEN** `todos link 4 https://github.com/acme/repo/pull/12 "see the thing"` is run
- **THEN** issue 4 links to `acme/repo#12`, an error naming `see the thing` is printed, the links are printed, and it exits 1

#### Scenario: Unlink by ref
- **WHEN** issue 4 links to `acme/repo#12` and `ABC-123`, and `todos unlink 4 acme/repo#12` is run
- **THEN** only `ABC-123` is left and is printed

#### Scenario: Missing issue
- **WHEN** `todos link 99 https://github.com/acme/repo/pull/12 https://linear.app/acme/issue/ABC-123` is run and there is no issue 99
- **THEN** it prints `Issue 99 does not exist.` once and exits 1

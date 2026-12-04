# issue-context Specification

## Purpose

The plain text that carries one issue and everything connected to it into a conversation with an agent, and the page that serves it.

## Requirements

### Requirement: Context text
`GET /issues/{id}/context` SHALL answer with the issue as plain text, content type `text/plain; charset=utf-8`, `X-Content-Type-Options: nosniff` and a Content-Security-Policy of `default-src 'none'`. The text SHALL be markdown that reads on its own, in this order, each part omitted when empty: the title with the issue's id; its status, priority, project, labels, due date, snooze date, source and the people it waits on and is owed to; its notes; its parent; its sub-issues with their status; its links with each link's kind, ref, cached title and last known state; its relations with the other issue's id, title and status; and its comments, oldest first, each with the day it was written and, when edited, the day it was edited. Stored text SHALL appear as written, never altered or truncated. The text SHALL end with a line giving the issue's id and revision and naming the tools `get_todo` and `update_todo`, which read and change it.

The text SHALL NOT hold the issue's history trail, the content of anything a link points to, or a deleted comment.

#### Scenario: A full issue
- **WHEN** an issue with notes, a project, labels, a due date, a person it waits on, a parent, a sub-issue, a pull request link with a cached state, a blocking relation and two comments is requested at `/issues/{id}/context`
- **THEN** the response is status 200 with content type `text/plain; charset=utf-8`, and the text holds each of those, the comments oldest first, and ends with the issue's id and revision

#### Scenario: A bare issue
- **WHEN** an issue with only a title is requested
- **THEN** the text holds the title, its status and the closing id and revision line, and no heading or label for a part the issue lacks

#### Scenario: Stored text is not altered
- **WHEN** an issue whose notes hold markdown, angle brackets and a very long line is requested
- **THEN** the notes appear in the text exactly as stored

#### Scenario: Deleted comment
- **WHEN** an issue with one live and one deleted comment is requested
- **THEN** only the live comment appears

### Requirement: Context for an issue that is not there
A malformed issue id SHALL answer status 400 and an id with no live issue SHALL answer status 404, both as the pages' HTML error with the Content-Security-Policy pages carry. A request with any method other than GET or HEAD SHALL answer as any page does. Reading the context SHALL record no history and change no revision.

#### Scenario: Unknown issue
- **WHEN** `GET /issues/9999/context` is requested and no issue 9999 exists
- **THEN** the response is the pages' 404

#### Scenario: Deleted issue
- **WHEN** the context of a deleted issue is requested
- **THEN** the response is the pages' 404

#### Scenario: Malformed id
- **WHEN** `GET /issues/abc/context` is requested
- **THEN** the response is status 400 with an HTML explanation naming the id

#### Scenario: Reading changes nothing
- **WHEN** an issue's context is requested
- **THEN** the issue's revision and its history are unchanged

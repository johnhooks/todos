## ADDED Requirements

### Requirement: Labels in issue bodies
`POST /api/issues` SHALL take `labels`, an array of label names, and `PATCH /api/issues/{id}` SHALL take `add_labels` and `remove_labels`, arrays of label names. Each SHALL be stored with the issue write as the `labels` capability's Labels in an issue write requirement says, so the store's rules, errors and messages apply unchanged, and the error's field SHALL be the key that held the name. An empty array SHALL change nothing; null, and a value that is not an array of strings, SHALL be refused as invalid, naming the key. The keys SHALL NOT be accepted on any other route, and every other body rule, including a repeated key, SHALL apply to them. The issue in the response SHALL carry its labels, as it does for the label routes. A client of the API SHALL send the lists, so a service reached over HTTP behaves as the store does.

#### Scenario: Labels on add
- **WHEN** `POST /api/issues` is sent with `{"title":"Review acme/repo#12","labels":["review"]}`
- **THEN** the response is status 201 with an issue whose `labels` is `["review"]`

#### Scenario: Labels on patch
- **WHEN** `PATCH /api/issues/4` is sent with `{"add_labels":["billing"],"remove_labels":["review"],"if_revision":3}` and issue 4 is at revision 3 and carries `review`
- **THEN** the response is the issue carrying `billing` and not `review`, with `revision` 4

#### Scenario: Bad label on patch
- **WHEN** `PATCH /api/issues/4` is sent with `{"title":"New","add_labels":["a\nb"]}`
- **THEN** the response is status 400 with code `invalid` and field `add_labels`, and neither the title nor the labels change

#### Scenario: Not an array
- **WHEN** `POST /api/issues` is sent with `{"title":"a","labels":"review"}`
- **THEN** the response is status 400 with code `invalid` and field `labels`

#### Scenario: Wrong route
- **WHEN** `PATCH /api/projects/1` is sent with `{"add_labels":["review"]}`
- **THEN** the response is status 400 with code `invalid` and field `add_labels`

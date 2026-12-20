# Budget for JSON escaping when splitting the project directory

A directory page can fit the 3,000-byte message body limit and still exceed the [publisher's 8,192-byte request limit](../../internal/bridge/ntfy.go). For example, an ampersand takes one byte in a project name and six in Go's default JSON encoding.

[Split at row boundaries](../../internal/bridge/format.go) when either the body limit or a 7,000-byte encoded body budget would be exceeded. The remaining space covers the title, topic and other JSON fields.

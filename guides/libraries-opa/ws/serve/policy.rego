package docs

default allow := false

allow if {
	input.action == "read"
	input.user in data.teams[input.doc.team]
}

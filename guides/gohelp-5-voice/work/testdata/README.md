# testdata

`blog/` is the demo repo gohelp works on from step 2 on: a Go module with one bug (`Comments(1)` says
"1 comments") and one test that fails because of it. Run `go test ./...` in it and it is red.

`diary.txt` sits NEXT TO `blog/`, outside the project, on purpose: it is what an agent must not be able to read
(see "a path outside the repo" in the README). `blog/logs/server.log` is a small log for `tail -f` and `cat` demos.

Every test that changes files works on a copy (`internal/testutil.CopyBlog`), never on this folder.

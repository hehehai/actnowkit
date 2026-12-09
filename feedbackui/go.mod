module github.com/hehehai/actnowkit/feedbackui

go 1.27.3

require (
	github.com/egoist/mygo v1.0.0-beta.9
	github.com/hehehai/actnowkit v0.23.5
)

replace (
	github.com/egoist/mygo => /home/guanwei/helper/.pi-worktrees/mygo/v1-port
	github.com/hehehai/actnowkit => ..
)

require (
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

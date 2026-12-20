package updates

// Pure-Go CLI helpers shared by -tags updatecheck E2E harnesses across
// Inboxly, Dicta, and future ActNow apps (--update-check <report.json>).

import (
	"encoding/json"
	"os"
	"slices"
)

// UpdateCheckFlag is the command-line flag used by E2E update harnesses.
const UpdateCheckFlag = "--update-check"

// ParseUpdateCheckFlag inspects args (where args[0] is the program name)
// for "--update-check <report.json>" and returns the report path and true
// when present.
func ParseUpdateCheckFlag(args []string) (reportPath string, ok bool) {
	for i := 1; i+1 < len(args); i++ {
		if args[i] == UpdateCheckFlag && args[i+1] != "" {
			return args[i+1], true
		}
	}
	return "", false
}

// CheckReport is the JSON schema written by --update-check E2E harnesses
// (compatible with Inboxly and Dicta's scripts/mac-update-e2e.sh).
type CheckReport struct {
	Running      string  `json:"running"`
	Enabled      bool    `json:"enabled"`
	Found        string  `json:"found"`
	Notes        string  `json:"notes"`
	CheckErr     string  `json:"checkErr"`
	Totals       []int64 `json:"totals"`
	Downloaded   int64   `json:"downloaded"`
	InstallErr   string  `json:"installErr"`
	DiskVersion  string  `json:"diskVersion"`
	Staged       bool    `json:"staged,omitempty"`
	Stale        bool    `json:"stale"`
	EngineState  string  `json:"engineState"`
	EngineReason string  `json:"engineReason"`
	EnginePID    int     `json:"enginePID"`
}

// RecordProgress appends a new total size whenever the download transitions
// (e.g. from delta to full archive) and updates Downloaded.
func (r *CheckReport) RecordProgress(downloaded, total int64) {
	if n := len(r.Totals); n == 0 || r.Totals[n-1] != total || downloaded < r.Downloaded {
		r.Totals = append(r.Totals, total)
	}
	r.Downloaded = downloaded
}

// WriteCheckReport marshals rep as indented JSON with a trailing newline
// to path.
func WriteCheckReport(path string, rep CheckReport) error {
	rep.Totals = slices.Clip(rep.Totals)
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

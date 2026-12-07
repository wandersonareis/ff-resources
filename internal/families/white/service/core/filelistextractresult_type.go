package core

// FilelistExtractResult é o retrato de uma extração.
type FilelistExtractResult struct {
	Root         string   `json:"root"`
	Zone         string   `json:"zone,omitempty"`
	Requested    int      `json:"requested"`
	Written      int      `json:"written"`
	Skipped      int      `json:"skipped"`
	Pristine     bool     `json:"pristine,omitempty"`
	Done         []string `json:"done,omitempty"`
	SkippedFiles []string `json:"skipped_files,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
	Errors       []string `json:"errors,omitempty"`
}

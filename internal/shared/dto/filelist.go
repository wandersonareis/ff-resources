package dto

// FilelistRestoreResult é o retrato do "reverter inserções": quantos white
// bins foram truncados, quantos filelists voltaram do backup e o total de
// bytes devolvidos ao tamanho original.
type FilelistRestoreResult struct {
	Applied   int      `json:"applied"`
	Bins      int      `json:"bins"`
	Filelists int      `json:"filelists"`
	Bytes     int64    `json:"bytes"`
	Warnings  []string `json:"warnings"`
}

// FilelistConflictTarget é UM caminho do import cuja entrada no filelist
// mudou fora do app. O conflito é por caminho, não pelo filelist inteiro.
type FilelistConflictTarget struct {
	RelPath string `json:"rel_path"`
	Variant string `json:"variant,omitempty"`
	Bin     string `json:"bin,omitempty"`
	Backup  string `json:"backup,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// FilelistConflict informa que um ou mais alvos do import foram alterados
// externamente. Rebase adota o estado atual; abort não escreve nada.
type FilelistConflict struct {
	Changed bool                     `json:"changed"`
	Targets []FilelistConflictTarget `json:"targets,omitempty"`
	Message string                   `json:"message,omitempty"`
}

// Resoluções de conflito aceitas no insert. Reverter não é uma delas:
// reverter só é permitido quando backup e filelist estão compatíveis.
const (
	FilelistConflictRebase = "rebase"
	FilelistConflictAbort  = "abort"
)

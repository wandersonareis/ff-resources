package core

// Baseline modes for an import:
//
//	BaselineCompress: the import writes to mods/ ("Comprimir"). The baseline is
//	  the per-path filelist view (backup pristine for clean paths, current
//	  filelist for externally changed paths), with data/partN as fallback.
//	BaselineInsertOnly: the import inserts into the filelist ("Inserir"). The
//	  same per-path view applies; there is no requirement to be the factory
//	  original, because external mods are expected.
type BaselineMode int

const (
	BaselineCompress BaselineMode = iota
	BaselineInsertOnly
)

// Internal validation sources. The public DTO still uses data/filelist; these
// two distinguish the two baseline policies for validators that need it.
const (
	ValidationSourceCompress   = "compress"
	ValidationSourceInsertOnly = "insert_only"
)

func BaselineModeFor(writeMods, insertFilelist bool) BaselineMode {
	if !writeMods && insertFilelist {
		return BaselineInsertOnly
	}
	return BaselineCompress
}

func ValidationSourceFor(writeMods, insertFilelist bool) string {
	if BaselineModeFor(writeMods, insertFilelist) == BaselineInsertOnly {
		return ValidationSourceInsertOnly
	}
	return ValidationSourceCompress
}

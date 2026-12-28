package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"path/filepath"
	"strconv"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/insertledger"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

// originalIndex mapeia o caminho absoluto do índice vivo para a cópia do
// mesmo índice no backup. É usado para recuperar a linha exata anterior ao
// app/instalador.
type originalIndex struct {
	byPath map[string]*core.FilelistIndex
}

func buildOriginalIndex(env *common.Env, part string, p parts.Part, man *insertManifest) *originalIndex {
	if man == nil || len(man.Filelists) == 0 {
		return nil
	}
	disc := DiscoverPartWith(env, p, newBackupFilelistLoader(part, man))
	byPath := make(map[string]*core.FilelistIndex, len(disc.Indexes))
	for _, idx := range disc.Indexes {
		byPath[indexKey(idx)] = idx
	}
	return &originalIndex{byPath: byPath}
}

func (o *originalIndex) fileInfo(idx *core.FilelistIndex, path string, occurrence int) (string, bool) {
	if o == nil || idx == nil {
		return "", false
	}
	bak := o.byPath[indexKey(idx)]
	if bak == nil || bak.Coll == nil {
		return "", false
	}
	refs := bak.Coll.FindByPathFold(path)
	if occurrence < 0 || occurrence >= len(refs) {
		return "", false
	}
	return bak.Coll.Chunks[refs[occurrence].Chunk].Entries[refs[occurrence].Entry].FileInfo, true
}

func indexKey(idx *core.FilelistIndex) string {
	if idx == nil {
		return ""
	}
	return strings.ToLower(filepath.Clean(idx.Path))
}

func diskIndexPath(idx *core.FilelistIndex) string {
	for idx != nil && idx.Level > 0 {
		idx = idx.ParentIndex
	}
	if idx == nil {
		return ""
	}
	return idx.Path
}

func indexVirtualChain(idx *core.FilelistIndex) []string {
	var rev []string
	for cur := idx; cur != nil && cur.Level > 0; cur = cur.ParentIndex {
		rev = append(rev, filepath.ToSlash(cur.Virtual))
	}
	out := make([]string, len(rev))
	for i := range rev {
		out[len(rev)-1-i] = rev[i]
	}
	return out
}

func findLiveIndex(disc PartDiscovery, diskPath string, chain []string) *core.FilelistIndex {
	for _, idx := range disc.Indexes {
		if !strings.EqualFold(filepath.Clean(diskIndexPath(idx)), filepath.Clean(diskPath)) {
			continue
		}
		if sameChain(indexVirtualChain(idx), chain) {
			return idx
		}
	}
	return nil
}

func sameChain(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !strings.EqualFold(a[i], b[i]) {
			return false
		}
	}
	return true
}

func fileInfoMatchesNew(info string, p insertledger.PatchRecord) bool {
	if info == p.NewFileInfo {
		return true
	}
	loc, ok := parseFileInfo(info)
	if !ok {
		return false
	}
	return loc.PosSectors == p.NewPos && loc.UncmpSize == p.NewUncmp && loc.CmpSize == p.NewCmp
}

func parseFileInfo(info string) (fl.FileLocation, bool) {
	loc, err := fl.ParseFileInfo(info)
	if err != nil {
		return fl.FileLocation{}, false
	}
	return loc, true
}

func patchKey(p insertledger.PatchRecord) string {
	return strings.ToLower(p.Variant) + "|" + strings.ToLower(p.Filelist) + "|" +
		strings.ToLower(strings.Join(p.IndexVirtual, "/")) + "|" +
		strings.ToLower(p.EntryPath) + "|" + strconv.Itoa(p.Occurrence)
}

func blobKey(b insertledger.BlobRecord) string {
	return strings.ToLower(b.Bin) + "|" + strings.ToLower(b.Variant) + "|" +
		boolKey(b.Compressed) + "|" + strings.ToLower(b.ContentSHA256)
}

func boolKey(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func (m *insertManifest) FindBlob(bin, variant string, compressed bool, contentSHA256 string) (insertledger.BlobRecord, bool) {
	if m == nil {
		return insertledger.BlobRecord{}, false
	}
	l := insertledger.Ledger{Blobs: m.Blobs}
	return l.FindBlobVariant(bin, variant, compressed, contentSHA256)
}

func findPatch(man *insertManifest, key string) (insertledger.PatchRecord, bool) {
	if man == nil {
		return insertledger.PatchRecord{}, false
	}
	for _, p := range man.Patches {
		if patchKey(p) == key {
			return p, true
		}
	}
	return insertledger.PatchRecord{}, false
}

func upsertPatch(man *insertManifest, p insertledger.PatchRecord) {
	key := patchKey(p)
	for i := range man.Patches {
		if patchKey(man.Patches[i]) != key {
			continue
		}
		old := man.Patches[i]
		if old.OriginalFileInfo != "" {
			p.OriginalFileInfo = old.OriginalFileInfo
			p.OriginalPos = old.OriginalPos
			p.OriginalUncmp = old.OriginalUncmp
			p.OriginalCmp = old.OriginalCmp
			p.OriginalSource = old.OriginalSource
		}
		man.Patches[i] = p
		return
	}
	man.Patches = append(man.Patches, p)
}

func upsertBlob(man *insertManifest, b insertledger.BlobRecord) {
	key := blobKey(b)
	for i := range man.Blobs {
		if blobKey(man.Blobs[i]) != key {
			continue
		}
		old := man.Blobs[i]
		b.FirstInsertedAt = old.FirstInsertedAt
		if b.LastVerifiedAt.IsZero() {
			b.LastVerifiedAt = old.LastVerifiedAt
		}
		man.Blobs[i] = b
		return
	}
	man.Blobs = append(man.Blobs, b)
}

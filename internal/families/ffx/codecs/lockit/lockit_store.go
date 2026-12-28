package lockit

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ffresources/internal/families/ffx/profile/common"
)

// FileStore mantém os LockitFile carregados por chave canônica
// (<version>/<pattern>). Pertence ao Env (StoreFor), não ao processo.
type FileStore struct {
	mu     sync.RWMutex
	files  map[string]*LockitFile
	stamps map[string]map[string]common.FileStamp
}

func NewFileStore() *FileStore {
	return &FileStore{
		files:  map[string]*LockitFile{},
		stamps: map[string]map[string]common.FileStamp{},
	}
}

// StoreFor devolve o store de lockit do contexto.
func StoreFor(env *common.Env) *FileStore {
	return common.StoreFor(env, "ffx.lockit.store", NewFileStore)
}

func (s *FileStore) Register(key string, f *LockitFile) {
	if s == nil || f == nil {
		return
	}
	s.mu.Lock()
	s.files[key] = f
	s.mu.Unlock()
}

func (s *FileStore) Get(key string) (*LockitFile, bool) {
	if s == nil {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.files[key]
	return f, ok
}

func (s *FileStore) GetByLayout(l Layout) (*LockitFile, bool) {
	return s.Get(l.Key())
}

func (s *FileStore) Clear() {
	if s == nil {
		return
	}
	s.mu.Lock()
	clear(s.files)
	clear(s.stamps)
	s.mu.Unlock()
}

func (s *FileStore) stampOf(key string) map[string]common.FileStamp {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stamps[key]
}

func (s *FileStore) setLoaded(key string, f *LockitFile, stamp map[string]common.FileStamp) {
	s.mu.Lock()
	s.files[key] = f
	s.stamps[key] = stamp
	s.mu.Unlock()
}

func stampFor(env *common.Env, l Layout) map[string]common.FileStamp {
	if len(l.Languages) == 0 {
		l.Languages = common.SupportedLanguageCodes()
	}
	out := make(map[string]common.FileStamp, len(l.Languages))
	for _, lang := range l.Languages {
		if stamp, ok := env.StampFile(filepath.FromSlash(l.RelPath(lang))); ok {
			out[lang] = stamp
		}
	}
	return out
}

func stampsEqual(a, b map[string]common.FileStamp) bool {
	if len(a) != len(b) {
		return false
	}
	for k, sa := range a {
		if sb, ok := b[k]; !ok || sa != sb {
			return false
		}
	}
	return true
}

// LoadFromStore carrega (ou reutiliza) o arquivo do layout no store do Env.
func LoadFromStore(env *common.Env, l Layout) (*LockitFile, error) {
	stamp := stampFor(env, l)
	store := StoreFor(env)
	if f, ok := store.GetByLayout(l); ok && f != nil {
		stored := store.stampOf(l.Key())
		if stored == nil || stampsEqual(stored, stamp) {
			return f, nil
		}
		common.LogVerbose("[lockit] %s: binário mudou no disco - recarregando", l.Stem)
	}
	f, err := Load(env, l)
	if err != nil {
		return nil, err
	}
	store.setLoaded(l.Key(), f, stamp)
	return f, nil
}

func LoadAllFromStore(env *common.Env, version common.GameVersion) ([]*LockitFile, error) {
	var out []*LockitFile
	for _, l := range LayoutsForVersion(version) {
		f, err := LoadFromStore(env, l)
		if err != nil {
			common.LogVerbose("[lockit] pular %s: %v", l.Stem, err)
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func IsLockitKey(key string) bool {
	return strings.Contains(strings.ToLower(key), "/gamedata/ps3data/lockit/")
}

func SortedIDs(version common.GameVersion) []string {
	ls := LayoutsForVersion(version)
	ids := make([]string, 0, len(ls))
	for _, l := range ls {
		ids = append(ids, l.ID())
	}
	sort.Strings(ids)
	return ids
}

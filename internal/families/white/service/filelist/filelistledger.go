package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"ffresources/internal/families/white/insertledger"
)

const (
	defaultPackageID = "ff13-app"
	InsertLedgerName = "filelist-inserts.dat"
)

// ledgerFromManifest converte o estado em memória (caminhos absolutos) para o
// ledger portátil (caminhos relativos ao game/mods root).
func ledgerFromManifest(env *common.Env, part string, man *insertManifest) (*insertledger.Ledger, error) {
	if man == nil {
		return nil, fmt.Errorf("manifesto vazio")
	}
	gameRoot := env.GameRoot(part)
	if gameRoot == "" {
		return nil, fmt.Errorf("filelist: instalação do jogo não configurada para %s", part)
	}
	// Base NEUTRA só para converter caminhos do ledger: não cria diretório.
	// O backup mora em <part>_<sigla>/, irmão de <part>, então a conversão é
	// feita a partir do pai (o diretório de mods da plataforma).
	neutralRoot := env.PlatformPartRoot(env.Platform().String(), "mods", part)
	if neutralRoot == "" {
		return nil, fmt.Errorf("filelist: raiz de mods indisponível para %s", part)
	}
	modsBase := filepath.Dir(neutralRoot)

	led := &insertledger.Ledger{
		SchemaVersion: insertledger.SchemaVersion,
		Product:       "ff13",
		PackageID:     man.PackageID,
		Part:          common.NormalizePartID(part),
		Status:        man.Status,
		CreatedAt:     man.CreatedAt,
		UpdatedAt:     man.UpdatedAt,
		Bins:          map[string]insertledger.BinRecord{},
		Filelists:     map[string]insertledger.FilelistRecord{},
		Blobs:         append([]insertledger.BlobRecord(nil), man.Blobs...),
		Patches:       append([]insertledger.PatchRecord(nil), man.Patches...),
	}
	if led.PackageID == "" {
		led.PackageID = defaultPackageID
	}
	if led.Status == "" {
		led.Status = insertledger.StatusInstalled
	}
	now := time.Now().UTC()
	if led.CreatedAt.IsZero() {
		led.CreatedAt = now
	}
	if led.UpdatedAt.IsZero() {
		led.UpdatedAt = now
	}

	for abs, orig := range man.Bins {
		rel, rerr := relTo(gameRoot, abs)
		if rerr != nil {
			return nil, fmt.Errorf("bin %s: %w", abs, rerr)
		}
		led.Bins[rel] = insertledger.BinRecord{
			Path:            rel,
			OriginalSize:    orig,
			LastSize:        man.BinLast[abs],
			LastModUnixNano: man.BinMod[abs],
		}
	}
	for abs, backup := range man.Filelists {
		rel, rerr := relTo(gameRoot, abs)
		if rerr != nil {
			return nil, fmt.Errorf("filelist %s: %w", abs, rerr)
		}
		brel, rerr := relTo(modsBase, backup)
		if rerr != nil {
			return nil, fmt.Errorf("backup de %s: %w", abs, rerr)
		}
		st := man.State[abs]
		led.Filelists[rel] = insertledger.FilelistRecord{
			Path:              rel,
			BackupPath:        brel,
			BackupSHA256:      st.BackupSHA1,
			OriginalSHA256:    st.BackupSHA1,
			LastWrittenSHA256: st.LastWrittenSHA1,
		}
	}
	if man.Pending != nil {
		p := &insertledger.Pending{
			Files: map[string]string{},
			Bins:  map[string]int64{},
		}
		for abs, hash := range man.Pending.Files {
			rel, rerr := relTo(gameRoot, abs)
			if rerr != nil {
				return nil, fmt.Errorf("pending %s: %w", abs, rerr)
			}
			p.Files[rel] = hash
		}
		for abs, size := range man.Pending.Bins {
			rel, rerr := relTo(gameRoot, abs)
			if rerr != nil {
				return nil, fmt.Errorf("pending bin %s: %w", abs, rerr)
			}
			p.Bins[rel] = size
		}
		led.Pending = p
	}
	sortLedger(led)
	if err := led.Validate(); err != nil {
		return nil, err
	}
	return led, nil
}

// manifestFromLedger reconstrói o estado de trabalho do serviço a partir do
// ledger portátil.
func manifestFromLedger(env *common.Env, part string, led *insertledger.Ledger) (*insertManifest, error) {
	if led == nil {
		return nil, fmt.Errorf("ledger vazio")
	}
	gameRoot := env.GameRoot(part)
	if gameRoot == "" {
		return nil, fmt.Errorf("filelist: instalação do jogo não configurada para %s", part)
	}
	// Base NEUTRA só para converter caminhos do ledger: não cria diretório.
	// O backup mora em <part>_<sigla>/, irmão de <part>, então a conversão é
	// feita a partir do pai (o diretório de mods da plataforma).
	neutralRoot := env.PlatformPartRoot(env.Platform().String(), "mods", part)
	if neutralRoot == "" {
		return nil, fmt.Errorf("filelist: raiz de mods indisponível para %s", part)
	}
	modsBase := filepath.Dir(neutralRoot)

	man := &insertManifest{
		Version:   3,
		PackageID: led.PackageID,
		Status:    led.Status,
		CreatedAt: led.CreatedAt,
		UpdatedAt: led.UpdatedAt,
		Bins:      map[string]int64{},
		BinLast:   map[string]int64{},
		BinMod:    map[string]int64{},
		Filelists: map[string]string{},
		State:     map[string]insertFilelistState{},
		Blobs:     append([]insertledger.BlobRecord(nil), led.Blobs...),
		Patches:   append([]insertledger.PatchRecord(nil), led.Patches...),
	}
	if man.PackageID == "" {
		man.PackageID = defaultPackageID
	}
	if man.Status == "" {
		man.Status = insertledger.StatusInstalled
	}
	for rel, rec := range led.Bins {
		abs := filepath.Join(gameRoot, filepath.FromSlash(rel))
		man.Bins[abs] = rec.OriginalSize
		man.BinLast[abs] = rec.LastSize
		man.BinMod[abs] = rec.LastModUnixNano
	}
	for rel, rec := range led.Filelists {
		abs := filepath.Join(gameRoot, filepath.FromSlash(rel))
		// BackupPath novo é relativo ao diretório de mods da plataforma
		// ("part1_u/.filelist-backup/x"); o antigo era relativo a partN
		// (".filelist-backup/x") e continua lido como legado.
		brel := filepath.ToSlash(rec.BackupPath)
		var backup string
		if strings.HasPrefix(brel, part+"/") || strings.HasPrefix(brel, part+"_") {
			backup = filepath.Join(modsBase, filepath.FromSlash(brel))
		} else {
			backup = filepath.Join(neutralRoot, filepath.FromSlash(brel))
		}
		man.Filelists[abs] = backup
		man.State[abs] = insertFilelistState{
			BackupSHA1:      rec.BackupSHA256,
			LastWrittenSHA1: rec.LastWrittenSHA256,
		}
	}
	if led.Pending != nil {
		p := &insertPending{
			Files: map[string]string{},
			Bins:  map[string]int64{},
		}
		for rel, hash := range led.Pending.Files {
			p.Files[filepath.Join(gameRoot, filepath.FromSlash(rel))] = hash
		}
		for rel, size := range led.Pending.Bins {
			p.Bins[filepath.Join(gameRoot, filepath.FromSlash(rel))] = size
		}
		man.Pending = p
	}
	return man, nil
}

func relTo(root, abs string) (string, error) {
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("caminho fora da raiz %s", root)
	}
	return rel, nil
}

func sortLedger(led *insertledger.Ledger) {
	led.Sort()
}

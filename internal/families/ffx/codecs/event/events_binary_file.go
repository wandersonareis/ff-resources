package event

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"ffresources/internal/families/ffx/codecs/components"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"ffresources/internal/families/ffx/profile/models"
)

type EventsBinaryFile struct {
	Env          *common.Env
	Version      common.GameVersion
	Infos        components.IList[*models.EventFileInfo]
	Objects      components.IList[datastore.IGlobalLocalizedTextObject]
	Skipped      []EventSkip
	Discovered   []string
	OnDiscovered func(ids []string)
	OnLoaded     func(id string, done, total int)
}

type EventSkip struct {
	ID     string
	Reason string
}

func NewEventsBinaryFile(env *common.Env, version common.GameVersion) *EventsBinaryFile {
	if version.String() == "" && env != nil {
		version = env.Version()
	}
	if version.String() == "" {
		version = common.GameVersionFFX
	}
	return &EventsBinaryFile{
		Env:     env,
		Version: version,
		Objects: components.NewEmptyList[datastore.IGlobalLocalizedTextObject](),
	}
}

func (b *EventsBinaryFile) eventsFolder(localization string) (common.FileAccessor, error) {
	version := b.Version
	if version.String() == "" {
		version = common.GameVersionFFX
	}
	folder, err := b.Env.NewRealFileAccessor(filepath.Join(
		common.GetPathRootForVersion(version),
		"new_"+localization+"pc",
		"event",
		"obj_ps3",
	))
	if err != nil {
		return common.FileAccessor{}, err
	}
	if folder.Exists {
		return folder, nil
	}
	return b.Env.NewFileAccessor(filepath.Join(
		common.GetLocalizationRootForVersion(version, localization),
		"event",
		"obj_ps3",
	))
}

var ErrEventsTreeMissing = fmt.Errorf("events directory missing")

func (b *EventsBinaryFile) Discover() error {
	if b.Version.String() == "" {
		b.Version = b.Env.Version()
	}
	eventsFolder, err := b.eventsFolder(common.DefaultLocalization)
	if err != nil {
		return fmt.Errorf("failed to resolve events directory: %w", err)
	}
	if !eventsFolder.Exists {
		b.Infos = components.NewList[*models.EventFileInfo](0)
		b.Discovered = nil
		if b.OnDiscovered != nil {
			b.OnDiscovered(nil)
		}
		return ErrEventsTreeMissing
	}
	if err := ffxencoding.EnsureAllCharsetsLoaded(b.Version); err != nil {
		return fmt.Errorf("charset maps not loaded: %w", err)
	}

	discovered, err := discoverEventFiles(b.Env, eventsFolder, b.Version, false)
	if err != nil {
		return fmt.Errorf("failed to discover event files: %w", err)
	}

	infos := components.NewList[*models.EventFileInfo](len(discovered))
	ids := make([]string, 0, len(discovered))
	for _, info := range discovered {
		infos.Add(info)
		ids = append(ids, info.EventID)
	}
	b.Infos = infos
	b.Discovered = ids
	if b.OnDiscovered != nil {
		b.OnDiscovered(ids)
	}
	return nil
}

func (b *EventsBinaryFile) LoadDiscovered() error {
	if b.Infos == nil {
		if err := b.Discover(); err != nil && !errors.Is(err, ErrEventsTreeMissing) {
			return err
		}
	}
	infos := b.Infos.Items()
	if len(infos) == 0 {
		common.LogInfo("events loaded: 0")
		return nil
	}

	files := make([]*EventFile, len(infos))
	errs := make([]error, len(infos))
	parallelReadEvents(b.Env, infos, files, errs)

	for i, info := range infos {
		err := errs[i]
		if err != nil {
			b.Skipped = append(b.Skipped, EventSkip{
				ID:     info.EventID,
				Reason: fmt.Sprintf("evento pulado (falha de leitura): %s: %v", info.EventID, err),
			})
			common.LogWarning("failed to read event file %s: %v", info.EventID, err)
			continue
		}
		eventFile := files[i]
		if eventFile == nil {
			b.Skipped = append(b.Skipped, EventSkip{
				ID:     info.EventID,
				Reason: fmt.Sprintf("evento pulado (sem conteúdo): %s", info.EventID),
			})
			continue
		}
		SetEvent(b.Env, info.Version, info.EventID, eventFile)
		if b.Objects == nil {
			b.Objects = components.NewEmptyList[datastore.IGlobalLocalizedTextObject]()
		}
		b.Objects.Add(NewEventKeyedStringFile(b.Env, info, eventFile.Strings))
		if b.OnLoaded != nil {
			b.OnLoaded(info.EventID, i+1, len(infos))
		}
	}

	ids := make([]string, 0, len(infos))
	for _, info := range infos {
		ids = append(ids, info.EventID)
	}
	stampAllEvents(b.Env, b.Version, ids)
	common.LogInfo("events loaded: %d", len(infos))
	return nil
}

func parallelReadEvents(env *common.Env, infos []*models.EventFileInfo, files []*EventFile, errs []error) {
	workers := max(min(min(runtime.NumCPU(), 8), len(infos)), 1)
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range jobs {
				files[i], errs[i] = readEventFile(env, infos[i])
			}
		}()
	}
	for i := range infos {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func (b *EventsBinaryFile) LoadFromBinary() error {
	if err := b.Discover(); err != nil {
		return err
	}
	return b.LoadDiscovered()
}

func (b *EventsBinaryFile) eventIDs(filePath string) ([]string, error) {
	if strings.TrimSpace(filePath) == "" {
		return GetAllEventIDs(b.Env, b.Version), nil
	}
	eventID := eventIDFromParam(filePath)
	if eventID == "" {
		return nil, fmt.Errorf("invalid event selector: %s", filePath)
	}
	if GetEvent(b.Env, b.Version, eventID) == nil {
		return nil, fmt.Errorf("event not found: %s", eventID)
	}
	return []string{eventID}, nil
}

func eventIDFromParam(filePath string) string {
	base := filepath.Base(strings.TrimSpace(filePath))
	base = strings.TrimSuffix(base, filepath.Ext(base))
	parts := strings.Split(base, "_")
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		if len(last) >= 2 {
			return last
		}
	}
	if len(base) >= 2 {
		return base
	}
	return ""
}

func (b *EventsBinaryFile) SaveToBinary(filePath string) error {
	eventIDs, err := b.eventIDs(filePath)
	if err != nil {
		return err
	}
	for _, eventID := range eventIDs {
		if err := ExportEventStringsToLocalizations(b.Env, b.Version, eventID); err != nil {
			return err
		}
	}
	return nil
}

func (b *EventsBinaryFile) GetObjects() components.IList[datastore.IGlobalLocalizedTextObject] {
	if b.Objects == nil {
		b.Objects = components.NewEmptyList[datastore.IGlobalLocalizedTextObject]()
	}
	return b.Objects
}

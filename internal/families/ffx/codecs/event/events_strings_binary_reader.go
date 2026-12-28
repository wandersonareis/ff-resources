package event

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/models"
)

// ReadAllEventFiles carrega todos os eventos da árvore original direto no
// store do contexto.
func ReadAllEventFiles(env *common.Env, eventsFolder common.FileAccessor, version common.GameVersion) error {
	if !eventsFolder.Exists {
		return fmt.Errorf("events directory not found: %s", eventsFolder.ResolvedPath)
	}

	discovered, err := discoverEventFiles(env, eventsFolder, version, false)
	if err != nil {
		return fmt.Errorf("failed to discover event files: %w", err)
	}

	for _, info := range discovered {
		if _, err := ReadCompleteEventFile(env, info); err != nil {
			common.LogVerbose("failed to read event file %s: %v", info.EventID, err)
			continue
		}
	}

	common.LogInfo("events loaded: %d", len(discovered))
	return nil
}

func SortedSupportedLocalizations() []string {
	keys := make([]string, 0, len(common.SupportedLanguages))
	for loc := range common.SupportedLanguages {
		if loc == common.DefaultLocalization {
			continue
		}
		keys = append(keys, loc)
	}
	sort.Strings(keys)
	return append([]string{common.DefaultLocalization}, keys...)
}

func discoverEventFiles(env *common.Env, eventsFolder common.FileAccessor, version common.GameVersion, includeSkipped bool) ([]*models.EventFileInfo, error) {
	entries, err := env.ReadDirMerged(eventsFolder.ResolvedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read events directory: %w", err)
	}

	var eventInfos []*models.EventFileInfo
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		subInfos, err := discoverSubdirectoryEvents(env, eventsFolder.ResolvedPath, entry.Name(), version, includeSkipped)
		if err != nil {
			common.LogVerbose("failed to read subdirectory %s: %v", entry.Name(), err)
			continue
		}
		eventInfos = append(eventInfos, subInfos...)
	}

	sort.Slice(eventInfos, func(i, j int) bool {
		return eventInfos[i].EventID < eventInfos[j].EventID
	})
	return eventInfos, nil
}

func discoverSubdirectoryEvents(env *common.Env, eventsRoot, subdirName string, version common.GameVersion, includeSkipped bool) ([]*models.EventFileInfo, error) {
	subPath := filepath.Join(eventsRoot, subdirName)
	subEntries, err := env.ReadDirMerged(subPath)
	if err != nil {
		return nil, err
	}

	var eventInfos []*models.EventFileInfo
	for _, subEntry := range subEntries {
		if !subEntry.IsDir() || strings.HasPrefix(subEntry.Name(), ".") {
			continue
		}
		bin := filepath.Join(subPath, subEntry.Name(), subEntry.Name()+".bin")
		if _, statErr := env.StatMerged(bin); statErr != nil {
			common.LogVerbose("pasta de evento sem binário em data/: %s/%s", subdirName, subEntry.Name())
			continue
		}
		info := models.NewEventFileInfo(subEntry.Name(), version)
		if info == nil {
			continue
		}
		if !includeSkipped && common.IsSkippedFilePath(info.LocalizationPattern, info.Version) {
			continue
		}
		eventInfos = append(eventInfos, info)
	}

	return eventInfos, nil
}

func DiscoverEventIDsFromData(env *common.Env, version common.GameVersion) ([]string, error) {
	folder, err := NewEventsBinaryFile(env, version).eventsFolder(common.DefaultLocalization)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve events directory: %w", err)
	}
	if !folder.Exists {
		return nil, nil
	}
	infos, err := discoverEventFiles(env, folder, version, true)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(infos))
	for _, info := range infos {
		ids = append(ids, info.EventID)
	}
	return ids, nil
}

func readEventFile(env *common.Env, info *models.EventFileInfo) (*EventFile, error) {
	if info == nil || len(info.EventID) < 2 {
		return nil, fmt.Errorf("invalid event ID")
	}

	if common.IsSkippedFilePath(info.LocalizationPattern, info.Version) {
		return nil, nil
	}

	localizedStrings := ReadLocalizedStringFiles(env, info.LocalizationPattern, info.Version)
	if len(localizedStrings) == 0 {
		common.LogVerbose("Skipping event due to missing or empty localization: %s", info.EventID)
		return nil, nil
	}

	return &EventFile{
		ID:      info.EventID,
		Version: info.Version,
		Strings: localizedStrings,
	}, nil
}

func ReadCompleteEventFile(env *common.Env, info *models.EventFileInfo) (*EventFile, error) {
	eventFile, err := readEventFile(env, info)
	if err != nil || eventFile == nil {
		return eventFile, err
	}
	SetEvent(env, info.Version, info.EventID, eventFile)
	return eventFile, nil
}

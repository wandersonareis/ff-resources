package event

import (
	"bytes"
	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/models"
	"fmt"
	"os"
	"path/filepath"
)

// ExportAllEventsForLocalizations exports all events in EVENTS to binary files for
// all supported localizations. This function iterates through all loaded events
// and exports each one using ExportEventStringsToLocalizations.
//
// This function directly processes the events from the datastore,
// bypassing any JSON file reading logic, making it more efficient and ensuring
// that the current state of events (updated or not) is exported.
//
// Returns: error if no events are loaded or if any export operation fails
func ExportAllEventsForLocalizations(env *common.Env, gameVersion common.GameVersion) error {
	eventIDs := GetAllEventIDs(env, gameVersion)
	if len(eventIDs) == 0 {
		return fmt.Errorf("no events loaded in datastore")
	}

	common.LogVerbose("Exporting %d events from datastore", len(eventIDs))

	var exportedCount int
	var failedEvents []string

	for _, eventID := range eventIDs {
		if err := ExportEventStringsToLocalizations(env, gameVersion, eventID); err != nil {
			common.LogVerbose("Failed to export event %s: %v", eventID, err)
			failedEvents = append(failedEvents, eventID)
			continue
		}

		exportedCount++
	}

	common.LogVerbose("Successfully exported %d events", exportedCount)

	if len(failedEvents) > 0 {
		common.LogVerbose("Failed to export %d events: %v", len(failedEvents), failedEvents)
		return fmt.Errorf("failed to export %d events: %v", len(failedEvents), failedEvents)
	}

	return nil
}

// ExportEventStringsToLocalizations exports event strings from the datastore
// to binary files for all supported localizations. This function handles the conversion
// of event text data to the simplified binary format used by event files.
//
// Event files use a simpler binary format compared to other localized data:
// - No complex FFX objects data header structure
// - Direct string data with simplified headers
// - String pointers/references only
//
// Parameters:
//   - gameVersion: Game version (FFX / FFX-2)
//   - eventID: The unique identifier for the event (e.g., "ev001", "btl_001")
//
// Returns: error if event is not found or export fails
func ExportEventStringsToLocalizations(env *common.Env, gameVersion common.GameVersion, eventID string) error {
	eventFile := GetEvent(env, gameVersion, eventID)
	if eventFile == nil {
		return fmt.Errorf("event not found: %s", eventID)
	}
	return ExportLocalizedStringsToLocalizations(env, gameVersion, eventID, eventFile.Strings)
}

// ExportLocalizedStringsToLocalizations grava um lote de strings do evento
// DIRETO em mods/ (todas as localizações), sem depender do store. É o
// caminho da sessão do .vbf: o arquivo decodificado no clique é gravado
// pelo estado que ele tem, mesmo sem nunca ter passado pelo store de data/.
func ExportLocalizedStringsToLocalizations(env *common.Env, gameVersion common.GameVersion, eventID string, localizedStrings []*LocalizedFieldStringObject) error {
	if len(eventID) < 2 {
		return fmt.Errorf("invalid event ID: %s", eventID)
	}

	if len(localizedStrings) == 0 {
		return fmt.Errorf("no strings to write for event: %s", eventID)
	}

	info := models.NewEventFileInfo(eventID, gameVersion)
	return writeEventStringsToDefaultLocalization(env, info.LocalizationPattern, localizedStrings, gameVersion)
}

// AlignModsLocalizations trunca, nas cópias JÁ EXISTENTES em mods/ dos demais
// idiomas, as rows além do tamanho pós-deleção estrutural do save. A leitura
// funde os idiomas pelo máximo (ReadLocalizedStringFilesFrom), então uma
// cópia antiga mais longa (ex.: jp com órfãs que o `us` já não tem) ressuscita
// as linhas deletadas a cada reload. Só trunca: nunca cria binário novo nem
// estica idioma mais curto — os demais idiomas seguem referência de leitura e
// não são reescritos em salvamentos comuns.
func AlignModsLocalizations(env *common.Env, version common.GameVersion, eventID string, kept []*LocalizedFieldStringObject) error {
	if len(eventID) < 2 {
		return fmt.Errorf("invalid event ID: %s", eventID)
	}
	if len(kept) == 0 {
		return nil
	}
	info := models.NewEventFileInfo(eventID, version)
	for _, loc := range SortedSupportedLocalizations() {
		if loc == common.DefaultLocalization {
			continue
		}
		localeRel := filepath.Join(common.GetLocalizationRootForVersion(version, loc), info.LocalizationPattern)
		target, ok := env.ModsPathForSource(localeRel)
		if !ok {
			continue
		}
		target = filepath.FromSlash(target)
		raw, err := os.ReadFile(target)
		if err != nil {
			continue // sem cópia em mods/ deste idioma: nada a alinhar
		}
		fields, err := FromFieldStringData(env, raw, ffxencoding.GetCharsetForLanguage(loc), version)
		if err != nil {
			return fmt.Errorf("alinhar %s/%s em mods: decodificar: %w", loc, eventID, err)
		}
		if len(fields) <= len(kept) {
			continue
		}
		buf, err := convertEventStringsToBytes(env, kept, loc, version)
		if err != nil {
			return fmt.Errorf("alinhar %s/%s em mods: codificar: %w", loc, eventID, err)
		}
		if err := env.WriteBytesToFile(target, buf); err != nil {
			return fmt.Errorf("alinhar %s/%s em mods: gravar: %w", loc, eventID, err)
		}
		common.LogVerbose("[event] %s: cópia %s em mods truncada de %d para %d rows (deleção estrutural)", eventID, loc, len(fields), len(kept))
	}
	return nil
}

// writeEventStringsToDefaultLocalization grava o binário do idioma PADRÃO
// (`us`) — o único que o import/apply edita. O PT-BR vive no slot `us`
// (builders.ApplyTargetAsText); os demais idiomas são referência de leitura e
// nunca são reescritos.
//
// O destino segue a fonte pristine da plataforma (nome/caixa reais, via
// ModsPathForSource). Sem fonte `us`, nada é gravado: o app não cria binário
// para um caminho que o jogo não carrega.
func writeEventStringsToDefaultLocalization(env *common.Env, pathPattern string, localizedStrings []*LocalizedFieldStringObject, version common.GameVersion) error {
	common.LogVerbose("Writing event strings to: %s", pathPattern)

	if len(localizedStrings) == 0 {
		common.LogVerbose("No event strings to write for path: %s", pathPattern)
		return nil
	}

	localizationRoot := common.GetLocalizationRootForVersion(version, common.DefaultLocalization)
	localePath, ok := env.ModsPathForSource(filepath.Join(localizationRoot, pathPattern))
	if !ok {
		common.LogWarning("evento %s: binário %s ausente na fonte da plataforma; nada gravado",
			pathPattern, common.DefaultLocalization)
		return nil
	}
	localePath = filepath.FromSlash(localePath)

	stringBytes, err := convertEventStringsToBytes(env, localizedStrings, common.DefaultLocalization, version)
	if err != nil {
		return fmt.Errorf("error converting event strings to bytes (localization %s): %w", common.DefaultLocalization, err)
	}

	if err := common.EnsurePathExists(filepath.Dir(localePath)); err != nil {
		return fmt.Errorf("error creating directory %s: %w", filepath.Dir(localePath), err)
	}
	if err := env.WriteBytesToFile(localePath, stringBytes); err != nil {
		return fmt.Errorf("error writing event file %s: %w", localePath, err)
	}

	common.LogVerbose("Wrote event strings to %s (%d bytes)", localePath, len(stringBytes))
	return nil
}

// convertEventStringsToBytes converts event string objects to binary format for a specific
// localization. This function handles the simplified binary format used by event files,
// which differs from the complex FFX format used by other game data.
//
// Event binary format structure:
// 1. Field string headers (simplified format)
// 2. String content data (encoded with appropriate charset)
//
// The format is simpler than other game data files:
// - No FFX header bytes
// - No object range information
// - Direct string data with minimal headers
//
// Parameters:
//   - localizedStrings: Slice of LocalizedFieldStringObject to convert
//   - languageCode: Target language code for the conversion
//   - version: Game version as int (1 = FFX, 2 = FFX-2)
//
// Returns: byte slice containing the binary data, or error if conversion fails
func convertEventStringsToBytes(env *common.Env, localizedStrings []*LocalizedFieldStringObject, languageCode string, version common.GameVersion) ([]byte, error) {
	if len(localizedStrings) == 0 {
		return []byte{}, nil
	}

	charset := ffxencoding.GetCharsetForLanguage(languageCode)
	fieldStrings := extractFieldStringsForLanguage(env, localizedStrings, languageCode, charset, version)

	return buildEventStringsBinaryData(fieldStrings)
}

// EncodeLocalizedStrings é o codec compartilhado com os formatos da mesma
// tabela (battle/btl, cloudsave, tutorial.msb — ver backend/fileFormats/
// eventtable): header de 8B por entrada + RebuildFieldStrings.
func EncodeLocalizedStrings(env *common.Env, localizedStrings []*LocalizedFieldStringObject, languageCode string, version common.GameVersion) ([]byte, error) {
	return convertEventStringsToBytes(env, localizedStrings, languageCode, version)
} // extractFieldStringsForLanguage extracts FieldString objects for a specific language
// from LocalizedFieldStringObject instances. This function handles the conversion from
// localized objects to the field string format used in binary files.
//
// Parameters:
//   - localizedStrings: Source localized string objects
//   - languageCode: Target language code
//   - charset: Character set to use for string encoding
//   - version: Game version as int (1 = FFX, 2 = FFX-2), used for empty placeholders
//
// Returns: slice of FieldString objects ready for binary conversion
func extractFieldStringsForLanguage(env *common.Env, localizedStrings []*LocalizedFieldStringObject, languageCode string, charset string, version common.GameVersion) []*FieldString {
	fieldStrings := make([]*FieldString, 0, len(localizedStrings))

	for _, localizedObj := range localizedStrings {
		if localizedObj == nil {
			continue
		}

		fieldString := localizedObj.GetLocalizedContent(languageCode)
		if fieldString == nil {
			fieldString = NewEmptyFieldString(env, charset, version)
		}

		fieldStrings = append(fieldStrings, fieldString)
	}

	return fieldStrings
}

// buildEventStringsBinaryData constructs the final binary data for event strings.
// This function combines the string headers and content into the format expected
// by the game's event system.
//
// Binary structure:
// 1. Regular headers for each string
// 2. Simplified headers for each string
// 3. String content data (rebuilt from FieldString objects)
//
// Parameters:
//   - fieldStrings: FieldString objects to convert to binary format
//
// Returns: complete binary data ready for file writing, or error if rebuild fails
func buildEventStringsBinaryData(fieldStrings []*FieldString) ([]byte, error) {
	if len(fieldStrings) == 0 {
		return []byte{}, nil
	}

	version := fieldStrings[0].Version
	stringBytes := RebuildFieldStrings(fieldStrings, fieldStrings[0].Charset, version)

	var buf bytes.Buffer

	for _, str := range fieldStrings {
		if str != nil {
			buf.Write(str.ToRegularHeaderBytes())
			buf.Write(str.ToSimplifiedHeaderBytes())
		}
	}

	buf.Write(stringBytes)

	return buf.Bytes(), nil
}

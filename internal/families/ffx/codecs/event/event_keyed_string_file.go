package event

import (
	"bytes"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"ffresources/internal/families/ffx/profile/models"
	"strings"
)

// EventKeyedStringFile é o objeto events que implementa IGlobalLocalizedTextObject
// para o ciclo de vida via IBinaryFile. Event-específico: não reutiliza o layout
// de objectsfile.
type EventKeyedStringFile struct {
	Env     *common.Env
	Info    *models.EventFileInfo
	Strings []*LocalizedFieldStringObject
}

func NewEventKeyedStringFile(env *common.Env, info *models.EventFileInfo, strings []*LocalizedFieldStringObject) *EventKeyedStringFile {
	return &EventKeyedStringFile{Env: env, Info: info, Strings: strings}
}

func (e *EventKeyedStringFile) GetName(languageCode string) string {
	for _, s := range e.Strings {
		if s != nil {
			if v := s.GetLocalizedString(languageCode); v != "" {
				return v
			}
		}
	}
	return ""
}

func (e *EventKeyedStringFile) GetKeyedString(title string) datastore.IGlobalLocalizedKeyedStringObject {
	return nil
}

func (e *EventKeyedStringFile) GetLocalizedKeyedStrings(languageCode string) []datastore.IGlobalKeyedString {
	return nil
}

func (e *EventKeyedStringFile) SetLocalizations(other datastore.IGlobalLocalizationSetter) {}

func (e *EventKeyedStringFile) GetTextObject() datastore.IGlobalLocalizedTextObject {
	return e
}

func (e *EventKeyedStringFile) GetHeaderLength() int {
	return len(e.Strings) * 8
}

func (e *EventKeyedStringFile) ToBytes(languageCode string) ([]byte, error) {
	if len(e.Strings) == 0 {
		return []byte{}, nil
	}

	charset := ffxencoding.GetCharsetForLanguage(languageCode)
	fieldStrings := make([]*FieldString, 0, len(e.Strings))
	for _, localizedObj := range e.Strings {
		if localizedObj == nil {
			continue
		}
		fieldString := localizedObj.GetLocalizedContent(languageCode)
		if fieldString == nil {
			fieldString = NewEmptyFieldString(e.Env, charset, e.Info.Version)
		}
		fieldStrings = append(fieldStrings, fieldString)
	}

	stringBytes := RebuildFieldStrings(fieldStrings, charset, e.Info.Version)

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

func (e *EventKeyedStringFile) ToString(languageCode string) string {
	var parts []string
	for _, s := range e.Strings {
		if s != nil {
			if v := s.GetLocalizedString(languageCode); v != "" {
				parts = append(parts, v)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func (e *EventKeyedStringFile) String() string {
	return e.ToString(common.DefaultLocalization)
}

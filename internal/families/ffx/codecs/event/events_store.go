package event

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"sync/atomic"
)

var _ datastore.IEventObject = (*EventFile)(nil)

type storeGenerationState struct {
	gen atomic.Uint64
}

func storeGenerationFor(env *common.Env) *storeGenerationState {
	return common.StoreFor(env, "ffx.event.storeGeneration", func() *storeGenerationState {
		return &storeGenerationState{}
	})
}

// StoreGeneration devolve a geração atual do store de events do contexto.
func StoreGeneration(env *common.Env) uint64 {
	return storeGenerationFor(env).gen.Load()
}

// SetEvent registra um evento diretamente no datastore do contexto.
func SetEvent(env *common.Env, gameVersion common.GameVersion, eventID string, eventFile *EventFile) {
	if eventFile != nil {
		datastore.StoreFor(env).SetEvent(resolveEventVersion(eventFile, gameVersion), eventID, eventFile)
	}
}

// GetEvent recupera um evento do datastore do contexto.
func GetEvent(env *common.Env, gameVersion common.GameVersion, eventID string) *EventFile {
	eventObj := datastore.StoreFor(env).GetEvent(gameVersion, eventID)
	if eventObj != nil {
		if eventFile, ok := eventObj.(*EventFile); ok {
			return eventFile
		}
	}
	return nil
}

// ClearEvents limpa todos os eventos do datastore do contexto para a versão.
func ClearEvents(env *common.Env, gameVersion common.GameVersion) {
	datastore.StoreFor(env).ClearEvents(gameVersion)
	ClearEventStamps(env, gameVersion)
	storeGenerationFor(env).gen.Add(1)
}

// ClearAllEvents limpa os eventos de todas as versões no contexto.
func ClearAllEvents(env *common.Env) {
	datastore.StoreFor(env).ClearAllEvents()
	ClearAllEventStamps(env)
	storeGenerationFor(env).gen.Add(1)
}

// GetAllEventIDs recupera todos os IDs dos eventos registrados no contexto.
func GetAllEventIDs(env *common.Env, gameVersion common.GameVersion) []string {
	return datastore.StoreFor(env).GetAllEventIDs(gameVersion)
}

func resolveEventVersion(eventFile *EventFile, fallback common.GameVersion) common.GameVersion {
	if eventFile != nil && eventFile.Version.String() != "" {
		return eventFile.Version
	}
	return fallback
}

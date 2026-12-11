package dto

// PsarcBuildDefaults é a carga inicial do diálogo "Empacotar PSARC…": se o
// repack faz sentido com o estado atual (overlay PS3/PS4 aberto) e onde a
// saída é sugerida por padrão.
type PsarcBuildDefaults struct {
	Available bool   `json:"available"`
	Platform  string `json:"platform"`
	OutDir    string `json:"out_dir"`
}

// AppConfigSnapshot espelha o config.json inteiro em um objeto só: é o
// payload da consulta GetConfigSnapshot (carga inicial do store do
// frontend) e do evento AppConfigChanged (re-emitido após cada setter —
// o "eco" que o v2 fazia por campo, agora num evento único).
//
// Com o snapshot completo o frontend espelha a VERDADE do backend:
// caminho normalizado (filepath.Abs), executável recusado em silêncio
// (o persistido continua) e translated derivado do gamefiles novo
// acompanham a mudança na mesma resposta.
type AppConfigSnapshot struct {
	GameFilesLocation string `json:"game_files_location"`
	// ModsLocation é a raiz dos artefatos/binários de tradução (separada da
	// árvore do jogo): <mods>/<plataforma>/… + translated/ e images/.
	ModsLocation      string `json:"mods_location"`
	TranslateLocation string `json:"translate_location"`
	// ExportsLocation é a raiz GLOBAL dos artefatos de exportação de texto:
	// <exports>/<plataforma> (JSON/.strings/CSV/XLSX/PO e macrodic).
	ExportsLocation string `json:"exports_location"`
	GameExeLocation string `json:"game_exe_location"`
	EnableMods      bool   `json:"enable_mods"`
	GameVersion     string `json:"game_version"`
	// Platform é o eixo Steam/PS3/PS4/NSW ("steam"|"ps3"|"ps4"|"nsw").
	Platform string `json:"platform"`
	// Um caminho por plataforma: o input da pasta do jogo troca com a
	// plataforma e cada uma guarda o último caminho apontado pelo usuário.
	SteamGameFilesLocation string `json:"steam_game_files_location"`
	PS3GameFilesLocation   string `json:"ps3_game_files_location"`
	PS4GameFilesLocation   string `json:"ps4_game_files_location"`
	NSWGameFilesLocation   string `json:"nsw_game_files_location"`
	// Estado do overlay PSARC (PS3/PS4): qual archive foi aberto, quantas
	// partes e quantas entradas o conjunto tem. Active=false quando a pasta
	// não tem .psarc.
	PsarcActive  bool   `json:"psarc_active"`
	PsarcPath    string `json:"psarc_path"`
	PsarcParts   int    `json:"psarc_parts"`
	PsarcEntries uint32 `json:"psarc_entries"`
	// DefaultLanguage/TargetLanguage são o source/alvo dos artefatos.
	// Ausentes em snapshots antigos = "us"/"br".
	DefaultLanguage string `json:"default_language"`
	TargetLanguage  string `json:"target_language"`
}

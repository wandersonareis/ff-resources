package parts

// TextAsset é o par filelist ↔ white bin que CARREGA TEXTO numa part. É o
// marcador estático de instalação válida: a validação da pasta do jogo confere
// só este par, não a pasta `sys` inteira.
type TextAsset struct {
	// Filelist é o nome do índice dentro de <DataDir>/sys.
	Filelist string
	// WhiteBin é o container irmão, dentro de <DataDir>/sys.
	WhiteBin string
}

// textAssets é a LISTA ESTÁTICA por part. Ficam de fora, de propósito, os
// pares que só têm imagem/zona (o white_scr do part1 e o filelistu do part2
// não têm texto) — validar esses não prova que a instalação serve ao editor.
//
//   - part1: o índice global `filelistu` (85 .ztr) pareia com `white_imgu`;
//   - part2: o texto mora no `filelist_scru` (3154 .ztr) com `white_scru`;
//   - part3: o índice global `filelista` (cenas de NPC em db/ai/npc) pareia
//     com `white_imga`.
var textAssets = map[string]TextAsset{
	"part1": {Filelist: "filelistu.win32.bin", WhiteBin: "white_imgu.win32.bin"},
	"part2": {Filelist: "filelist_scru.win32.bin", WhiteBin: "white_scru.win32.bin"},
	"part3": {Filelist: "filelista.win32.bin", WhiteBin: "white_imga.win32.bin"},
}

// TextAssetOf devolve o par de texto estático da part. Ids desconhecidos caem
// no part1, como no resto do pacote.
func TextAssetOf(id string) TextAsset {
	return textAssets[NormalizedPart(id)]
}

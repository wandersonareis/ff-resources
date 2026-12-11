package parts

import "ffresources/internal/families/white/profile/common"

// TextAsset é o par filelist ↔ white bin que CARREGA TEXTO numa part. É o
// marcador estático de instalação válida: a validação da pasta do jogo confere
// só este par, não a pasta `sys` inteira.
type TextAsset struct {
	// Filelist é o nome do índice dentro de <DataDir>/sys.
	Filelist string
	// WhiteBin é o container irmão, dentro de <DataDir>/sys.
	WhiteBin string
}

// textAssets é a LISTA ESTÁTICA por part e plataforma. Ficam de fora, de
// propósito, os pares que só têm imagem/zona (o white_scr do part1/2 não tem
// texto) — validar esses não prova que a instalação serve ao editor.
//
// Steam:
//   - part1: `filelistu` (85 .ztr) pareia com `white_imgu`;
//   - part2: o texto mora no `filelist_scru` (3154 .ztr) com `white_scru`;
//   - part3: `filelista` (cenas de NPC em db/ai/npc) pareia com `white_imga`.
//
// Console (nomes reais dos dumps):
//   - part1 PS3/X360: `filelistu` + `white_imgu` na plataforma;
//   - part2 PS3: texto no `filelistu.ps3.bin` (`white_imgu.ps3.bin`);
//     o `filelist_scru.ps3.bin` pareia com `white_scru.ps3.sdat` (NPDRM,
//     sem texto);
//   - part2 X360: `filelist_scre` + `white_scre`;
//   - part3 PS3: `filelist2u` + `white_img2u` (o `_img2` é o bin de texto);
//   - part3 X360: `filelist2e` + `white_img2e` (a confirmar com o dump).
var textAssets = map[string]map[common.Platform]TextAsset{
	"part1": {
		common.PlatformWin32: {Filelist: "filelistu.win32.bin", WhiteBin: "white_imgu.win32.bin"},
		common.PlatformPS3:   {Filelist: "filelistu.ps3.bin", WhiteBin: "white_imgu.ps3.bin"},
		common.PlatformX360:  {Filelist: "filelistu.x360.bin", WhiteBin: "white_imgu.x360.bin"},
	},
	"part2": {
		common.PlatformWin32: {Filelist: "filelist_scru.win32.bin", WhiteBin: "white_scru.win32.bin"},
		common.PlatformPS3:   {Filelist: "filelistu.ps3.bin", WhiteBin: "white_imgu.ps3.bin"},
		common.PlatformX360:  {Filelist: "filelist_scre.x360.bin", WhiteBin: "white_scre.x360.bin"},
	},
	"part3": {
		common.PlatformWin32: {Filelist: "filelista.win32.bin", WhiteBin: "white_imga.win32.bin"},
		common.PlatformPS3:   {Filelist: "filelist2u.ps3.bin", WhiteBin: "white_img2u.ps3.bin"},
		common.PlatformX360:  {Filelist: "filelist2e.x360.bin", WhiteBin: "white_img2e.x360.bin"},
	},
}

// TextAssetOf devolve o par de texto da part na plataforma ATIVA.
func TextAssetOf(id string) TextAsset {
	return TextAssetFor(id, common.CurrentPlatform())
}

// TextAssetFor devolve o par de texto da part numa plataforma explícita. Ids
// desconhecidos caem no part1; plataforma sem entrada cai em win32 (os nomes
// .win32 são o denominador comum histórico).
func TextAssetFor(id string, platform common.Platform) TextAsset {
	byPlatform := textAssets[NormalizedPart(id)]
	if asset, ok := byPlatform[platform]; ok {
		return asset
	}
	return byPlatform[common.PlatformWin32]
}

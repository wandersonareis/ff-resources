package images

import (
	"fmt"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/service/core"
)

// x360Convertible diz se um registro x360 pode ir e voltar do layout tiled do
// Xenos. falso quando o formato não tem unidade de tiling conhecida ou quando
// a permutação não fecha sobre alguma das dimensões de mip — nesses casos a
// importação corromperia o container, e o export mostraria os dados crus.
//
// chamado pelos caminhos de export e import, que são onde o GTEX existe.
func x360Convertible(gtex *imgbcore.GTEX) error {
	if gtex == nil {
		return fmt.Errorf("imagem Xbox 360 sem header GTEX: não é possível converter")
	}
	for level := 0; level < int(gtex.MipCount); level++ {
		w, h := imgbcore.MipDimensions(gtex, level)
		if !imgbcore.CanTileX360(gtex, w, h) {
			return fmt.Errorf(
				"imagem Xbox 360 %dx%d (mip %d = %dx%d) fora do regime de tiling conhecido",
				gtex.Width, gtex.Height, level, w, h)
		}
	}
	return nil
}

// EnsureImageWritable é o gate largo usado pelos atalhos da UI. A recusa
// precisa é de x360Convertible, que precisa do GTEX do registro; este só
// existe onde os metadados foram lidos (export/import), e é lá que ele é
// chamado.
func EnsureImageWritable(r core.ImageRef) error {
	_ = r
	return nil
}

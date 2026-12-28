package images

// Fluxo APONTADO de import da tela "Importar imagens" do appmenu
// (/w/#image-import): o usuário aponta o MESMO tipo de binário da extração
// (container + .imgb irmão, ou imagem direta .dds/.png), escolhe um .dds e o
// importa para a pasta imported/ ao lado do binário — a convenção
// reaproveitável de shared/pointedimport (a mesma dos demais apps). Nenhum
// caminho canônico do app (data/<part>, mods/<part>) participa: a ref carrega
// o caminho absoluto em Disk e tudo sai do arquivo apontado.
//
// O casamento (único: formato+dimensões; lote: nome+formato+dimensões) é do
// frontend, com os metadados da listagem e da prévia do DDS. Aqui cada par é
// REVALIDADO na gravação:
//
//   - registro de container: prepareImageMips (formato/dimensões/mipmaps/
//     payload) e patchPayload — as dimensões iguais mantêm o layout do .imgb,
//     então o container (GTEX + tabela de mips) é copiado SEM alteração;
//   - imagem direta: o header do DDS é comparado com o do original (ou apenas
//     validado, quando o original é .png) e o próprio .dds é gravado.
//
// Vários registros do MESMO container remendam o mesmo .imgb: os patches
// acumulam num job por payload e a gravação (par completo, basename reais)
// acontece uma vez por payload tocado.

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/pointedimport"
)

// PointedImportPair é um par da tela "Importar imagens": ItemID é o id
// opaco da imagem do binário apontado (a ref da listagem) e DDSPath o
// arquivo .dds escolhido.
type PointedImportPair struct {
	ItemID  string `json:"itemId"`
	DDSPath string `json:"ddsPath"`
}

// PointedDDSPreview é a prévia de UM .dds escolhido (o box direito da tela):
// PNG data URL + o retrato do header (formato/dimensões) para o casamento.
type PointedDDSPreview struct {
	PNGData string `json:"pngData"`
	Width   uint32 `json:"width"`
	Height  uint32 `json:"height"`
	Format  string `json:"format,omitempty"`
}

// PreviewPointedDDS decodifica a prévia PNG de UM .dds apontado com o
// retrato do header — a decodificação sob demanda do box direito da tela
// (um arquivo por vez, nunca o lote inteiro).
func (ImageService) PreviewPointedDDS(path string) (PointedDDSPreview, error) {
	abs, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		return PointedDDSPreview{}, err
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return PointedDDSPreview{}, fmt.Errorf("lendo %s: %w", filepath.Base(abs), err)
	}
	info, err := imagery.ParseDDSHeader(raw)
	if err != nil {
		return PointedDDSPreview{}, fmt.Errorf("%s: %w", filepath.Base(abs), err)
	}
	png, err := imagery.DDSToPNG(raw)
	if err != nil {
		return PointedDDSPreview{}, fmt.Errorf("convertendo para PNG: %w", err)
	}
	return PointedDDSPreview{
		PNGData: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
		Width:   info.Width,
		Height:  info.Height,
		Format:  info.Format.String(),
	}, nil
}

// pointedPayloadJob acumula os patches de TODOS os registros apontados que
// vivem no MESMO .imgb — a gravação do par completo (tabela SEM alteração +
// payload remendado, basename reais em imported/) acontece uma vez por job.
type pointedPayloadJob struct {
	tablePath   string // arquivo apontado (tabela) — cópia idêntica em imported/
	payloadPath string // .imgb irmão — remendado em imported/
	tableRaw    []byte
	patched     []byte // payload original + patches acumulados
}

// pointedJobFor devolve (criando na primeira vez) o job do payload: lê o
// .imgb irmão e a tabela apontados UMA vez.
func pointedJobFor(byPayload map[string]*pointedPayloadJob, jobs *[]*pointedPayloadJob, tablePath, payloadPath string) (*pointedPayloadJob, error) {
	if job, ok := byPayload[payloadPath]; ok {
		return job, nil
	}
	payloadRaw, err := os.ReadFile(payloadPath)
	if err != nil {
		return nil, fmt.Errorf("lendo payload do container: %w", err)
	}
	tableRaw, err := os.ReadFile(tablePath)
	if err != nil {
		return nil, fmt.Errorf("lendo container apontado: %w", err)
	}
	job := &pointedPayloadJob{
		tablePath:   tablePath,
		payloadPath: payloadPath,
		tableRaw:    tableRaw,
		patched:     payloadRaw,
	}
	byPayload[payloadPath] = job
	*jobs = append(*jobs, job)
	return job, nil
}

// pointedDirectImport valida o .dds escolhido contra a imagem direta apontada
// e devolve (nome, bytes) a gravar em imported/. Original .dds: o header é
// comparado (formato/dimensões/mipmaps — a mesma régua do registro de
// container, sem payload de .imgb para medir). Original .png: só o DDS é
// validado (não há header DDS no original a comparar) e o import sai como
// .dds — o jogo lê DDS cru, o PNG era conveniência da listagem.
func pointedDirectImport(r core.ImageRef, dds []byte) (string, []byte, error) {
	newInfo, err := imagery.ParseDDSHeader(dds)
	if err != nil {
		return "", nil, err
	}
	ext := strings.ToLower(filepath.Ext(r.Disk))
	base := filepath.Base(r.Disk)
	switch ext {
	case ".dds":
		origRaw, oerr := os.ReadFile(r.Disk)
		if oerr != nil {
			return "", nil, fmt.Errorf("lendo original: %w", oerr)
		}
		origInfo, ierr := imagery.ParseDDSHeader(origRaw)
		if ierr != nil {
			return "", nil, fmt.Errorf("original não é DDS válido: %w", ierr)
		}
		var diffs []string
		if newInfo.Format != origInfo.Format {
			diffs = append(diffs, fmt.Sprintf("formato: original %s, DDS %s",
				origInfo.Format, newInfo.Format))
		}
		if newInfo.Width != origInfo.Width || newInfo.Height != origInfo.Height {
			diffs = append(diffs, fmt.Sprintf("dimensões: original %dx%d, DDS %dx%d",
				origInfo.Width, origInfo.Height, newInfo.Width, newInfo.Height))
		}
		if newInfo.MipMapCount != origInfo.MipMapCount {
			diffs = append(diffs, fmt.Sprintf("mipmaps: original %d, DDS %d",
				origInfo.MipMapCount, newInfo.MipMapCount))
		}
		if len(diffs) > 0 {
			return "", nil, imageMismatchError(diffs)
		}
		return base, dds, nil
	case ".png":
		return strings.TrimSuffix(base, filepath.Ext(base)) + ".dds", dds, nil
	default:
		return "", nil, fmt.Errorf("imagem direta não suportada para import: %s", base)
	}
}

// pointedDirectIdentical compara o payload do .dds escolhido com o do
// original direto: mesmo formato/dimensões/mipmaps ⇒ os bytes de pixels
// (após o header DDS) precisam ser os mesmos para o conteúdo ser idêntico.
// Original .png não tem payload DDS comparável — nunca é idêntico.
func pointedDirectIdentical(r core.ImageRef, dds []byte) (bool, error) {
	if strings.ToLower(filepath.Ext(r.Disk)) != ".dds" {
		return false, nil
	}
	newInfo, err := imagery.ParseDDSHeader(dds)
	if err != nil {
		return false, nil
	}
	orig, err := os.ReadFile(r.Disk)
	if err != nil {
		return false, fmt.Errorf("lendo original: %w", err)
	}
	origInfo, err := imagery.ParseDDSHeader(orig)
	if err != nil {
		return false, nil
	}
	if newInfo.Format != origInfo.Format || newInfo.Width != origInfo.Width ||
		newInfo.Height != origInfo.Height || newInfo.MipMapCount != origInfo.MipMapCount {
		return false, nil
	}
	const ddsHeaderLen = 128
	if len(dds) <= ddsHeaderLen || len(orig) <= ddsHeaderLen {
		return false, nil
	}
	return bytes.Equal(dds[ddsHeaderLen:], orig[ddsHeaderLen:]), nil
}

// PointedImageIdentical diz se o .dds escolhido produz MESMO conteúdo da
// imagem apontada — a mesma régua do comparador de cópias do app
// (payloadMatches: os mips reempacotados batem byte a byte com o payload
// efetivo; na imagem direta, o payload DDS do original). Conteúdo idêntico
// NÃO é erro: a tela avisa e desliga o importar (gravar seria um no-op).
// Incompatível (formato/dimensões) também volta false — quem reporta a
// divergência é a gravação.
func (ImageService) PointedImageIdentical(itemID, ddsPath string) (bool, error) {
	env := ImageService{}.env()
	r, err := core.DecodeImageRef(itemID)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(r.Disk) == "" {
		return false, fmt.Errorf("referência não apontada")
	}
	dds, err := os.ReadFile(ddsPath)
	if err != nil {
		return false, fmt.Errorf("lendo %s: %w", filepath.Base(ddsPath), err)
	}
	if r.Entry == "" && !core.IsContainerExt(r.Path) {
		return pointedDirectIdentical(r, dds)
	}
	if r.Entry == "" {
		return false, nil // container sem registro: nada a comparar
	}
	target, err := imageImportTargetFromRef(env, pointedInternalPart, r)
	if err != nil {
		return false, err
	}
	chunks, err := prepareImageMips(target, dds)
	if err != nil {
		return false, nil
	}
	return payloadMatches(target, chunks), nil
}

// ImportPointedImages importa cada par (imagem do binário apontado ← .dds)
// para a pasta imported/ ao lado do binário:
//
//   - registro de container: valida (prepareImageMips), remenda o payload
//     (patchPayload) e grava o PAR completo — a tabela cópia idêntica (o
//     GTEX/tabela de mips não muda quando dimensões/formato/mips batem) e o
//     .imgb remendado — com os basename reais em imported/;
//   - imagem direta: valida o header e grava o .dds em imported/.
//
// Reimportar sobrescreve (a pasta é reaproveitável por design). Divergência
// é falha POR PAR (o rotulador é o basename do .dds) e nada é gravado para o
// par recusado; os jobs de payload só são gravados depois de todos os pares
// validados.
func (ImageService) ImportPointedImages(pairs []PointedImportPair) (dto.BatchResult, error) {
	env := ImageService{}.env()
	res := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
	if len(pairs) == 0 {
		return res, fmt.Errorf("nenhum par selecionado")
	}
	ddsCache := map[string][]byte{}
	jobs := []*pointedPayloadJob{}
	byPayload := map[string]*pointedPayloadJob{}

	for _, pair := range pairs {
		res.Total++
		label := strings.TrimSpace(filepath.Base(pair.DDSPath))
		if label == "" {
			label = pair.DDSPath
		}
		r, derr := core.DecodeImageRef(pair.ItemID)
		if derr != nil {
			res.Failed = append(res.Failed, label+": "+derr.Error())
			continue
		}
		if strings.TrimSpace(r.Disk) == "" {
			res.Failed = append(res.Failed, label+": referência não apontada")
			continue
		}
		dds, cached := ddsCache[pair.DDSPath]
		if !cached {
			raw, rerr := os.ReadFile(pair.DDSPath)
			if rerr != nil {
				res.Failed = append(res.Failed, label+": "+rerr.Error())
				continue
			}
			dds = raw
			ddsCache[pair.DDSPath] = dds
		}

		switch {
		case r.Entry != "":
			// Registro de container: alvo + validação + patch do payload.
			target, terr := imageImportTargetFromRef(env, pointedInternalPart, r)
			if terr != nil {
				res.Failed = append(res.Failed, label+": "+terr.Error())
				continue
			}
			chunks, cerr := prepareImageMips(target, dds)
			if cerr != nil {
				res.Failed = append(res.Failed, label+": "+cerr.Error())
				continue
			}
			payloadPath := filepath.FromSlash(core.ImagePairPath(filepath.ToSlash(r.Disk)))
			job, jerr := pointedJobFor(byPayload, &jobs, r.Disk, payloadPath)
			if jerr != nil {
				res.Failed = append(res.Failed, label+": "+jerr.Error())
				continue
			}
			patched, perr := patchPayload(job.patched, target.mips, chunks)
			if perr != nil {
				res.Failed = append(res.Failed, label+": "+perr.Error())
				continue
			}
			job.patched = patched

		case !core.IsContainerExt(r.Path):
			// Imagem direta: valida e grava o .dds em imported/.
			name, data, ierr := pointedDirectImport(r, dds)
			if ierr != nil {
				res.Failed = append(res.Failed, label+": "+ierr.Error())
				continue
			}
			if werr := pointedimport.WriteNamed(r.Disk, name, data); werr != nil {
				res.Failed = append(res.Failed, label+": "+werr.Error())
				continue
			}
			res.Done = append(res.Done, filepath.Join(pointedimport.DirFor(r.Disk), name))

		default:
			res.Failed = append(res.Failed, label+": container sem registro selecionado")
		}
	}

	// Gravação: um PAR completo por payload tocado (ordem determinística).
	sort.SliceStable(jobs, func(i, j int) bool { return jobs[i].payloadPath < jobs[j].payloadPath })
	for _, job := range jobs {
		werr := pointedimport.Write(job.tablePath, job.tableRaw)
		if werr == nil {
			werr = pointedimport.Write(job.payloadPath, job.patched)
		}
		if werr != nil {
			res.Failed = append(res.Failed, filepath.Base(job.tablePath)+": "+werr.Error())
			continue
		}
		res.Done = append(res.Done,
			pointedimport.OutputPath(job.tablePath),
			pointedimport.OutputPath(job.payloadPath))
	}
	return res, nil
}

package images

// Fluxo APONTADO do menu nativo (tela "Extrair imagens"): o usuário aponta um
// container ou uma imagem direta em qualquer pasta e extrai SÓ imagens para
// AO LADO do arquivo apontado — pasta com o stem do container (o nome dele
// sem a extensão, como hoje no layout de export) para registros, arquivo ao
// lado para imagem direta. Nenhum caminho canônico do
// app (data/<part>, mods/<part>, mods/exports) participa: a ref carrega o
// caminho absoluto em Disk e a leitura sai do arquivo apontado e do payload
// .imgb irmão dele.
//
// Part é plumbing interno invisível aqui: com Disk, a resolução ignora a
// part, e o formato dos containers (WPD/TRB/GTEX) é o mesmo na trilogia.
// Por isso as funções deste arquivo não recebem part — nunca é exibida nem
// escolhida na tela do appmenu.

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
)

// pointedInternalPart é a part interna das chamadas ao núcleo. Com Disk na
// ref ela não influencia leitura nem destino (ver o cabeçalho do arquivo).
const pointedInternalPart = "part1"

// PointedImageItem é um item extraível da listagem apontada. ID é a ref
// opaca da imagem (o frontend só a devolve); DestBase é o caminho absoluto
// de destino SEM extensão (a tela soma .dds/.png para conferir colisões).
type PointedImageItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	DestBase string `json:"destBase"`
	// Format/Width/Height vêm dos bytes do próprio arquivo (GTEX do registro
	// ou header DDS da imagem direta) quando a listagem os lê sem decodificar.
	Format string `json:"format,omitempty"`
	Width  uint32 `json:"width,omitempty"`
	Height uint32 `json:"height,omitempty"`
}

// PointedImageListing é o resultado de ListPointedImages: os itens de imagem
// do arquivo apontado (container expandido ou a própria imagem direta), a
// pasta de destino e quantos registros foram ignorados por não serem imagem.
type PointedImageListing struct {
	SourcePath     string             `json:"sourcePath"`
	DestDir        string             `json:"destDir"`
	Items          []PointedImageItem `json:"items"`
	IgnoredRecords int                `json:"ignoredRecords"`
	TotalRecords   int                `json:"totalRecords"`
	Direct         bool               `json:"direct"`
}

// ListPointedImages lista as imagens do arquivo apontado (container WPD/TRB
// ou imagem direta .dds/.png). Container exige o payload .imgb irmão — sem
// ele a leitura não funciona e o erro é explícito, sem fallback canônico.
// .imgb apontado direto é recusado: payload de container não é imagem
// autônoma (os bytes de mip não têm GTEX, nome nem dimensões).
func (ImageService) ListPointedImages(path string) (PointedImageListing, error) {
	env := ImageService{}.env()
	abs, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		return PointedImageListing{}, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return PointedImageListing{}, fmt.Errorf("arquivo apontado não encontrado: %s", abs)
	}
	if st.IsDir() {
		return PointedImageListing{}, fmt.Errorf("aponte um arquivo, não uma pasta: %s", abs)
	}
	base := filepath.Base(abs)
	ext := strings.ToLower(filepath.Ext(base))
	if ext == ".imgb" {
		return PointedImageListing{}, fmt.Errorf(
			"%s é payload de container, não uma imagem autônoma — aponte a tabela (.xfv/.xgr/.trb) ao lado dele", base)
	}
	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     filepath.ToSlash(base),
		Platform: core.ImagePlatformOf(base),
		Disk:     abs,
	})
	switch {
	case core.IsContainerExt(base):
		return pointedContainerListing(env, abs, ref)
	case ext == ".dds" || ext == ".png":
		return pointedDirectListing(abs, ref, st.Size())
	default:
		return PointedImageListing{}, fmt.Errorf(
			"arquivo não é container de imagem nem imagem direta (.dds/.png): %s", base)
	}
}

func pointedContainerListing(env *common.Env, abs, ref string) (PointedImageListing, error) {
	if err := validatePointedPair(abs); err != nil {
		return PointedImageListing{}, err
	}
	out := PointedImageListing{
		SourcePath: abs,
		DestDir:    filepath.Join(filepath.Dir(abs), pointedContainerStem(abs)),
		Items:      []PointedImageItem{},
	}
	nodes, err := (ImageService{}).ListImageContainer(pointedInternalPart, ref)
	if err != nil {
		return PointedImageListing{}, err
	}
	out.TotalRecords = len(nodes)

	// Formato/dimensões dos registros vêm da seção de cada um (GTEX), lidos
	// do container apontado uma vez só — sem decodificar pixel nenhum.
	kind, raw := pointedTableRaw(env, pointedInternalPart, ref)
	for _, node := range nodes {
		if node.Kind != "image" || node.ImageRef == "" {
			out.IgnoredRecords++
			continue
		}
		r, derr := core.DecodeImageRef(node.ImageRef)
		if derr != nil {
			out.IgnoredRecords++
			continue
		}
		record := imageRecordFileName(env, pointedInternalPart, r)
		item := PointedImageItem{
			ID:       node.ImageRef,
			Name:     record,
			Size:     int64(node.Size),
			DestBase: filepath.Join(out.DestDir, record),
		}
		if kind != "" {
			if sec, serr := core.ImageRecordSection(kind, raw, r.Entry); serr == nil {
				if g, gerr := imgbcore.SectionGTEX(sec); gerr == nil {
					item.Format = imgbcore.FormatName(g.Format)
					item.Width = uint32(g.Width)
					item.Height = uint32(g.Height)
				}
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func pointedDirectListing(abs, ref string, size int64) (PointedImageListing, error) {
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return PointedImageListing{}, err
	}
	name := imageOutputBase(r)
	out := PointedImageListing{
		SourcePath: abs,
		DestDir:    filepath.Dir(abs),
		Direct:     true,
		Items: []PointedImageItem{{
			ID:       ref,
			Name:     name,
			Size:     size,
			DestBase: filepath.Join(filepath.Dir(abs), name),
		}},
		TotalRecords: 1,
	}
	if strings.EqualFold(filepath.Ext(abs), ".dds") {
		if head, herr := readHeadBytes(abs, 4096); herr == nil {
			if info, ierr := imagery.InfoDDS(head); ierr == nil {
				out.Items[0].Format = info.Format
				out.Items[0].Width = info.Width
				out.Items[0].Height = info.Height
			}
		}
	} else {
		out.Items[0].Format = "PNG"
	}
	return out, nil
}

// validatePointedPair exige o payload .imgb irmão do container apontado.
// Sem o par, nenhum registro decodifica — o erro nomeia o caminho esperado.
func validatePointedPair(containerAbs string) error {
	sibling := filepath.FromSlash(core.ImagePairPath(filepath.ToSlash(containerAbs)))
	if st, err := os.Stat(sibling); err != nil || st.IsDir() {
		return fmt.Errorf("payload do container não encontrado: %s (esperado ao lado de %s)",
			sibling, filepath.Base(containerAbs))
	}
	return nil
}

// pointedTableRaw lê a tabela apontada uma vez para a listagem tirar o
// GTEX de cada seção. Falha devolve ("", nil) e os itens saem sem o retrato.
func pointedTableRaw(env *common.Env, part, ref string) (string, []byte) {
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return "", nil
	}
	f, err := filelist.ResolveImageFile(env, part, r)
	if err != nil {
		return "", nil
	}
	raw, err := f.Read()
	if err != nil {
		return "", nil
	}
	return core.ContainerKind(r.Path, raw), raw
}

func readHeadBytes(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, limit)
	n, rerr := f.Read(buf)
	if n == 0 {
		if rerr != nil {
			return nil, rerr
		}
		return nil, fmt.Errorf("arquivo vazio: %s", path)
	}
	return buf[:n], nil
}

// pointedContainerStem é o nome da pasta de destino do container apontado:
// o nome do arquivo sem a extensão (veffs.us.win32.xfv -> veffs.us.win32).
// O nome COMPLETO não serve ao lado do binário — colidiria com o próprio
// arquivo container na mesma pasta.
func pointedContainerStem(containerAbs string) string {
	base := filepath.Base(containerAbs)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// pointedDestBase resolve o destino (sem extensão) de UMA ref apontada,
// com a mesma régua da listagem: pasta do container para registros, ao
// lado do arquivo para imagem direta. Ref sem Disk é recusada.
func pointedDestBase(env *common.Env, r core.ImageRef) (string, error) {
	if strings.TrimSpace(r.Disk) == "" {
		return "", fmt.Errorf("referência não apontada")
	}
	abs := r.Disk
	switch {
	case r.Entry != "":
		record := imageRecordFileName(env, pointedInternalPart, r)
		if record == "" || record == "." || record == ".." || strings.ContainsAny(record, `/\`) {
			return "", fmt.Errorf("nome do registro inválido: %q", record)
		}
		return filepath.Join(filepath.Dir(abs), pointedContainerStem(abs), record), nil
	case core.IsContainerExt(r.Path):
		return "", fmt.Errorf("container sem registro selecionado: %s", filepath.Base(abs))
	default:
		return filepath.Join(filepath.Dir(abs), imageOutputBase(r)), nil
	}
}

// pointedFormats valida o formato pedido pela tela ("dds", "png" ou
// "dds+png") e o traduz para a lista de formatos por imagem.
func pointedFormats(format string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "dds":
		return []string{"dds"}, nil
	case "png":
		return []string{"png"}, nil
	case "dds+png":
		return []string{"dds", "png"}, nil
	default:
		return nil, fmt.Errorf("formato %q inválido (esperado dds, png ou dds+png)", format)
	}
}

// ExtractPointedImages grava as refs apontadas (ids da listagem) ao lado do
// binário, nos formatos pedidos. Overwrite=false recusa destino existente
// por item (a tela confirma tudo-antes via modal). O par do container é
// revalidado por ref antes de gravar.
func (ImageService) ExtractPointedImages(ids []string, format string, overwrite bool) (dto.BatchResult, error) {
	env := ImageService{}.env()
	formats, err := pointedFormats(format)
	if err != nil {
		return dto.BatchResult{}, err
	}
	res := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
	for _, id := range ids {
		r, derr := core.DecodeImageRef(id)
		if derr != nil {
			res.Failed = append(res.Failed, id+": "+derr.Error())
			continue
		}
		if r.Entry != "" || core.IsContainerExt(r.Path) {
			if verr := validatePointedPair(r.Disk); verr != nil {
				res.Failed = append(res.Failed, r.Path+": "+verr.Error())
				continue
			}
		}
		destBase, derr := pointedDestBase(env, r)
		if derr != nil {
			res.Failed = append(res.Failed, r.Path+": "+derr.Error())
			continue
		}
		for _, f := range formats {
			res.Total++
			target := destBase + "." + f
			// Imagem direta extraída no mesmo formato cairia sobre o próprio
			// arquivo apontado — é identidade, não extração: recusa explícita.
			if strings.EqualFold(filepath.Clean(target), filepath.Clean(r.Disk)) {
				res.Failed = append(res.Failed,
					target+": destino é o próprio arquivo apontado (escolha o outro formato)")
				continue
			}
			if !overwrite {
				if _, serr := os.Stat(target); serr == nil {
					res.Failed = append(res.Failed, target+": destino já existe")
					continue
				}
			}
			if serr := (ImageService{}).saveImage(pointedInternalPart, id, f, target); serr != nil {
				res.Failed = append(res.Failed, r.Path+": "+serr.Error())
				continue
			}
			res.Done = append(res.Done, target)
		}
	}
	return res, nil
}

// PointedTargetsExist responde, por caminho, se o destino já existe — é a
// conferência que alimenta o modal único de colisão da tela.
func (ImageService) PointedTargetsExist(paths []string) []bool {
	out := make([]bool, len(paths))
	for i, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out[i] = true
		}
	}
	return out
}

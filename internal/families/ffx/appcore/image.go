// Operações de IMAGEM arquivo→arquivo (.dds.phyre):
//
//	EXTRAIR — container apontado → .dds ou .png AO LADO dele (mesma régua de
//	colisão do export: sem colisão grava <stem>.<ext>; com colisão o
//	chamador decide prefixo extract_/sobrescrever);
//
//	IMPORTAR — .dds apontado + containers .dds.phyre apontados (multi): o
//	casamento é por DIMENSÕES e FORMATO DX (o nome pode ser ignorado,
//
// desde que batam as informações do header), o pack é sobre o container
// APONTADO (ddsphyre.PackDDS) e a saída é imported/<stem>.dds.phyre ao
// lado de cada container.
//
// Imagem não precisa de encoding/macrodic (ver TODO do runtime.go).
package appcore

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/codecs/ddsphyre"
)

// ExtractImageRequest é o pedido de extração de textura.
type ExtractImageRequest struct {
	// Phyres são os containers .dds.phyre apontados (multi-seleção).
	Phyres []string
	// Artifact é o que extrair (.dds ou .png).
	Artifact ImageArtifact
	// OutDir muda o destino ("" = ao lado de cada container).
	OutDir string
	// Collision é a política de sobrescrita (régua do export).
	Collision CollisionPolicy
}

// ImportImageRequest é o pedido de import de textura.
type ImportImageRequest struct {
	// DDS é o .dds apontado (a imagem nova).
	DDS string
	// Phyres são os containers .dds.phyre apontados (multi-seleção).
	Phyres []string
	// OutDir muda o destino ("" = imported/ ao lado de cada container).
	OutDir string
	// Collision é a política de sobrescrita do binário de saída.
	Collision CollisionPolicy
}

// ExtractImage extrai .dds ou .png de cada container apontado.
func ExtractImage(ctx context.Context, req ExtractImageRequest) (ExportResult, error) {
	if len(req.Phyres) == 0 {
		return ExportResult{}, fmt.Errorf("nenhuma textura selecionada")
	}
	result := ExportResult{Outcomes: make([]FileOutcome, 0, len(req.Phyres))}
	for _, phyre := range req.Phyres {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		result.Outcomes = append(result.Outcomes, extractOneImage(req, phyre))
	}
	return result, nil
}

// ExtractImagesRequest é o pedido de extração em lote da tela "Extrair
// imagens" do appmenu: vários phyres apontados, um ou mais formatos por
// phyre (.dds e/ou .png), sempre ao lado de cada container.
type ExtractImagesRequest struct {
	Phyres    []string
	Formats   []ImageArtifact
	Collision CollisionPolicy
}

// ExtractImages extrai cada formato pedido de cada phyre apontado. Um
// outcome por (phyre, formato); a decisão de colisão é do chamador
// (CollisionFail devolve StatusCollision com o destino no Reason).
func ExtractImages(ctx context.Context, req ExtractImagesRequest) (ExportResult, error) {
	if len(req.Phyres) == 0 {
		return ExportResult{}, fmt.Errorf("nenhuma textura selecionada")
	}
	if len(req.Formats) == 0 {
		return ExportResult{}, fmt.Errorf("nenhum formato selecionado")
	}
	result := ExportResult{Outcomes: make([]FileOutcome, 0, len(req.Phyres)*len(req.Formats))}
	for _, phyre := range req.Phyres {
		for _, artifact := range req.Formats {
			select {
			case <-ctx.Done():
				return result, ctx.Err()
			default:
			}
			result.Outcomes = append(result.Outcomes,
				extractOneImageArtifact(phyre, artifact, "", req.Collision))
		}
	}
	return result, nil
}

// extractOneImage processa UM container no formato do pedido legado.
func extractOneImage(req ExtractImageRequest, phyre string) FileOutcome {
	return extractOneImageArtifact(phyre, req.Artifact, req.OutDir, req.Collision)
}

// extractOneImageArtifact decodifica UM phyre para UM formato e grava ao
// lado dele (ou em outDir quando informado).
func extractOneImageArtifact(phyre string, artifact ImageArtifact, outDir string, collision CollisionPolicy) FileOutcome {
	outcome := FileOutcome{Input: phyre, Kind: "images", Status: StatusFailed}

	d, err := DetectFile(phyre)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = err.Error()
		return outcome
	}
	if d.Format != FormatPhyre {
		outcome.Status = StatusMismatch
		outcome.Reason = Incompatible(phyre, "textura .dds.phyre", d.Format.String(), "não é uma textura").Error()
		return outcome
	}

	texture, err := ddsphyre.ParseFile(phyre)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = fmt.Sprintf("decodificando textura: %v", err)
		return outcome
	}

	raw, err := phyreArtifactBytes(texture, artifact)
	if err != nil {
		outcome.Reason = fmt.Sprintf("convertendo para %s: %v", artifact, err)
		return outcome
	}

	target, existed := ExtractImageOutputPath(phyre, artifact, collision)
	if outDir != "" {
		target = filepath.Join(outDir, filepath.Base(target))
	}
	if existed && collision == CollisionFail {
		outcome.Status = StatusCollision
		outcome.Reason = target
		return outcome
	}
	if err := writeChecked(target, raw); err != nil {
		outcome.Reason = err.Error()
		return outcome
	}

	outcome.Output = target
	if existed {
		outcome.Status = StatusOverwritten
	} else {
		outcome.Status = StatusWritten
	}
	return outcome
}

// phyreArtifactBytes materializa o phyre parseado como .dds ou .png.
func phyreArtifactBytes(texture *ddsphyre.Texture, artifact ImageArtifact) ([]byte, error) {
	dds, err := texture.ExtractToDDS()
	if err != nil {
		return nil, err
	}
	if artifact == ImagePNG {
		return ddsphyre.DDSToPNG(dds)
	}
	return dds, nil
}

// PhyreInfo é o retrato de um phyre apontado SEM decodificar pixels além do
// parse do header: tudo aqui vem dos bytes do próprio arquivo (a versão do
// jogo NÃO é derivável do phyre — só formato, dimensões e plataforma do
// codec).
type PhyreInfo struct {
	Path        string `json:"path"`
	Format      string `json:"format"`
	Platform    string `json:"platform"`
	Width       uint32 `json:"width"`
	Height      uint32 `json:"height"`
	MipmapCount uint32 `json:"mipmapCount"`
	AssetPath   string `json:"assetPath,omitempty"`
	Size        int64  `json:"size"`
}

// ProbePhyre lê o header do phyre apontado e devolve seu retrato. Arquivo
// que não é phyre válido vira IncompatibleError.
func ProbePhyre(path string) (PhyreInfo, error) {
	d, err := DetectFile(path)
	if err != nil {
		return PhyreInfo{}, err
	}
	if d.Format != FormatPhyre {
		return PhyreInfo{}, Incompatible(path, "textura .dds.phyre", d.Format.String(), "não é uma textura")
	}
	texture, err := ddsphyre.ParseFile(path)
	if err != nil {
		return PhyreInfo{}, fmt.Errorf("decodificando textura: %w", err)
	}
	info := PhyreInfo{
		Path:        path,
		Format:      texture.Format,
		Platform:    texture.Platform,
		Width:       texture.Width,
		Height:      texture.Height,
		MipmapCount: texture.MipmapCount,
		AssetPath:   texture.AssetPath,
	}
	if st, serr := os.Stat(path); serr == nil {
		info.Size = st.Size()
	}
	return info, nil
}

// PhyrePreviewPNG devolve a prévia PNG (data URL) do phyre apontado e o seu
// retrato — é a decodificação sob demanda da tela de extração (uma imagem
// por vez, nunca o lote inteiro).
func PhyrePreviewPNG(path string) (string, PhyreInfo, error) {
	info, err := ProbePhyre(path)
	if err != nil {
		return "", PhyreInfo{}, err
	}
	texture, err := ddsphyre.ParseFile(path)
	if err != nil {
		return "", PhyreInfo{}, fmt.Errorf("decodificando textura: %w", err)
	}
	raw, err := phyreArtifactBytes(texture, ImagePNG)
	if err != nil {
		return "", PhyreInfo{}, fmt.Errorf("convertendo para PNG: %w", err)
	}
	return phyreDataURL("image/png", raw), info, nil
}

func phyreDataURL(media string, payload []byte) string {
	if len(payload) == 0 {
		return ""
	}
	return "data:" + media + ";base64," + base64.StdEncoding.EncodeToString(payload)
}

// DDSFileInfo é o retrato do header de um .dds apontado (o box direito da
// tela "Importar imagens" do appmenu: formato/dimensões para o casamento).
type DDSFileInfo struct {
	Path        string `json:"path"`
	Format      string `json:"format"`
	Width       uint32 `json:"width"`
	Height      uint32 `json:"height"`
	MipMapCount uint32 `json:"mipmapCount"`
	Size        int64  `json:"size"`
}

// PreviewDDSFile devolve a prévia PNG (data URL) de UM .dds apontado e o seu
// retrato — a decodificação sob demanda do box direito da tela "Importar
// imagens" do appmenu (um arquivo por vez, nunca o lote inteiro).
func PreviewDDSFile(path string) (string, DDSFileInfo, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", DDSFileInfo{}, fmt.Errorf("lendo %s: %w", filepath.Base(path), err)
	}
	probe, err := ddsphyre.ProbeDDS(raw)
	if err != nil {
		return "", DDSFileInfo{}, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	png, err := ddsphyre.DDSToPNG(raw)
	if err != nil {
		return "", DDSFileInfo{}, fmt.Errorf("convertendo para PNG: %w", err)
	}
	info := DDSFileInfo{
		Path:        path,
		Format:      probe.Format,
		Width:       probe.Width,
		Height:      probe.Height,
		MipMapCount: probe.MipMapCount,
	}
	if st, serr := os.Stat(path); serr == nil {
		info.Size = st.Size()
	}
	return phyreDataURL("image/png", png), info, nil
}

// PhyreDDSIdentical diz se o .dds empacotado sobre o phyre apontado produz o
// MESMO conteúdo do container — a régua do comparador de cópias do app
// (ddsphyre.PayloadHash: SHA-256 do payload, os pixels puros sem header).
// Incompatível (formato/dimensões/mips) volta false: quem reporta a
// divergência é a gravação; o comparador é advisory (aviso + desliga o
// importar), nunca erro.
func PhyreDDSIdentical(phyrePath string, dds []byte) (bool, error) {
	// Incompatível (formato/dimensões/mips) não é idêntico: o hash do payload
	// sozinho não pega header trocado em DX11 (o PackDDS não checa dimensões
	// nessa plataforma) — a validação explícita vem antes.
	if verr := ValidateDDSForPhyre(phyrePath, dds); verr != nil {
		return false, nil
	}
	original, err := os.ReadFile(phyrePath)
	if err != nil {
		return false, fmt.Errorf("lendo textura: %w", err)
	}
	packed, err := ddsphyre.PackDDS(original, dds)
	if err != nil {
		return false, nil
	}
	wantHash, wantSize, err := ddsphyre.PayloadHash(original)
	if err != nil {
		return false, err
	}
	gotHash, gotSize, err := ddsphyre.PayloadHash(packed)
	if err != nil {
		return false, err
	}
	return wantHash == gotHash && wantSize == gotSize, nil
}

// ValidateDDSForPhyre confere o header do .dds contra o phyre apontado —
// formato, dimensões e mips (a DDS conta a textura base como mip; a régua é
// a do PackDDS). É a revalidação AUTORITATIVA da tela "Importar imagens": o
// frontend compara metadados para o aceite rápido, mas é aqui que o par é
// recusado quando os bytes divergem — vale para TODAS as plataformas (o
// PackDDS só checa dimensões/mips em GNM/NVN).
func ValidateDDSForPhyre(phyrePath string, dds []byte) error {
	texture, err := ddsphyre.ParseFile(phyrePath)
	if err != nil {
		return fmt.Errorf("decodificando textura: %w", err)
	}
	probe, err := ddsphyre.ProbeDDS(dds)
	if err != nil {
		return err
	}
	if probe.Format != texture.Format {
		return fmt.Errorf("formato: phyre %q, DDS %q", texture.Format, probe.Format)
	}
	if probe.Width != texture.Width || probe.Height != texture.Height {
		return fmt.Errorf("dimensões: phyre %dx%d, DDS %dx%d",
			texture.Width, texture.Height, probe.Width, probe.Height)
	}
	fixed := probe.MipMapCount
	if fixed > 1 {
		fixed--
	} else {
		fixed = 0
	}
	if fixed != texture.MipmapCount {
		return fmt.Errorf("mipmaps: phyre %d, DDS %d", texture.MipmapCount, fixed)
	}
	return nil
}

// PointedPhyreDestBase é o destino (sem extensão) da imagem extraída do
// phyre apontado: <pasta>/<stem>, ao lado do container.
func PointedPhyreDestBase(phyrePath string) string {
	dir := filepath.Dir(phyrePath)
	stem := strings.TrimSuffix(filepath.Base(phyrePath), ".dds.phyre")
	if !strings.EqualFold(filepath.Ext(phyrePath), ".phyre") {
		stem = strings.TrimSuffix(filepath.Base(phyrePath), filepath.Ext(phyrePath))
	}
	return filepath.Join(dir, stem)
}

// ImportImageFile empacota o .dds apontado em cada container compatível.
// O casamento IGNORA o nome: o que precisa bater são as dimensões e o
// formato DX do header do DDS contra o do container (mesmo formato, mesma
// dimensão — realocar fixups é iteração futura do ddsphyre).
func ImportImageFile(ctx context.Context, req ImportImageRequest) (ImportResult, error) {
	if strings.TrimSpace(req.DDS) == "" {
		return ImportResult{}, fmt.Errorf("nenhum .dds selecionado")
	}
	if len(req.Phyres) == 0 {
		return ImportResult{}, fmt.Errorf("nenhum .dds.phyre selecionado")
	}

	dds, err := os.ReadFile(req.DDS)
	if err != nil {
		return ImportResult{}, fmt.Errorf("lendo %s: %w", filepath.Base(req.DDS), err)
	}

	result := ImportResult{Outcomes: make([]FileOutcome, 0, len(req.Phyres))}
	for _, phyre := range req.Phyres {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		result.Outcomes = append(result.Outcomes, importOneImage(req, dds, phyre))
	}
	return result, nil
}

// importOneImage processa UM container.
func importOneImage(req ImportImageRequest, dds []byte, phyre string) FileOutcome {
	outcome := FileOutcome{Input: phyre, Kind: "images", Status: StatusFailed}

	d, err := DetectFile(phyre)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = err.Error()
		return outcome
	}
	if d.Format != FormatPhyre {
		outcome.Status = StatusMismatch
		outcome.Reason = Incompatible(phyre, "textura .dds.phyre", d.Format.String(), "não é uma textura").Error()
		return outcome
	}

	container, err := os.ReadFile(phyre)
	if err != nil {
		outcome.Reason = fmt.Errorf("lendo textura: %w", err).Error()
		return outcome
	}

	// PackDDS valida o par (formato/dimensões) — divergência é erro de
	// formato nomeando os DOIS arquivos, como no import de texto.
	packed, err := ddsphyre.PackDDS(container, dds)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = Incompatible(phyre,
			fmt.Sprintf("textura compatível com %s", filepath.Base(req.DDS)),
			"textura .dds.phyre", err.Error()).Error()
		return outcome
	}

	target, existed := ImportOutputPath(phyre, req.Collision)
	if req.OutDir != "" {
		target = filepath.Join(req.OutDir, filepath.Base(phyre))
	}
	if existed && req.Collision == CollisionFail {
		outcome.Status = StatusCollision
		outcome.Reason = target
		return outcome
	}
	if err := writeChecked(target, packed); err != nil {
		outcome.Reason = err.Error()
		return outcome
	}

	outcome.Output = target
	if existed {
		outcome.Status = StatusOverwritten
	} else {
		outcome.Status = StatusWritten
	}
	return outcome
}

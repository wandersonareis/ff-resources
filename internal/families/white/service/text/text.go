package text

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white"
	"ffresources/internal/families/white/languages"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	logging "ffresources/internal/shared/logging"
)

// TextService e a ponte Wails minima da UI FF13 copiada do FFX. Ela le os
// arquivos de data/partN e as traducoes de mods/partN, sem conhecer o
// filelist/white bin: o importador (scripts/ff13import) ja deixou as duas
// arvores no caminho interno.
//
// A UI do FFX usa a interface de TextService (kind/version); o adaptador do
// frontend traduz kind/version para part/id e chama estes metodos.

// TextEntrySummary espelha white.TextEntrySummary para o binding do Wails.
type TextEntrySummary = white.TextEntrySummary

// TextUnitSummary espelha white.TextUnitSummary para o binding do Wails.
type TextUnitSummary = white.TextUnitSummary

// ListTextUnits lista as UNIDADES de TEXTO de data/partN.
//
// A lista nao traz arquivos: traz unidades (o conjunto de idiomas que
// compartilham o nome-base na mesma pasta). Isso e o que permite a arvore
// hibrida (a pasta com UMA unidade vira o no clicavel) e as referencias
// multi-idioma no dialogo do editor.
//
// Só entram unidades de TEXTO: arquivos .ztr soltos e containers .bin WPD
// (magic "WPD\0") que tenham um registro .ztr dentro. Os demais arquivos
// extraidos (imgb, xgr, wdb solto...) nao sao texto e ficam de fora. A pasta
// filelist/ fica de fora: os indices copies moram no grupo "Filelist".
func (TextService) ListTextUnits(part string) ([]white.TextUnitSummary, error) {
	env := TextService{}.env()
	part = common.NormalizePartID(part)
	roots := env.DataReadRoots(part)
	if len(roots) == 0 {
		return nil, fmt.Errorf("raiz de dados vazia para %s", part)
	}
	return ScanTextUnitsRoots(env, roots, parts.Get(part))
}

// GetTextEntry decodifica a UNIDADE de texto (kind ztr) de data/partN.
//
// O arquivo "_us" e o primario (o que a tabela mostra): o texto atual vem de
// mods/ quando existe, o pristine de data/. Os DEMAIS idiomas da unidade
// sao REFERENCIAS somente-leitura: entram em Original[lang], alinhados pelo
// ID do ZTR (o mesmo ID = a mesma linha).
//
// lang e o idioma que a FOLHA clicada representa (o filelist sabe o idioma
// do arquivo): o slot editavel ("us") vem SEMPRE — a base do rascunho precisa
// dele — e o idioma pedido entra em Text[lang] (o pristine dele, referencia
// somente-leitura).
//
// root/indexPath identificam a ORIGEM quando a folha veio do FILELIST. Nesse
// caso a unidade é resolvida no próprio índice/white bin (fonte validada) e
// NÃO passa pelo cache da coleção de data/ — as fontes não se misturam. root
// vazio mantém o caminho de /data.
func (TextService) GetTextEntry(part, id, lang, root, indexPath string) (dto.FileEntry, error) {
	env := TextService{}.env()
	part = common.NormalizePartID(part)
	id = config.NormalizeInternalPath(id)
	if id == "" {
		return dto.FileEntry{}, fmt.Errorf("id vazio")
	}
	lang = normalizeLang(lang)
	var unit *core.TextUnit
	var content *core.UnitContent
	if strings.TrimSpace(root) != "" {
		var err error
		unit, err = filelist.ResolveFilelistTextUnit(env, part, root, indexPath, id)
		if err != nil {
			return dto.FileEntry{}, err
		}
		FillUnitVariant(env, part, unit)
		content, err = core.ReadUnitContent(env, part, unit)
		if err != nil {
			return dto.FileEntry{}, err
		}
	} else {
		coll, err := CollectionFor(env, part)
		if err != nil {
			return dto.FileEntry{}, err
		}
		unit, err = CollectionUnit(env, coll, part, id)
		if err != nil {
			return dto.FileEntry{}, err
		}
		content, err = unitContentOf(env, coll, part, unit)
		if err != nil {
			return dto.FileEntry{}, err
		}
	}

	// A flag de mods decide o que a TABELA mostra: ligada = a traducao de
	// mods/, desligada = o pristine. Source/Target (o par de export) nao
	// mudam com ela.
	FillUnitVariant(env, part, unit)
	modsOn := env.EnableModsEnabled()
	primary := unit.PrimaryLang
	if primary == "" {
		primary = env.DefaultLanguage()
	}
	sourceLang := env.DefaultLanguage()
	// A identidade de EXIBIÇÃO é a mesma chave gtk1 da escrita v4: o hook
	// resolve plataforma/par uma vez e o escopo da entrada é o da UNIDADE
	// (part + variante de áudio), como no export.
	rowKeyHook := FF13RowKeyHook(env)
	keyEntry := dto.FileEntry{Metadata: dto.Metadata{
		Key: dto.WithVariantPrefix(part+"/"+unit.ID, core.UnitVariant(unit)),
		ID:  unit.ID,
	}}
	rows := make([]dto.TextRow, len(content.IDs))
	for i, key := range content.IDs {
		origText := content.Orig[key]
		cur := content.Cur[key]
		text := cur
		if !modsOn {
			text = origText
		}
		row := dto.TextRow{
			Index:    i,
			Key:      key,
			Name:     key,
			Text:     map[string]string{primary: text},
			Original: map[string]string{primary: origText},
			Source:   origText,
			Target:   cur,
			Hash:     hash.Texts(map[string]string{primary: origText}),
		}
		for refLang, m := range content.Refs {
			if txt, ok := m[key]; ok {
				row.Original[refLang] = txt
			}
		}
		// O filelist pode abrir uma unidade sem o source da config (fonte de
		// consulta): o idioma clicado vira o primario daquela leitura. Mesmo
		// assim, se o source existir como referencia, ele entra no Text — e o
		// frontend le/edita sempre a chave do source.
		if sourceLang != primary {
			if txt, ok := content.Refs[sourceLang][key]; ok {
				row.Text[sourceLang] = txt
			}
		}
		if lang != "" && lang != primary {
			if txt, ok := content.Refs[lang][key]; ok {
				row.Text[lang] = txt
			}
		}
		// Key vira o gtk1 do locale exibido; Name continua o ID bruto do ZTR
		// (e o raw da chave o carrega), que é o que o apply regrava no lugar
		// certo. Chave que não validar mantém a identidade legada da row.
		if gtk1, err := rowKeyHook(keyEntry, row, primary); err == nil {
			row.Key = gtk1
		}
		rows[i] = row
	}
	return dto.FileEntry{
		Metadata: dto.Metadata{
			Key:      part + "/" + unit.ID,
			ID:       unit.ID,
			RowCount: len(rows),
			Files:    unit.Files,
		},
		Rows: rows,
	}, nil
}

// ApplyTextCollection grava as edicoes em mods/partN. O original de data/
// nunca e alterado.
//
// A chave da collection e o ID DA UNIDADE ("<dir>/<base>"). Unidade com
// primario .ztr segue o fluxo de sempre (o ZTR e reescrito no modo
// comprimido e com TieMinLast). Unidade com primario .bin (container WPD) e
// reempacotada: o registro .ztr e reescrito e os demais vao byte a byte.
func (TextService) ApplyTextCollection(part string, c dto.Collection) (retErr error) {
	env := TextService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("text.apply", core.TextOperationFields(part, "text", "collection", "apply", nil))
	rows := core.CountCollectionRows(c)
	defer func() {
		op.Finish(retErr, logging.Counts{Total: len(c), Processed: len(c), ChangedTexts: rows})
	}()
	roots := env.DataReadRoots(part)
	if len(roots) == 0 {
		return fmt.Errorf("raiz de dados vazia para %s", part)
	}
	for id, entry := range c {
		id = config.NormalizeInternalPath(id)
		if id == "" {
			continue
		}
		unit, err := ResolveUnitRoots(env, roots, parts.Get(part), id)
		if err != nil {
			return err
		}
		// A unidade pode vir inteira de data/ (sem passar pelo índice) e então
		// não carrega a sigla de áudio: completa só a METADATA das fontes.
		FillUnitVariant(env, part, unit)
		// O destino é a raiz da VARIANTE de áudio da unidade (a mesma do
		// filelist que a indexa). A chave do artefato manda; o índice completa.
		// O neutro é somente leitura de legado.
		variant := ""
		if _, _, keyVariant := dto.VariantOfKey(entry.Metadata.Key); keyVariant != "" {
			variant = keyVariant
		}
		if variant == "" {
			variant = core.UnitVariant(unit)
		}
		modsDir, err := core.PartRootVariant(env, "mods", part, variant)
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		// O codec e por ARQUIVO (o primario pode ser jp/ch/kr), nao um
		// "slot us" global: ler/gravar com o codec errado corrompe o texto.
		ks, err := core.TextCodecForLang(part, unit.PrimaryLang)
		if err != nil {
			return err
		}
		byKey := make(map[string]string, len(entry.Rows))
		for _, r := range entry.Rows {
			// O ID que regrava o ZTR: raw do gtk1 quando a row é v4, senão o
			// Name legado. A chave gtk1 inteira nunca é usada como ID.
			name := core.TextNodeRowName(r)
			if name == "" {
				continue
			}
			t := r.Text[unit.PrimaryLang]
			if t == "" && unit.PrimaryLang != "us" {
				t = r.Text["us"]
			}
			if t == "" {
				t = r.Target
			}
			byKey[name] = t
		}
		var blob []byte
		if unit.Container == "wpd" {
			blob, err = core.PackWpdText(modsDir, unit, ks, byKey)
		} else {
			blob, err = core.WriteZtrText(unit, ks, byKey)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		dst := filepath.Join(modsDir, filepath.FromSlash(unit.Primary))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, blob, 0o644); err != nil {
			return err
		}
	}
	// O mods/ mudou: a visão default cacheada (a tradução) está velha.
	invalidateCollection(env, part)
	return nil
}

// ConfigSnapshot alimenta o store de config da UI. Os caminhos saem as raizes
// data/ e mods/; a part ativa e a que a aba principal mandou (SetActivePart).
func (s TextService) ConfigSnapshot() dto.AppConfigSnapshot {
	return ConfigSnapshotForEnv(s.env())
}

// ConfigSnapshotForEnv monta o snapshot de config a partir do Env dado.
func ConfigSnapshotForEnv(env *common.Env) dto.AppConfigSnapshot {
	part := env.ActivePart()
	data, err := env.DataRoot("data")
	if err != nil {
		return dto.AppConfigSnapshot{
			EnableMods:      env.EnableModsEnabled(),
			GameVersion:     part,
			Platform:        env.Platform().String(),
			DefaultLanguage: env.DefaultLanguage(),
			TargetLanguage:  env.TargetLanguage(),
		}
	}
	mods, _ := env.DataRoot("mods")
	return dto.AppConfigSnapshot{
		GameFilesLocation: data,
		TranslateLocation: mods,
		EnableMods:        env.EnableModsEnabled(),
		GameVersion:       part,
		Platform:          env.Platform().String(),
		DefaultLanguage:   env.DefaultLanguage(),
		TargetLanguage:    env.TargetLanguage(),
	}
}

// ListLanguages devolve o catalogo COMPLETO de idiomas da trilogia, só com
// os CÓDIGOS. O backend não conhece nomes humanos: o frontend resolve o
// rótulo a partir do código (i18n).
//
// O FF13 usa o esquema de sufixo txt_XX: o "_us" é o texto editável e os
// demais entram como referências somente-leitura no diálogo do editor. A
// lista inclui as traduções comunitárias ck/uk/ru.
func (TextService) ListLanguages() []string {
	return languages.FF13Codes()
}

// ListSourceLanguages devolve os códigos que podem ser escolhidos como idioma
// FONTE. ck/uk/ru continuam no catálogo completo (referência), mas ficam fora
// do seletor de source por terem cobertura pequena/irregular na trilogia.
func (TextService) ListSourceLanguages() []string {
	return languages.SourceCodes()
}

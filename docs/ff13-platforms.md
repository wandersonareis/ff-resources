# FF13 — suporte a plataformas (Steam/PS3/Xbox 360)

Plano na branch `ff13-platforms`, seguindo o modelo já validado no FFX
(`internal/families/ffx/profile/common/platform.go`,
`file_accessor.go` e `interactions/ffx_app_config.go`).

## 1. Objetivo

Separar os dados do Pulse por **plataforma de origem** — `win32` (Steam),
`ps3` e `x360` — sem duplicar o app:

- árvore pristine por plataforma: `data/<plataforma>/partN`;
- traduções por plataforma: `mods/<plataforma>/partN`;
- raiz de instalação por part **e** plataforma no config;
- detecção automática da plataforma pela raiz e escolha explícita na UI;
- migração transparente do layout antigo (`data/partN`, `mods/partN`).

## 2. Estado atual e lacunas

| Área | Hoje | Lacuna para console |
|---|---|---|
| Dados | `data/partN` único | PS3/X360 sobrescrevem/confundem o pristine Steam |
| Mods | `mods/partN` único | tradução de PS3 pode vazar para Steam e vice-versa |
| Config | `roots` por part | só guarda uma instalação por jogo |
| Filelist | pareamento por nome | `white_scru.*.sdat`, `white_imgdat_*` e sufixos `e`/`u/2u` não são reconhecidos |
| Imagens | GTEX/PS3 | X360 tiled (export embaralhado; import não suportado) |
| Importador | `scripts/ff13import` assume u/c | não extrai texto de zona de PS3/X360 |

## 3. Modelo FFX a replicar

1. `common.Platform` (`string`) com `ParsePlatform`, `DetectPlatform`,
   `SetCurrentPlatform`/`CurrentPlatform` e `PlatformLocationKey`.
2. Config com `Platform` + uma location por plataforma
   (`Steam/PS3/X360GameFilesLocation`) e migração de config legada.
3. `LayoutVersion` + migração única do layout antigo para `data/steam/...`
   e `mods/steam/...`.
4. `ModsPathFor`, `ModsPathForSource`, `ModsExportsDir` e
   `CheckWritablePath`: a árvore do jogo é somente leitura; toda escrita vai
   para `mods/<plataforma>/...`.

## 4. Arquitetura proposta (FF13)

### 4.1 Plataforma

`internal/families/white/profile/common/platform.go`:

- `PlatformWin32 = "win32"`, `PlatformPS3 = "ps3"`, `PlatformX360 = "x360"`.
- `ParsePlatform` aceita `steam`/`pc` como alias de `win32`.
- `DetectPlatform(root)`:
  1. `white_data/zone/*.x360.bin` ou `filelistu.x360.bin` → `x360`;
  2. `PS3_GAME`, `USRDIR` ou `*.ps3.bin` → `ps3`;
  3. `*.win32.bin` → `win32` (default histórico).
- `SetCurrentPlatform` no boot e ao trocar a plataforma no config.

### 4.2 Config e layout

`profile/appconfig` ganha:

- `Platform string`;
- `Roots map[string]string` com chave `"<part>|<platform>"` (ex.:
  `"part1|ps3"`), mantendo leitura do formato antigo por part;
- `LayoutVersion int`.

Migração (`LayoutVersion` 1 do FF13, que ainda não tem o campo):

- mover `data/partN` → `data/steam/partN`;
- mover `mods/partN` → `mods/steam/partN`;
- preservar `mods/translated`, `mods/edits` e `mods/filelist-inserts.*`
  compartilhados;
- não herdar a raiz de uma plataforma para outra.

`profile/config`:

- `DataRoot(kind)` devolve `data/<platform>` e `mods/<platform>`;
- `PartRoot(kind, part)` vira `PartRoot(kind, part, platform)`;
- `GameRoot(part)` passa a considerar a plataforma ativa;
- novos helpers espelhando o FFX: `ModsPathFor`, `ModsPathForSource`,
  `ModsExportsDir`, `CheckWritablePath` (usar `internal/shared/modslayout`).

### 4.3 Parts e filelists

`profile/parts.Part` ganha `Platform()` e as regras passam a ser por
plataforma:

- `PairKey`: remover o segmento `.ps3`/`.x360` (hoje só `.win32` no part3);
- reconhecer `white_scru.ps3.sdat` como white bin do `filelist_scru.ps3.bin`;
- reconhecer `white_imgdat_0/1.x360.bin` como bins auxiliares do XIII-2 X360;
- mapear sufixos de áudio por plataforma:
  - PS3 FF13/FF13-2: `u/c`;
  - X360 FF13-2: `e` (inglês) e `j` (japonês, se existir);
  - LR PS3: `u`/`2u`; LR PC continua `a/v`;
- `SourceOf`/`LanguageOf`/`SiglaOf` passam a devolver a sigla canônica
  (`u/c/a/v`) mesmo com nome de console.

### 4.4 Imagens

- Manter PS3 como está (GTEX + Morton unswizzle + BGRA).
- **X360: bloquear export/import de imagem** até existir des-tiling/retiling;
  a IMGBlibrary de referência também não desfaz swizzle nem reempacota X360.
- Expor `ImageWritable` no DTO para a UI desabilitar as ações de imagem em x360.
- `.imgb`/`.trb`/`.xgr` continuam acessíveis para metadados/inspeção.

### 4.5 Importador de dados

`scripts/ff13import` recebe `-platform` e usa as mesmas regras das parts:

- não descartar `_img2` incondicionalmente (LR usa `white_img2u`);
- resolver `z.primary` pela sigla canônica da plataforma, não por `"u"` fixo;
- extrair texto de zona nas três plataformas;
- destino `data/<platform>/<part>` e `mods/<platform>/<part>`.

## 5. UI e UX

- Seletor de plataforma (Steam/PS3/Xbox 360) ao lado do seletor de jogo, com
  o caminho da instalação da plataforma ativa.
- Ao trocar de plataforma, recarregar roots, filelists, texto e imagens e
  invalidar os caches (`filelistCache`, `imageFileIndexCache`, `InvalidateYkd`).
- Avisos:
  - “Imagens Xbox 360 não são editáveis nesta versão”;
  - “Faltam discos desta instalação do FFXIII” (X360 multi-disco).
- Diagnóstico mostrando plataforma detectada e raiz em uso.

## 6. Testes e critérios de aceite

- Unitários: `ParsePlatform`, `DetectPlatform`, migração de config/layout,
  `PairKey` por plataforma e `LanguageOf`/`SiglaOf` de console.
- Codecs: fixtures **sintéticos** de `.ps3`/`.x360`; testes reais opt-in por
  env (`FF13_PS3_ROOT`, `FF13_X360_ROOT`). Nunca commitar dado de jogo.
- E2E manual com `D:\Mestre\Compressed`:
  1. FFXIII PS3 e X360 (Discos 1–3): navegar, texto e imagem (PS3 OK,
     X360 bloqueada);
  2. FFXIII-2 PS3 e X360: idem, incluindo filelists criptografados;
  3. LR PS3: texto/imagem; LR X360 quando o dump existir.
- Gate: `task check:ff13`, `task test:ff13`, `task build:ff13` e teste visual
  em `task run:server:ff13` depois da última alteração.

## 7. Fases

1. **Config e layout** (sem mudança funcional): `Platform`, locations por
   plataforma, `LayoutVersion` 4 e migração `data/partN` → `data/steam/partN`,
   `mods/partN` → `mods/steam/partN`. Testes de migração + `task compile`.
2. **Descoberta por plataforma**: `PairKey`/`LanguageOf`/`SiglaOf` console,
   `sdat`/`imgdat`, cache por plataforma. Rodar o inventário de texto e
   comparar PS3 × X360 (critério: PS3 ⊆ X360 no XIII-2; igualdade no XIII).
3. **UI**: seletor de plataforma e avisos; teste no navegador.
4. **Imagens**: gate `ImageWritable=false` para X360; testes de export/import
   por plataforma.
5. **Importador `-platform`** e extração de zonas; atualizar README/docs.
6. **LR**: receber o dump X360, inventariar e fechar a comparação.

## 8. Fora de escopo desta branch

- Implementar des-tiling/retiling de texturas X360.
- Suporte a PS4 (a trilogia não tem versão PS4 no escopo).
- Reescrever os codecs: eles já leem os três formatos; o trabalho é de
  orquestração, nomenclatura e UX.






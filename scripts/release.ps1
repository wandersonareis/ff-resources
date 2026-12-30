#Requires -Version 5.1
<#
.SYNOPSIS
  Publica um release misto do monorepo ff-resources.

.DESCRIPTION
  Um release por lote:
    - VERSION (raiz) = versão do release train (semver, monotônica);
    - apps/<app>/VERSION = versão exibida do app;
    - um zip por app incluído + ff-resources-suite.zip + SHA256SUMS;
    - tag v<train> no repositório atual (GitHub).

  Os apps que não estão no lote continuam nos releases anteriores: o updater
  deles recebe o release novo, não acha o asset com o próprio prefixo e
  ignora (noAssetIsUpToDate).

.EXAMPLE
  task release:ff13
  task release:all
  powershell -File scripts/release.ps1 -Apps ffx -DryRun
#>
[CmdletBinding()]
param(
    # Apps incluídos no lote: ffx, ff13, launcher (separados por vírgula).
    [string]$Apps = 'ffx,ff13',
    # Monta/publica só a suite (sem zips de app).
    [switch]$SuiteOnly,
    # Faz build, zip e hash, mas não publica no GitHub.
    [switch]$DryRun,
    # Marca o release como prerelease no GitHub.
    [switch]$Prerelease,
    # Publica como draft (não aparece no /releases/latest até publicar).
    [switch]$Draft,
    # Reutiliza os binários já buildados (não roda wails3 build).
    [switch]$SkipBuild,
    # Não constrói/anexa os pacotes Linux (.deb/.rpm/AppImage/portátil).
    [switch]$SkipLinux
)

$ErrorActionPreference = 'Stop'

$root = (Resolve-Path "$PSScriptRoot/..").Path
# O Windows PowerShell pode rodar sem o Git no PATH (o app usa o instalador
# padrão). Localiza o executável uma vez; gh lê o remote sozinho.
$gitExe = (Get-Command git -ErrorAction SilentlyContinue).Source
if (-not $gitExe) { $gitExe = "C:\Program Files\Git\cmd\git.exe" }
# O `gh` também exige o git no PATH (ele chama git internamente).
$gitDir = Split-Path -Parent $gitExe
if ($gitDir -and (($env:PATH -split ';') -notcontains $gitDir)) {
    $env:PATH = "$gitDir;$env:PATH"
}
# As tasks do Taskfile (package:linux:suite etc.) usam mkdir/uname/tail do
# Git for Windows; garante o usr\bin no PATH também no Windows PowerShell.
$gitUsrBin = Join-Path (Split-Path -Parent $gitDir) 'usr\bin'
if ((Test-Path -LiteralPath $gitUsrBin) -and (($env:PATH -split ';') -notcontains $gitUsrBin)) {
    $env:PATH = "$gitUsrBin;$env:PATH"
}
$releaseDir = Join-Path $root 'dist/release'
$suiteDir = Join-Path $root 'dist/suite'
$versionFile = Join-Path $root 'VERSION'

function Read-Trimmed([string]$path) {
    if (-not (Test-Path -LiteralPath $path)) { throw "arquivo ausente: $path" }
    return (Get-Content -LiteralPath $path -Raw).Trim()
}

function Assert-Semver([string]$v, [string]$what) {
    if ($v -notmatch '^\d+\.\d+\.\d+$') {
        throw "$what inválida: '$v' (esperado X.Y.Z)"
    }
}

function Compare-Semver([string]$a, [string]$b) {
    $pa = $a.Split('.') | ForEach-Object { [int]$_ }
    $pb = $b.Split('.') | ForEach-Object { [int]$_ }
    for ($i = 0; $i -lt 3; $i++) {
        if ($pa[$i] -gt $pb[$i]) { return 1 }
        if ($pa[$i] -lt $pb[$i]) { return -1 }
    }
    return 0
}

Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem

# Cria um zip com atributos Unix (exec bit) em vez de Compress-Archive: os
# portáteis Linux precisam sair executáveis no unzip do Linux. Cada entrada é
# um hashtable com Name, Source opcional e Mode (ex.: 0x81ED = 0100755).
function New-ZipWithUnixModes([string]$ZipPath, [object[]]$Entries) {
    if (Test-Path -LiteralPath $ZipPath) { Remove-Item -LiteralPath $ZipPath -Force }
    $fs = [System.IO.File]::Open($ZipPath, [System.IO.FileMode]::CreateNew)
    try {
        $zip = New-Object System.IO.Compression.ZipArchive($fs, [System.IO.Compression.ZipArchiveMode]::Create)
        try {
            foreach ($e in $Entries) {
                $entry = $zip.CreateEntry($e.Name, [System.IO.Compression.CompressionLevel]::Optimal)
                $entry.ExternalAttributes = ([int]$e.Mode) -shl 16
                if ($e.Source) {
                    $in = [System.IO.File]::OpenRead($e.Source)
                    try {
                        $out = $entry.Open()
                        try { $in.CopyTo($out) } finally { $out.Dispose() }
                    } finally { $in.Dispose() }
                }
            }
        } finally { $zip.Dispose() }
    } finally { $fs.Dispose() }
}

$version = Read-Trimmed $versionFile
Assert-Semver $version 'VERSION (train)'
$tag = "v$version"

# Configuração de cada app: nome do zip/asset, exe e VERSION própria.
$appMap = @{
    ffx     = @{ Asset = 'spira';    Exe = 'spira.exe';    Dir = 'apps/ffx';     Version = 'apps/ffx/VERSION' }
    ff13    = @{ Asset = 'pulse';    Exe = 'pulse.exe';    Dir = 'apps/ff13';    Version = 'apps/ff13/VERSION' }
    launcher = @{ Asset = 'launcher'; Exe = 'launcher.exe'; Dir = 'apps/launcher'; Version = 'apps/launcher/VERSION' }
}

$selected = @()
if (-not $SuiteOnly) {
    $selected = $Apps.Split(',') | ForEach-Object { $_.Trim().ToLower() } | Where-Object { $_ -ne '' } | Sort-Object -Unique
    foreach ($a in $selected) {
        if (-not $appMap.ContainsKey($a)) { throw "app desconhecido: $a (use ffx, ff13)" }
        if ($a -eq 'launcher') {
            throw "launcher não é publicado solto: ele existe apenas nos pacotes de suíte (todos os apps); use ffx/ff13 ou -SuiteOnly"
        }
    }
    if ($selected.Count -eq 0) { throw "nenhum app selecionado (use -SuiteOnly para só a suite)" }
}

# A tag tem de ser nova e maior que a última tag v*.
$existing = & $gitExe tag --list "$tag" 2>$null
if ($existing) { throw "tag $tag já existe" }
$lastTag = (& $gitExe tag --list 'v*' --sort=-v:refname 2>$null | Select-Object -First 1)
if ($lastTag) {
    $last = $lastTag.TrimStart('v')
    if ($last -match '^\d+\.\d+\.\d+$' -and (Compare-Semver $version $last) -le 0) {
        throw "VERSION $version precisa ser maior que a última tag $lastTag"
    }
}

Write-Host "release: train $version ($tag) apps: $($selected -join ', ')"
New-Item -ItemType Directory -Force -Path $releaseDir | Out-Null

# 0) Gate funcional: export/import multi-escopo em todos os formatos para os
#    dois apps. Roda em todo release (inclusive DryRun/SkipBuild): o objetivo
#    é barrar regressão de artefato/parser/import antes de publicar.
Write-Host "release: gate funcional (test:release)"
Push-Location $root
try { & wails3 task test:release } finally { Pop-Location }
if ($LASTEXITCODE -ne 0) { throw "test:release falhou" }

$assets = New-Object System.Collections.Generic.List[string]

# 1) Build dos apps do lote (a versão entra por -ldflags no Taskfile).
if (-not $SkipBuild) {
    foreach ($a in $selected) {
        $cfg = $appMap[$a]
        Write-Host "release: build $a ($($cfg.Dir))"
        Push-Location (Join-Path $root $cfg.Dir)
        try { & wails3 build } finally { Pop-Location }
    }
    # A suite precisa dos binários atuais dos dois jogos e do launcher; builda
    # o que faltar (sem publicar zip de app fora do lote).
    foreach ($a in @('ffx', 'ff13')) {
        $cfg = $appMap[$a]
        $exe = Join-Path $root (Join-Path $cfg.Dir (Join-Path 'bin' $cfg.Exe))
        if (-not (Test-Path -LiteralPath $exe)) {
            Write-Host "release: build $a (necessário para a suite)"
            Push-Location (Join-Path $root $cfg.Dir)
            try { & wails3 build } finally { Pop-Location }
        }
    }
    $launcherExe = Join-Path $root 'apps/launcher/bin/launcher.exe'
    if (-not (Test-Path -LiteralPath $launcherExe)) {
        Write-Host "release: build launcher (necessário para a suite)"
        & wails3 task build:launcher
        if ($LASTEXITCODE -ne 0) { throw "build:launcher falhou" }
    }
}

# 1b) Build Linux (Docker): pacotes soltos só dos apps do lote (FFX/FF13) e
#     ELFs necessários para a suíte (o launcher nunca é empacotado solto).
if (-not $SkipLinux -and -not $SkipBuild) {
    foreach ($a in $selected) {
        Write-Host "release: build Linux $a (Docker)"
        Push-Location $root
        try { & wails3 task "package:linux:$a" } finally { Pop-Location }
        if ($LASTEXITCODE -ne 0) { throw "package:linux:$a falhou" }
    }
    foreach ($a in @('ffx', 'ff13', 'launcher')) {
        $cfg = $appMap[$a]
        $linuxBin = Join-Path $root (Join-Path $cfg.Dir (Join-Path 'bin' $cfg.Asset))
        if (-not (Test-Path -LiteralPath $linuxBin)) {
            $taskName = if ($a -eq 'launcher') { 'build:linux:launcher' } else { "build:linux:$a" }
            Write-Host "release: build Linux $a (necessário para a suíte)"
            Push-Location $root
            try { & wails3 task $taskName } finally { Pop-Location }
            if ($LASTEXITCODE -ne 0) { throw "$taskName falhou" }
        }
    }
}

# 2) Zip de cada app do lote.
foreach ($a in $selected) {
    $cfg = $appMap[$a]
    $exe = Join-Path $root (Join-Path $cfg.Dir (Join-Path 'bin' $cfg.Exe))
    if (-not (Test-Path -LiteralPath $exe)) {
        throw "binário ausente: $exe (rode task build:$a)"
    }
    $appVersion = Read-Trimmed (Join-Path $root $cfg.Version)
    Assert-Semver $appVersion "$($cfg.Version)"
    $zipName = "$($cfg.Asset)-$version-portable-windows-amd64.zip"
    $zipPath = Join-Path $releaseDir $zipName
    if (Test-Path -LiteralPath $zipPath) { Remove-Item -LiteralPath $zipPath -Force }
    Compress-Archive -LiteralPath $exe -DestinationPath $zipPath -CompressionLevel Optimal
    Write-Host "release: $zipName (app $a $appVersion)"
    $assets.Add($zipPath)
}

# 2b) Pacotes Linux versionados dos apps do lote (só FFX/FF13): .deb, .rpm,
#     AppImage e o portátil (zip de entrada única, usado pelo auto-update e
#     por quem quer rodar sem instalar).
if (-not $SkipLinux) {
    foreach ($a in $selected) {
        $cfg = $appMap[$a]
        $binDir = Join-Path $root (Join-Path $cfg.Dir 'bin')
        $asset = $cfg.Asset
        $linuxAssets = @(
            @{ Src = (Join-Path $binDir "$asset.deb"); Name = "$asset-$version-linux-amd64.deb" },
            @{ Src = (Join-Path $binDir "$asset.rpm"); Name = "$asset-$version-linux-amd64.rpm" },
            @{ Src = (Join-Path $binDir "$asset-x86_64.AppImage"); Name = "$asset-$version-linux-amd64.AppImage" }
        )
        foreach ($item in $linuxAssets) {
            if (-not (Test-Path -LiteralPath $item.Src)) {
                throw "pacote Linux ausente: $($item.Src) (rode task package:linux:$a)"
            }
            $dest = Join-Path $releaseDir $item.Name
            if (Test-Path -LiteralPath $dest) { Remove-Item -LiteralPath $dest -Force }
            Copy-Item -LiteralPath $item.Src -Destination $dest -Force
            Write-Host "release: $($item.Name)"
            $assets.Add($dest)
        }
        $portableSrc = Join-Path $binDir $asset
        if (-not (Test-Path -LiteralPath $portableSrc)) {
            throw "binário Linux ausente: $portableSrc (rode task package:linux:$a)"
        }
        $portableName = "$asset-$version-portable-linux-amd64.zip"
        $portableZip = Join-Path $releaseDir $portableName
        # Zip com modo 0755: extrai executável no Linux (auto-update depende
        # de uma entrada de topo; o helper preserva o modo do alvo).
        New-ZipWithUnixModes -ZipPath $portableZip -Entries @(
            @{ Name = $asset; Source = $portableSrc; Mode = 0x81ED }
        )
        Write-Host "release: $portableName"
        $assets.Add($portableZip)
    }
}

# 2c) Pacotes de suíte Linux: TODOS os apps (launcher + spira + pulse) em
#     .deb, .rpm e zip portátil. O launcher só existe aqui; o AppImage não tem
#     launcher nem pacote de suíte (só os AppImages por app de FFX/FF13).
if (-not $SkipLinux) {
    Push-Location $root
    try { & wails3 task "package:linux:suite:pack" } finally { Pop-Location }
    if ($LASTEXITCODE -ne 0) { throw "package:linux:suite:pack falhou" }
    $linuxSuiteOut = Join-Path $root 'dist/linux-suite'
    $suiteLinuxAssets = @(
        @{ Src = (Join-Path $linuxSuiteOut 'ff-resources-suite.deb'); Name = "ff-resources-suite-$version-linux-amd64.deb" },
        @{ Src = (Join-Path $linuxSuiteOut 'ff-resources-suite.rpm'); Name = "ff-resources-suite-$version-linux-amd64.rpm" },
        @{ Src = (Join-Path $linuxSuiteOut 'ff-resources-suite-linux-amd64.zip'); Name = 'ff-resources-suite-linux-amd64.zip' }
    )
    foreach ($item in $suiteLinuxAssets) {
        if (-not (Test-Path -LiteralPath $item.Src)) {
            throw "pacote de suíte Linux ausente: $($item.Src) (rode task package:linux:suite)"
        }
        $dest = Join-Path $releaseDir $item.Name
        if (Test-Path -LiteralPath $dest) { Remove-Item -LiteralPath $dest -Force }
        Copy-Item -LiteralPath $item.Src -Destination $dest -Force
        Write-Host "release: $($item.Name)"
        $assets.Add($dest)
    }
}

# 3) Suite Windows: launcher.exe + os apps atuais + manifest/assets. Serve para
#    quem ainda não tem nada; os updaters ignoram (nome sem prefixo de app).
#    Monta por allowlist (não copia a pasta bin inteira, que pode ter logs,
#    data/config de teste ou artefatos Linux antigos).
if (-not (Test-Path -LiteralPath $suiteDir)) { New-Item -ItemType Directory -Force -Path $suiteDir | Out-Null }
Get-ChildItem -LiteralPath $suiteDir -Force | Remove-Item -Recurse -Force
$launcherExe = Join-Path $root 'apps/launcher/bin/launcher.exe'
$ffxExe = Join-Path $root 'apps/ffx/bin/spira.exe'
$ff13Exe = Join-Path $root 'apps/ff13/bin/pulse.exe'
foreach ($src in @($launcherExe, $ffxExe, $ff13Exe)) {
    if (-not (Test-Path -LiteralPath $src)) { throw "binário ausente para a suíte: $src" }
}
New-Item -ItemType Directory -Force -Path (Join-Path $suiteDir 'ffx'), (Join-Path $suiteDir 'ff13') | Out-Null
Copy-Item -LiteralPath $launcherExe -Destination (Join-Path $suiteDir 'launcher.exe') -Force
Copy-Item -LiteralPath $ffxExe -Destination (Join-Path $suiteDir 'ffx/spira.exe') -Force
Copy-Item -LiteralPath $ff13Exe -Destination (Join-Path $suiteDir 'ff13/pulse.exe') -Force
Copy-Item -LiteralPath (Join-Path $root 'manifest.json') -Destination (Join-Path $suiteDir 'manifest.json') -Force
$rootAssets = Join-Path $root 'assets'
if (Test-Path -LiteralPath $rootAssets) {
    Copy-Item -LiteralPath $rootAssets -Destination (Join-Path $suiteDir 'assets') -Recurse -Force
}
Copy-Item -LiteralPath $versionFile -Destination (Join-Path $suiteDir 'VERSION') -Force

$versions = [ordered]@{
    release = $version
    launcher = Read-Trimmed (Join-Path $root 'apps/launcher/VERSION')
    ffx = Read-Trimmed (Join-Path $root 'apps/ffx/VERSION')
    ff13 = Read-Trimmed (Join-Path $root 'apps/ff13/VERSION')
}
$versions | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $suiteDir 'versions.json') -Encoding utf8

$suiteZip = Join-Path $releaseDir 'ff-resources-suite.zip'
if (Test-Path -LiteralPath $suiteZip) { Remove-Item -LiteralPath $suiteZip -Force }
Compress-Archive -Path (Join-Path $suiteDir '*') -DestinationPath $suiteZip -CompressionLevel Optimal
Write-Host "release: ff-resources-suite.zip"
$assets.Add($suiteZip)

# 4) SHA256SUMS de todos os zips publicados.
$sumsPath = Join-Path $releaseDir 'SHA256SUMS'
$lines = foreach ($zip in $assets) {
    $hash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $(Split-Path -Leaf $zip)"
}
$lines | Set-Content -LiteralPath $sumsPath -Encoding ascii
Write-Host "release: SHA256SUMS"
$assets.Add($sumsPath)

Write-Host "release: artefatos:"
$assets | ForEach-Object { Write-Host "  $_" }

if ($DryRun) {
    Write-Host "release: DRY-RUN — não publicando $tag"
    exit 0
}

# 5) Publica no repo do origin (gh usa o remote atual).
$notesFile = Join-Path $releaseDir 'notes.md'
$ghArgs = @('release', 'create', $tag) + $assets + @('--title', $version)
if (Test-Path -LiteralPath $notesFile) {
    $ghArgs += @('--notes-file', $notesFile)
} else {
    $ghArgs += '--generate-notes'
}
if ($Prerelease) { $ghArgs += '--prerelease' }
if ($Draft) { $ghArgs += '--draft' }

Write-Host "release: publicando $tag"
& gh @ghArgs
if ($LASTEXITCODE -ne 0) { throw "gh release create falhou" }
Write-Host "release: publicado $tag"

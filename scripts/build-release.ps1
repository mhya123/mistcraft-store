[CmdletBinding()]
param(
    [string]$Version
)

$ErrorActionPreference = 'Stop'

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$outputDir = Join-Path $repoRoot 'output'
$embedDist = Join-Path $repoRoot 'internal/web/dist'
$createdEmbedDist = $false
$tempRoot = Join-Path ([System.IO.Path]::GetTempPath()) ("mistcraft-release-{0}" -f [guid]::NewGuid().ToString('N'))

function Invoke-NativeCommand {
    param(
        [Parameter(Mandatory = $true)][string]$FilePath,
        [Parameter(Mandatory = $true)][string[]]$ArgumentList,
        [Parameter(Mandatory = $true)][string]$WorkingDirectory
    )

    Push-Location -LiteralPath $WorkingDirectory
    try {
        & $FilePath @ArgumentList
        if ($LASTEXITCODE -ne 0) {
            throw "命令失败（退出码 $LASTEXITCODE）：$FilePath $($ArgumentList -join ' ')"
        }
    }
    finally {
        Pop-Location
    }
}

function Get-CommandPath {
    param([Parameter(Mandatory = $true)][string]$Name)

    $command = Get-Command $Name -ErrorAction SilentlyContinue
    if ($null -eq $command) {
        throw "缺少必需工具：$Name"
    }
    return $command.Source
}

$oldEnvironment = @{}
foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED', 'VITE_FULLSTACK')) {
    $oldEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}

try {
    if ([string]::IsNullOrWhiteSpace($Version)) {
        $versionSource = Get-Content -LiteralPath (Join-Path $repoRoot 'internal/version/version.go') -Raw
        $versionMatch = [regex]::Match($versionSource, '(?m)^\s*var\s+Version\s*=\s*"(v[^"\r\n]+)"')
        if (-not $versionMatch.Success) {
            throw '无法从 internal/version/version.go 读取发布版本，请使用 -Version 显式指定。'
        }
        $Version = $versionMatch.Groups[1].Value
    }

    if ($Version -notmatch '^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z.-]+)?$') {
        throw "版本号格式无效：$Version（示例：v1.0.0）"
    }

    $go = Get-CommandPath 'go'
    $node = Get-CommandPath 'node'
    $corepack = Get-CommandPath 'corepack'
    $tar = Get-CommandPath 'tar'

    if ([Environment]::Is64BitOperatingSystem -ne $true) {
        throw '正式构建脚本要求在 Windows x64 上运行。'
    }
    if (-not (Test-Path -LiteralPath (Join-Path $repoRoot 'internal/web/dist'))) {
        $createdEmbedDist = $true
    }
    else {
        throw 'internal/web/dist 已存在；为避免覆盖现有文件，请先将其移出后再构建。'
    }

    New-Item -ItemType Directory -Path $tempRoot -Force | Out-Null
    $frontendOutput = Join-Path $tempRoot 'frontend'
    $adminDist = Join-Path $frontendOutput 'admin'
    $userDist = Join-Path $frontendOutput 'user'
    $embedAdmin = Join-Path $embedDist 'admin'
    $embedUser = Join-Path $embedDist 'user'
    $linuxPackage = Join-Path $tempRoot 'package-linux'
    $windowsPackage = Join-Path $tempRoot 'package-windows'
    $artifacts = Join-Path $tempRoot 'artifacts'

    foreach ($directory in @($adminDist, $userDist, $linuxPackage, $windowsPackage, $artifacts)) {
        New-Item -ItemType Directory -Path $directory -Force | Out-Null
    }

    $frontendDirs = @(
        (Join-Path $repoRoot 'frontend/admin'),
        (Join-Path $repoRoot 'frontend/user')
    )
    foreach ($frontendDir in $frontendDirs) {
        Push-Location -LiteralPath $frontendDir
        try {
            $pnpmVersion = (& $corepack pnpm --version | Out-String).Trim()
            if ($LASTEXITCODE -ne 0) {
                throw "无法在 $frontendDir 中读取 pnpm 版本。"
            }
            if ($pnpmVersion -ne '10.34.3') {
                throw "项目要求 pnpm 10.34.3，当前为 $pnpmVersion。"
            }
            Invoke-NativeCommand $corepack @('pnpm', 'install', '--frozen-lockfile') $frontendDir
            Invoke-NativeCommand $corepack @('pnpm', 'exec', 'vue-tsc', '-b') $frontendDir

            if ([System.IO.Path]::GetFileName($frontendDir) -eq 'admin') {
                $env:VITE_FULLSTACK = '1'
                Invoke-NativeCommand $corepack @('pnpm', 'exec', 'vite', 'build', '--outDir', $adminDist, '--emptyOutDir') $frontendDir
                Remove-Item Env:\VITE_FULLSTACK -ErrorAction SilentlyContinue
            }
            else {
                Invoke-NativeCommand $corepack @('pnpm', 'exec', 'vite', 'build', '--outDir', $userDist, '--emptyOutDir') $frontendDir
            }
        }
        finally {
            Pop-Location
            if ($null -ne $oldEnvironment['VITE_FULLSTACK']) {
                $env:VITE_FULLSTACK = $oldEnvironment['VITE_FULLSTACK']
            }
            else {
                Remove-Item Env:\VITE_FULLSTACK -ErrorAction SilentlyContinue
            }
        }
    }

    New-Item -ItemType Directory -Path $embedAdmin, $embedUser -Force | Out-Null
    Copy-Item -Path (Join-Path $adminDist '*') -Destination $embedAdmin -Recurse -Force
    Copy-Item -Path (Join-Path $userDist '*') -Destination $embedUser -Recurse -Force

    $versionValue = $Version
    $ldflags = "-s -w -X github.com/dujiao-next/internal/version.Version=$versionValue -X github.com/dujiao-next/internal/version.BuildType=release"
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'

    $linuxBinary = Join-Path $linuxPackage 'mistcraft'
    $env:GOOS = 'linux'
    Invoke-NativeCommand $go @('build', '-tags=release,fullstack', "-ldflags=$ldflags", '-o', $linuxBinary, './cmd/server') $repoRoot

    $windowsBinary = Join-Path $windowsPackage 'mistcraft.exe'
    $env:GOOS = 'windows'
    Invoke-NativeCommand $go @('build', '-tags=release,fullstack', "-ldflags=$ldflags", '-o', $windowsBinary, './cmd/server') $repoRoot

    foreach ($packageDir in @($linuxPackage, $windowsPackage)) {
        Copy-Item -LiteralPath (Join-Path $repoRoot 'config.yml.example') -Destination $packageDir
        Copy-Item -LiteralPath (Join-Path $repoRoot 'README.md') -Destination $packageDir
        $managerDir = Join-Path $packageDir 'scripts'
        New-Item -ItemType Directory -Path $managerDir -Force | Out-Null
        Copy-Item -LiteralPath (Join-Path $repoRoot 'scripts/dujiao-next-manager.sh') -Destination $managerDir
    }

    $linuxArchiveName = "MistCraft_${Version}_Linux_x86_64.tar.gz"
    $windowsArchiveName = "MistCraft_${Version}_Windows_x86_64.zip"
    $linuxArchive = Join-Path $artifacts $linuxArchiveName
    $windowsArchive = Join-Path $artifacts $windowsArchiveName

    $tarArguments = @(
        '-czf', $linuxArchive,
        '-C', $linuxPackage,
        'mistcraft', 'config.yml.example', 'README.md', 'scripts/dujiao-next-manager.sh'
    )
    Invoke-NativeCommand $tar $tarArguments $repoRoot

    $windowsPackageFiles = @(Get-ChildItem -LiteralPath $windowsPackage -Force | ForEach-Object { $_.FullName })
    Compress-Archive -Path $windowsPackageFiles -DestinationPath $windowsArchive -CompressionLevel Optimal

    $checksumsName = "MistCraft_$($Version.TrimStart('v'))_checksums.txt"
    $checksumLines = foreach ($archive in @($linuxArchive, $windowsArchive)) {
        $file = Get-Item -LiteralPath $archive
        $hash = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
        "$hash  $($file.Name)"
    }
    $checksumPath = Join-Path $artifacts $checksumsName
    [System.IO.File]::WriteAllLines($checksumPath, [string[]]$checksumLines, [System.Text.UTF8Encoding]::new($false))

    New-Item -ItemType Directory -Path $outputDir -Force | Out-Null
    Copy-Item -LiteralPath $linuxArchive, $windowsArchive, $checksumPath -Destination $outputDir -Force

    Write-Host "正式版构建完成：MistCraft $Version（Linux x64、Windows x64）"
    Write-Host "输出目录：$outputDir"
    Get-ChildItem -LiteralPath $outputDir -File | Where-Object { $_.Name -in @($linuxArchiveName, $windowsArchiveName, $checksumsName) } | Select-Object Name, Length
}
catch {
    Write-Error $_
    exit 1
}
finally {
    foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED', 'VITE_FULLSTACK')) {
        if ($null -ne $oldEnvironment[$name]) {
            [Environment]::SetEnvironmentVariable($name, $oldEnvironment[$name], 'Process')
        }
        else {
            Remove-Item "Env:\$name" -ErrorAction SilentlyContinue
        }
    }
    if ($createdEmbedDist -and (Test-Path -LiteralPath $embedDist)) {
        Remove-Item -LiteralPath $embedDist -Recurse -Force
    }
    if (Test-Path -LiteralPath $tempRoot) {
        Remove-Item -LiteralPath $tempRoot -Recurse -Force
    }
}

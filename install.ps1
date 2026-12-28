$ErrorActionPreference = 'Stop'
$bin = Join-Path $env:LOCALAPPDATA 'Programs\TFE'
$exe = Join-Path $bin 'tfe.exe'
New-Item -ItemType Directory -Force -Path $bin | Out-Null

Push-Location -LiteralPath $PSScriptRoot
try {
    $version = 'dev'
    if (Get-Command git -ErrorAction SilentlyContinue) {
        $tag = git describe --tags --always --dirty 2>$null
        if ($LASTEXITCODE -eq 0) { $version = $tag }
    }
    go build -trimpath -ldflags "-X main.version=$version" -o $exe .
    if ($LASTEXITCODE -ne 0) { throw 'TFE build failed' }
} finally {
    Pop-Location
}

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $bin) {
    $newPath = (@($userPath, $bin) | Where-Object { $_ }) -join ';'
    [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
}
if (($env:Path -split ';') -notcontains $bin) {
    $env:Path = "$bin;$env:Path"
}
Write-Host "Installed $exe. Run tfe in this PowerShell session or a new terminal."

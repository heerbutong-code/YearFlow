param(
    [string]$Wix,
    [switch]$Artwork
)

$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
$env:CGO_ENABLED = '0'
$env:GOARCH = 'amd64'
if ($Artwork) { $env:YEARFLOW_ART = '1' }

go test -count=1 ./...
if ($LASTEXITCODE) { throw 'Tests failed' }
go vet ./...
if ($LASTEXITCODE) { throw 'go vet failed' }
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64
if ($LASTEXITCODE) { throw 'Could not build Windows resources' }

New-Item -Path build -ItemType Directory -Force | Out-Null
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o build\YearFlow.exe .
if ($LASTEXITCODE) { throw 'Compilation failed' }

if ($Wix) {
    & (Join-Path $Wix 'candle.exe') -nologo -arch x64 -out build\Setup.wixobj installer\Setup.wxs
    if ($LASTEXITCODE) { throw 'WiX compilation failed' }
    & (Join-Path $Wix 'light.exe') -nologo -ext WixUIExtension -ext WixUtilExtension -cultures:en-us -out build\YearFlow-Setup-x64.msi build\Setup.wixobj
    if ($LASTEXITCODE) { throw 'WiX linking failed' }
}

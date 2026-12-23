param(
    [string]$Wix,
    [switch]$Artwork,
    [ValidatePattern('^[A-Fa-f0-9]{40}$')]
    [string]$SigningThumbprint,
    [switch]$AllowSelfSigned
)

$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
$env:CGO_ENABLED = '0'
$env:GOARCH = 'amd64'
if ($Artwork) { $env:YEARFLOW_ART = '1' }

if ($SigningThumbprint) {
    $certificate = Get-Item -LiteralPath "Cert:\CurrentUser\My\$SigningThumbprint"
    if (!$certificate.HasPrivateKey -or $certificate.NotAfter -le (Get-Date) -or $certificate.NotBefore -gt (Get-Date)) {
        throw 'A current code-signing certificate with a private key is required.'
    }
}

function Set-YearFlowSignature([string]$Path) {
    if (!$SigningThumbprint) { return }
    $null = Set-AuthenticodeSignature -LiteralPath $Path -Certificate $certificate -HashAlgorithm SHA256 -IncludeChain All
    $signature = Get-AuthenticodeSignature -LiteralPath $Path
    if ($signature.SignerCertificate.Thumbprint -ne $certificate.Thumbprint) {
        throw "Unexpected or missing signer for $Path"
    }
    if ($signature.Status -ne 'Valid') {
        # Only tolerate CERT_E_UNTRUSTEDROOT, which PowerShell can label UnknownError.
        $untrustedRoot = [ComponentModel.Win32Exception]::new([int]0x800B0109).Message
        if (!$AllowSelfSigned -or $certificate.Subject -ne $certificate.Issuer -or
            $signature.Status -notin @('NotTrusted', 'UnknownError') -or
            $signature.StatusMessage.Trim() -ne $untrustedRoot.Trim()) {
            throw $signature.StatusMessage
        }
        Write-Warning $signature.StatusMessage
    }
    Write-Host "$Path signed by $($certificate.Subject) [$($signature.Status)]"
}

go test -count=1 ./...
if ($LASTEXITCODE) { throw 'Tests failed' }
go vet ./...
if ($LASTEXITCODE) { throw 'go vet failed' }
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64
if ($LASTEXITCODE) { throw 'Could not build Windows resources' }

New-Item -Path build -ItemType Directory -Force | Out-Null
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o build\YearFlow.exe .
if ($LASTEXITCODE) { throw 'Compilation failed' }
Set-YearFlowSignature 'build\YearFlow.exe'

if ($Wix) {
    & (Join-Path $Wix 'candle.exe') -nologo -arch x64 -out build\Setup.wixobj installer\Setup.wxs
    if ($LASTEXITCODE) { throw 'WiX compilation failed' }
    & (Join-Path $Wix 'light.exe') -nologo -ext WixUIExtension -ext WixUtilExtension -cultures:en-us -out build\YearFlow-Setup-x64.msi build\Setup.wixobj
    if ($LASTEXITCODE) { throw 'WiX linking failed' }
    Set-YearFlowSignature 'build\YearFlow-Setup-x64.msi'
}

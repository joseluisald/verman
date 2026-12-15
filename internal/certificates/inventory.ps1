$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
$env:PSModulePath = Join-Path $PSHOME 'Modules'
$key = Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Verman\Certificates' -ErrorAction SilentlyContinue
$root = $key.DevelopmentCA
$certificates = @(foreach ($cert in (Get-ChildItem -LiteralPath 'Cert:\LocalMachine\My' | Sort-Object NotAfter -Descending)) {
    if ($cert.Thumbprint -eq $root -or !$cert.HasPrivateKey -or $cert.FriendlyName -notlike 'Verman Desenvolvimento: *') { continue }
    @{
        names = @($cert.DnsNameList | ForEach-Object { $_.Punycode } | Where-Object { $_ })
        thumbprint = $cert.Thumbprint
        expires = $cert.NotAfter.ToUniversalTime().ToString('o')
    }
})
$iisStatus = ''
$sites = @()
try {
    $library = Join-Path ([Environment]::SystemDirectory) 'inetsrv\Microsoft.Web.Administration.dll'
    if (!(Test-Path -LiteralPath $library)) { throw 'O console de gerenciamento do IIS está ausente.' }
    Add-Type -Path $library
    $manager = [Microsoft.Web.Administration.ServerManager]::new()
    try {
        $null = $manager.GetApplicationHostConfiguration().GetSection('system.applicationHost/sites')
        $sites = @(foreach ($site in $manager.Sites) { @{ id = $site.Id; name = $site.Name } })
    } finally { $manager.Dispose() }
} catch {
    $iisStatus = 'A lista de sites requer o console do IIS e permissão de leitura.'
}
$trusted = $false
if ($root -match '^[0-9a-fA-F]{40}$') { $trusted = Test-Path -LiteralPath "Cert:\LocalMachine\Root\$root" }
@{ certificates = $certificates; sites = $sites; iis_status = $iisStatus; trust_installed = $trusted } |
    ConvertTo-Json -Depth 4 -Compress

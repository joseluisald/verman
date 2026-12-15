$ErrorActionPreference = 'Stop'
$env:PSModulePath = Join-Path $PSHOME 'Modules'
$system = [Environment]::SystemDirectory
$env:PATH = "$system;$([Environment]::GetFolderPath('Windows'))"
$request = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($payload)) | ConvertFrom-Json
$registry = 'HKLM:\SOFTWARE\Verman\Certificates'
$certificateStore = 'Cert:\LocalMachine\My'

function Get-RootThumbprint {
    (Get-ItemProperty -LiteralPath $registry -ErrorAction SilentlyContinue).DevelopmentCA
}

function Get-VermanRoot {
    $previous = Get-RootThumbprint
    if ($previous -match '^[0-9a-fA-F]{40}$') {
        $existing = Get-Item -LiteralPath "$certificateStore\$previous" -ErrorAction SilentlyContinue
        if ($existing -and $existing.HasPrivateKey -and $existing.NotAfter -gt (Get-Date).AddDays(32)) { return $existing }
        if (Test-Path -LiteralPath "Cert:\LocalMachine\Root\$previous") {
            throw 'A autoridade antiga ainda está na lista de confiança. Remova a confiança antes de substituí-la.'
        }
    }
    $ca = New-SelfSignedCertificate -Type Custom -Subject 'CN=Verman Development CA' -CertStoreLocation $certificateStore -KeyAlgorithm RSA -KeyLength 3072 -KeyExportPolicy NonExportable -KeyUsage CertSign,CRLSign -HashAlgorithm SHA256 -NotAfter (Get-Date).AddYears(3) -TextExtension '2.5.29.19={critical}{text}ca=true&pathlength=0'
    if (!(Test-Path -LiteralPath $registry)) { $null = New-Item -Path $registry -Force }
    $null = New-ItemProperty -LiteralPath $registry -Name DevelopmentCA -Value $ca.Thumbprint -Force
    return $ca
}

function Set-LocalTrust($ca) {
    if (Test-Path -LiteralPath "Cert:\LocalMachine\Root\$($ca.Thumbprint)") { return }
    $trusted = [Security.Cryptography.X509Certificates.X509Store]::new('Root', 'LocalMachine')
    $public = [Security.Cryptography.X509Certificates.X509Certificate2]::new($ca.RawData)
    try {
        $trusted.Open('ReadWrite')
        $trusted.Add($public)
    } finally {
        $public.Dispose()
        $trusted.Dispose()
    }
}

function Get-LocalCertificate($hostName, $ca) {
    $friendlyName = "Verman Desenvolvimento: $hostName"
    $now = Get-Date
    $reuseUntil = $now.AddDays(14)
    $chain = [Security.Cryptography.X509Certificates.X509Chain]::new()
    try {
        $chain.ChainPolicy.RevocationMode = 'NoCheck'
        $chain.ChainPolicy.VerificationFlags = 'AllowUnknownCertificateAuthority'
        $null = $chain.ChainPolicy.ExtraStore.Add($ca)
        $candidates = Get-ChildItem -LiteralPath $certificateStore | Where-Object {
            $_.FriendlyName -eq $friendlyName -and $_.HasPrivateKey -and $_.Issuer -eq $ca.Subject -and
            $_.NotBefore -le $now -and $_.NotAfter -gt $reuseUntil -and $hostName -in $_.DnsNameList.Punycode
        } | Sort-Object NotAfter -Descending
        foreach ($cert in $candidates) {
            if ($chain.Build($cert) -and $chain.ChainElements[$chain.ChainElements.Count - 1].Certificate.Thumbprint -eq $ca.Thumbprint) { return $cert }
        }
    } finally { $chain.Dispose() }
    $expiry = $now.AddYears(1)
    if ($expiry -ge $ca.NotAfter) { $expiry = $ca.NotAfter.AddMinutes(-1) }
    $commonName = if ($hostName.Length -le 64) { $hostName } else { 'Verman Development TLS' }
    New-SelfSignedCertificate -Type Custom -Subject ('CN=' + $commonName) -DnsName $hostName -FriendlyName $friendlyName -Signer $ca -CertStoreLocation $certificateStore -KeyAlgorithm RSA -KeyLength 2048 -KeyUsage DigitalSignature,KeyEncipherment -KeyExportPolicy Exportable -HashAlgorithm SHA256 -NotAfter $expiry -TextExtension '2.5.29.37={text}1.3.6.1.5.5.7.3.1'
}

function Read-HostsFile($path) {
    $file = Get-Item -LiteralPath $path -Force
    if ($file.PSIsContainer -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $file.Length -gt 4MB) {
        throw 'O arquivo hosts tem tipo ou tamanho inesperado.'
    }
    return ,([IO.File]::ReadAllBytes($path))
}

function Get-HostsUpdate([byte[]]$previous, [string]$hostName) {
    $encoding = [Text.Encoding]::GetEncoding(28591)
    $offset = 0
    if ($previous.Length -ge 3 -and $previous[0] -eq 239 -and $previous[1] -eq 187 -and $previous[2] -eq 191) {
        $encoding = [Text.Encoding]::UTF8
        $offset = 3
    } elseif ($previous.Length -ge 2 -and $previous[0] -eq 255 -and $previous[1] -eq 254) {
        $encoding = [Text.Encoding]::Unicode
        $offset = 2
    } elseif ($previous.Length -ge 2 -and $previous[0] -eq 254 -and $previous[1] -eq 255) {
        $encoding = [Text.Encoding]::BigEndianUnicode
        $offset = 2
    }
    $content = $encoding.GetString($previous, $offset, $previous.Length - $offset)
    if ($content.Contains([string][char]0)) { throw 'O arquivo hosts contém dados inesperados.' }
    $found = $false
    foreach ($line in ($content -split '\r\n|\n|\r')) {
        $fields = (($line -split '#', 2)[0].Trim() -split '\s+')
        if ($fields.Count -lt 2) { continue }
        foreach ($alias in $fields[1..($fields.Count - 1)]) {
            if ($alias.TrimEnd('.') -ne $hostName) { continue }
            if ($fields[0] -ne '127.0.0.1') { throw "O arquivo hosts já aponta $hostName para $($fields[0]). Revise o mapeamento existente." }
            $found = $true
        }
    }
    if ($found) { return }
    $newline = [Environment]::NewLine
    $first = [regex]::Match($content, '\r\n|\n|\r')
    if ($first.Success) { $newline = $first.Value }
    $separator = ''
    if ($content.Length -gt 0 -and $content -notmatch '[\r\n]$') { $separator = $newline }
    $suffix = $encoding.GetBytes($separator + '127.0.0.1' + [char]9 + $hostName + ' # Verman HTTPS local' + $newline)
    return ,([byte[]]($previous + $suffix))
}

function Replace-HostsFile($path, [byte[]]$expected, [byte[]]$replacement) {
    $temp = Join-Path ([IO.Path]::GetDirectoryName($path)) ('.verman-hosts-' + [Guid]::NewGuid().ToString('N'))
    try {
        $stream = [IO.File]::Open($temp, 'CreateNew', 'Write', 'None')
        try {
            $stream.Write($replacement, 0, $replacement.Length)
            $stream.Flush($true)
        } finally { $stream.Dispose() }
        $current = Read-HostsFile $path
        if ([Convert]::ToBase64String($current) -cne [Convert]::ToBase64String($expected)) {
            throw 'O arquivo hosts mudou durante a operação. Tente novamente.'
        }
        [IO.File]::Replace($temp, $path, [NullString]::Value)
    } finally {
        if ([IO.File]::Exists($temp)) { [IO.File]::Delete($temp) }
    }
}

function Get-LocalBinding($manager, $site, $hostName) {
    $matches = @(foreach ($item in $manager.Sites) {
        foreach ($binding in $item.Bindings) {
            if ($binding.Protocol -ne 'https' -or $binding.Host -ne $hostName -or $binding.EndPoint.Port -ne 443) { continue }
            if ($item.Id -ne $site.Id) { throw 'Esse hostname HTTPS já está vinculado a outro site do IIS.' }
            $binding
        }
    })
    if ($matches.Count -gt 1) { throw 'Há mais de um binding HTTPS para o hostname. Revise os bindings no IIS.' }
    if ($matches.Count -eq 1) {
        $binding = $matches[0]
        if (([int]$binding.SslFlags -band 3) -ne 1) { throw 'O binding existente precisa usar SNI e um certificado do repositório do Windows.' }
        if ($binding.EndPoint.Address.ToString() -notin @('0.0.0.0', '127.0.0.1')) {
            throw 'O binding existente não aceita conexões em 127.0.0.1. Revise o endereço no IIS.'
        }
        if ($binding.EndPoint.Address.ToString() -eq '0.0.0.0' -and $binding.CertificateHash) {
            $thumb = [BitConverter]::ToString($binding.CertificateHash).Replace('-', '')
            $store = $binding.CertificateStoreName
            $current = $null
            if ($store -in @('My', 'WebHosting')) {
                $current = Get-Item -LiteralPath "Cert:\LocalMachine\$store\$thumb" -ErrorAction SilentlyContinue
            }
            if (!$current -or ($current.FriendlyName -notlike 'Verman Desenvolvimento: *' -and $current.Issuer -notlike 'CN=mkcert*')) {
                throw 'O binding atende a todos os endereços e usa outro certificado. Use um binding dedicado a 127.0.0.1 no site de desenvolvimento.'
            }
        }
        return $binding
    }
}

function Set-LocalHTTPS {
    $hostName = $request.host
    if (!$request.site_id) {
        $ca = Get-VermanRoot
        $null = Get-LocalCertificate $hostName $ca
        Set-LocalTrust $ca
        return
    }
    Add-Type -Path (Join-Path $system 'inetsrv\Microsoft.Web.Administration.dll')
    $manager = [Microsoft.Web.Administration.ServerManager]::new()
    try {
        $null = $manager.GetApplicationHostConfiguration().GetSection('system.applicationHost/sites')
        $site = $manager.Sites | Where-Object { $_.Id -eq $request.site_id }
        if (!$site) { throw 'O site escolhido não foi encontrado no IIS.' }
        $binding = Get-LocalBinding $manager $site $hostName
        $hostsPath = Join-Path $system 'drivers\etc\hosts'
        $previous = Read-HostsFile $hostsPath
        $updated = Get-HostsUpdate $previous $hostName
        $ca = Get-VermanRoot
        $cert = Get-LocalCertificate $hostName $ca
        Set-LocalTrust $ca
        if ($updated) { Replace-HostsFile $hostsPath $previous $updated }
        try {
            if (!$binding) {
                $null = $site.Bindings.Add("127.0.0.1:443:$hostName", $cert.GetCertHash(), 'My', [Microsoft.Web.Administration.SslFlags]::Sni)
                $manager.CommitChanges()
            } elseif (!$binding.CertificateHash -or [BitConverter]::ToString($binding.CertificateHash).Replace('-', '') -ne $cert.Thumbprint -or $binding.CertificateStoreName -ne 'My') {
                $binding.CertificateHash = $cert.GetCertHash()
                $binding.CertificateStoreName = 'My'
                $manager.CommitChanges()
            }
        } catch {
            $failure = $_.Exception.Message
            if ($updated) {
                try { Replace-HostsFile $hostsPath $updated $previous }
                catch { throw "O IIS retornou: $failure. Confira o arquivo hosts: $($_.Exception.Message)" }
            }
            throw "A vinculação no IIS falhou: $failure. O certificado pode ser reaproveitado na próxima tentativa."
        }
    } finally { $manager.Dispose() }
}

$mutex = [Threading.Mutex]::new($false, 'Global\VermanCertificates')
$locked = $false
try {
    try { $locked = $mutex.WaitOne(1000) } catch [Threading.AbandonedMutexException] { $locked = $true }
    if (!$locked) { throw 'Outra operação de certificados está em andamento.' }
    switch ($request.action) {
        'local' { Set-LocalHTTPS }
        'untrust' {
            $thumb = Get-RootThumbprint
            if ($thumb -match '^[0-9a-fA-F]{40}$' -and (Test-Path -LiteralPath "Cert:\LocalMachine\Root\$thumb")) {
                Remove-Item -LiteralPath "Cert:\LocalMachine\Root\$thumb"
            }
        }
        'export' {
            $cert = Get-Item -LiteralPath "$certificateStore\$($request.thumbprint)"
            if ($cert.FriendlyName -notlike 'Verman Desenvolvimento: *' -or !$cert.HasPrivateKey) { throw 'Escolha um certificado local emitido pelo Verman.' }
            $password = Read-Host 'Senha para proteger o PFX (mínimo 12 caracteres)' -AsSecureString
            try {
                if ($password.Length -lt 12) { throw 'Escolha uma senha com pelo menos 12 caracteres.' }
                $null = Export-PfxCertificate -Cert $cert -FilePath $request.file -Password $password -NoClobber -CryptoAlgorithmOption AES256_SHA256
            } finally { $password.Dispose() }
        }
        default { throw 'Operação de certificado desconhecida.' }
    }
    exit 0
} catch {
    [Console]::Error.WriteLine($_.Exception.Message)
    $null = Read-Host 'Pressione Enter para voltar ao Verman'
    exit 1
} finally {
    if ($locked) { $mutex.ReleaseMutex() }
    $mutex.Dispose()
}

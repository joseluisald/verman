$ErrorActionPreference = 'Stop'
$request = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String([Console]::In.ReadToEnd())) | ConvertFrom-Json
$rsa = [Security.Cryptography.RSA]::Create(2048)
try {
    $commonName = if ($request.host.Length -le 64) { $request.host } else { 'Verman Development TLS' }
    $hash = [Security.Cryptography.HashAlgorithmName]::SHA256
    $padding = [Security.Cryptography.RSASignaturePadding]::Pkcs1
    $certRequest = [Security.Cryptography.X509Certificates.CertificateRequest]::new("CN=$commonName", $rsa, $hash, $padding)
    $san = [Security.Cryptography.X509Certificates.SubjectAlternativeNameBuilder]::new()
    $san.AddDnsName($request.host)
    $certRequest.CertificateExtensions.Add($san.Build())
    $certRequest.CertificateExtensions.Add([Security.Cryptography.X509Certificates.X509BasicConstraintsExtension]::new($false, $false, 0, $true))
    $keyUsage = [Security.Cryptography.X509Certificates.X509KeyUsageFlags]'DigitalSignature, KeyEncipherment'
    $certRequest.CertificateExtensions.Add([Security.Cryptography.X509Certificates.X509KeyUsageExtension]::new($keyUsage, $true))
    $oids = [Security.Cryptography.OidCollection]::new()
    $null = $oids.Add([Security.Cryptography.Oid]::new('1.3.6.1.5.5.7.3.1'))
    $certRequest.CertificateExtensions.Add([Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]::new($oids, $false))
    $now = [DateTimeOffset]::UtcNow
    $certificate = $certRequest.CreateSelfSigned($now.AddMinutes(-5), $now.AddDays(365))
    try {
        [Console]::Write([Convert]::ToBase64String($certificate.Export('Pfx', $request.password)))
    } finally { $certificate.Dispose() }
} finally { $rsa.Dispose() }

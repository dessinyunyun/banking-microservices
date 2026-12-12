# Existing "Banking Server Startup" scheduled task runs this after Windows login.
$ErrorActionPreference = 'Stop'
$baseDir = 'C:\banking-server'
$logFile = Join-Path $baseDir 'startup.log'
function Write-BankingLog([string]$Message) {
    Add-Content -LiteralPath $logFile -Value "$(Get-Date -Format s) $Message"
}
try {
    $ready = $false
    for ($attempt = 1; $attempt -le 30; $attempt++) {
        $null = wsl.exe -d Ubuntu -u root -- sh -c "docker info >/dev/null 2>&1"
        if ($LASTEXITCODE -eq 0) { $ready = $true; break }
        if ($attempt -in 1,10,20) { wsl.exe -d Ubuntu -u root -- service docker start }
        Start-Sleep -Seconds 3
    }
    if (-not $ready) { throw 'Docker unavailable after startup retries' }
    $address = (wsl.exe -d Ubuntu -u root -- ip -4 -o addr show dev eth0) -replace "\x00",''
    if ($address -notmatch 'inet\s+([\d.]+)/') { throw 'No WSL IPv4 address' }
    $wslAddress = $Matches[1]
    Set-Content -LiteralPath (Join-Path $baseDir 'wsl-ip.txt') -Value $wslAddress
    Write-BankingLog "Docker ready. SSH forwards discover WSL $wslAddress on each connection."
    # No Windows portproxy or inbound rule is required. Docker's restart policy
    # restores existing services even if Wi-Fi has not yet acquired a lease.
    wsl.exe -d Ubuntu -u root -- bash /opt/banking/source/infrastructure/server/start-runner.sh
    if ($LASTEXITCODE -ne 0) { Write-BankingLog 'Runner startup failed. Check the WSL runner log.' }
    for ($attempt = 1; $attempt -le 20; $attempt++) {
        $currentIP = Get-NetIPAddress -AddressFamily IPv4 -AddressState Preferred |
            Where-Object { $_.InterfaceAlias -like 'Wi-Fi*' -and $_.IPAddress -notlike '169.254.*' } |
            Select-Object -First 1 -ExpandProperty IPAddress
        if ($currentIP) {
            Set-Content -LiteralPath (Join-Path $baseDir 'server-ip.txt') -Value $currentIP
            break
        }
        Start-Sleep -Seconds 3
    }
    if (-not $currentIP) { Write-BankingLog 'No Wi-Fi lease yet. Retry banking-server.local once Wi-Fi is connected.' }
    $status = wsl.exe -d Ubuntu -u root -- docker ps --format "{{.Names}}={{.Status}}"
    Write-BankingLog "Container status $($status -join ', ')"
} catch {
    Write-BankingLog "Startup error $($_.Exception.Message)"
    throw
}

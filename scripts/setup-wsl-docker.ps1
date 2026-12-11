# Jalankan dari PowerShell biasa; script akan meminta elevasi (UAC) sendiri.
# Memasang WSL2 + Ubuntu + Docker Engine (tanpa Docker Desktop), lalu membuka
# Docker API hanya di loopback 127.0.0.1:2375. Aman dijalankan dua kali; kalau
# baru mengaktifkan fitur WSL, Windows perlu restart dulu, lalu jalankan lagi.

$ErrorActionPreference = 'Stop'

$principal = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Host "Meminta izin Administrator (UAC) ..."
    Start-Process powershell.exe -Verb RunAs -ArgumentList @(
        '-NoProfile', '-ExecutionPolicy', 'Bypass', '-NoExit', '-File', $PSCommandPath
    )
    exit 0
}

$rebootNeeded = $false
foreach ($feature in 'Microsoft-Windows-Subsystem-Linux', 'VirtualMachinePlatform') {
    $state = (Get-WindowsOptionalFeature -Online -FeatureName $feature).State
    if ($state -ne 'Enabled') {
        Write-Host "Mengaktifkan $feature ..."
        Enable-WindowsOptionalFeature -Online -FeatureName $feature -All -NoRestart | Out-Null
        $rebootNeeded = $true
    }
}

if ($rebootNeeded) {
    Write-Host ""
    Write-Host "Fitur WSL2 baru diaktifkan. RESTART Windows dulu, lalu jalankan script ini lagi." -ForegroundColor Yellow
    exit 0
}

Write-Host "Memastikan WSL2 dan Ubuntu tersedia ..."
wsl --set-default-version 2 | Out-Null
wsl --update | Out-Null
if (-not ((wsl -l -q) -match '^Ubuntu')) {
    wsl --install -d Ubuntu --no-launch
}

Write-Host "Memasang Docker Engine di Ubuntu ..."
$installScript = @'
set -e
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y docker.io docker-compose-v2
printf '[boot]\nsystemd=true\n' > /etc/wsl.conf
mkdir -p /etc/systemd/system/docker.service.d
cat > /etc/systemd/system/docker.service.d/override.conf <<CONF
[Service]
ExecStart=
ExecStart=/usr/bin/dockerd -H unix:///var/run/docker.sock -H tcp://127.0.0.1:2375
CONF
systemctl daemon-reload
systemctl enable docker
'@
$installScript | wsl -d Ubuntu -u root -- bash -s

Write-Host "Menyalakan ulang WSL dan daemon Docker ..."
wsl --shutdown
wsl -d Ubuntu -u root -- systemctl enable --now docker | Out-Null

Write-Host "Menguji Docker API di http://localhost:2375/_ping ..."
$ok = $false
foreach ($attempt in 1..10) {
    try {
        $ping = Invoke-RestMethod -Uri 'http://localhost:2375/_ping' -TimeoutSec 5
        if ($ping -eq 'OK') { $ok = $true; break }
    } catch {
        Start-Sleep -Seconds 2
    }
}

if (-not $ok) {
    Write-Host "Docker API belum merespons. Coba restart Windows, lalu jalankan script ini lagi." -ForegroundColor Yellow
    Write-Host "Cek juga: wsl --update, lalu 'wsl -d Ubuntu -u root -- systemctl status docker'." -ForegroundColor Yellow
    exit 1
}

Write-Host ""
Write-Host "Selesai. Docker Engine lokal aktif." -ForegroundColor Green
Write-Host "Pastikan D:\rakenlabs\.env berisi: DOCKER_HOST=tcp://localhost:2375" -ForegroundColor Green
Write-Host "Jalankan Postgres/Redis dengan:" -ForegroundColor Green
Write-Host '  wsl -d Ubuntu -u root -- bash -c "cd /mnt/d/rakenlabs && docker compose up -d postgres redis"' -ForegroundColor Green

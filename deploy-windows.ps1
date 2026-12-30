param(
    [string]$PublicHost = ""
)

$ErrorActionPreference = "Stop"

Write-Host "=== 1. Checking Docker Desktop ===" -ForegroundColor Cyan
docker info > $null 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Error "Docker is not running. Please start Docker Desktop first."
    exit 1
}

if ([string]::IsNullOrWhiteSpace($PublicHost)) {
    $detected = (Get-NetIPAddress -AddressFamily IPv4 |
        Where-Object { $_.IPAddress -notlike "127.*" -and $_.IPAddress -notlike "169.254.*" -and $_.InterfaceAlias -notlike "*vEthernet*" -and $_.InterfaceAlias -notlike "*WSL*" } |
        Select-Object -First 1 -ExpandProperty IPAddress)
    if ($detected) {
        $PublicHost = $detected
    } else {
        $PublicHost = "127.0.0.1"
    }
}
Write-Host "Detected PUBLIC_HOST: $PublicHost" -ForegroundColor Green

Write-Host "=== 2. Building VPN base images ===" -ForegroundColor Cyan
docker build -t vpn-manage/openvpn:latest ./vpn-images/openvpn
docker build -t vpn-manage/wireguard:latest ./vpn-images/wireguard
docker build -t vpn-manage/openconnect:latest ./vpn-images/openconnect

Write-Host "=== 3. Starting server, gateway, and web admin ===" -ForegroundColor Cyan
$env:PUBLIC_HOST = $PublicHost
docker compose up -d --build

Write-Host ""
Write-Host "Deployment complete!" -ForegroundColor Green
Write-Host "Web Admin : http://${PublicHost}:5173 (default: admin / Admin@123456)" -ForegroundColor Yellow
Write-Host "API URL   : http://${PublicHost}:8080" -ForegroundColor Yellow
Write-Host "Gateway   : ${PublicHost}:10800" -ForegroundColor Yellow

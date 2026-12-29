# Download latest release from GitHub (fallback to CNB when GitHub is slow/unavailable)
if($PSVersionTable.PSVersion.Major -lt 5){
    Write-Host "Require PS >= 5,your PSVersion:"$PSVersionTable.PSVersion.Major -BackgroundColor DarkGreen -ForegroundColor White
    exit
}

$clientrepo = "musicclub1563/frp-panel"
$version = "latest"
$source = "github"
$installArgs = @()
for ($i = 0; $i -lt $args.Count; $i++) {
    switch ($args[$i]) {
        { $_ -in @("-Source", "--source") } {
            if ($i + 1 -ge $args.Count -or ($args[$i + 1] -ne "github" -and $args[$i + 1] -ne "cnb")) {
                Write-Host "Error: -Source must be github or cnb." -BackgroundColor DarkRed
                exit 1
            }
            $source = $args[$i + 1]
            $i++
        }
        { $_ -in @("-Version", "--version") } {
            if ($i + 1 -ge $args.Count) {
                Write-Host "Error: -Version requires a value." -BackgroundColor DarkRed
                exit 1
            }
            $version = $args[$i + 1]
            $i++
        }
        default { $installArgs += $args[$i] }
    }
}

$arch = $env:PROCESSOR_ARCHITECTURE
if ($arch -eq "ARM64") {
    $file = "frp-panel-windows-arm64.exe"
} else {
    $file = "frp-panel-windows-amd64.exe"
}

function Get-GitHubURL {
    if ($version -eq "latest") {
        return "https://github.com/$clientrepo/releases/latest/download/$file"
    }
    return "https://github.com/$clientrepo/releases/download/$version/$file"
}

function Get-CNBURL {
    return "https://cnb.cool/musicclub1563/frp-panel/-/releases/download/$version/$file"
}

function Save-ReleaseFile {
    param([string]$Url, [string]$OutFile)
    if (Test-Path $OutFile) { Remove-Item $OutFile -Force }
    Invoke-WebRequest -Uri $Url -OutFile $OutFile -UseBasicParsing -TimeoutSec 90 -ErrorAction Stop
}

#重复运行自动更新
if (Test-Path "C:\frpp\frpp.exe") {
    Write-Host "frp panel client already exists, delete and reinstall" -BackgroundColor DarkGreen -ForegroundColor White
    C:/frpp/frpp.exe stop
    C:/frpp/frpp.exe uninstall
    Start-Sleep -Seconds 3
    Remove-Item "C:\frpp\frpp.exe" -Recurse
}

#TLS/SSL
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$ProgressPreference = 'SilentlyContinue'

$githubUrl = Get-GitHubURL
$cnbUrl = Get-CNBURL
if ($source -eq "cnb") {
    Write-Host "Download from CNB: $cnbUrl" -BackgroundColor DarkGreen -ForegroundColor White
    Save-ReleaseFile -Url $cnbUrl -OutFile "C:\frpp.exe"
} else {
    Write-Host "Download from GitHub: $githubUrl" -BackgroundColor DarkGreen -ForegroundColor White
    try {
        Save-ReleaseFile -Url $githubUrl -OutFile "C:\frpp.exe"
    } catch {
        Write-Host "GitHub download failed or slow, falling back to CNB: $cnbUrl" -BackgroundColor DarkYellow -ForegroundColor White
        Save-ReleaseFile -Url $cnbUrl -OutFile "C:\frpp.exe"
    }
}
New-Item -Path "C:\frpp" -ItemType Directory -ErrorAction SilentlyContinue
Move-Item -Path "C:\frpp.exe" -Destination "C:\frpp\frpp.exe" -Force
C:\frpp\frpp.exe install @installArgs
C:\frpp\frpp.exe start
Write-Host "Enjoy It!" -BackgroundColor DarkGreen -ForegroundColor Red

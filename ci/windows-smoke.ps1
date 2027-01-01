# SPDX-License-Identifier: GPL-3.0-only
# Copyright (C) 2026 Festive contributors
$ErrorActionPreference = 'Stop'
function Assert-True([bool]$condition,[string]$description) {
    if (-not $condition) { throw $description }
}
function Run-Festive {
    $result = & $script:exe @args
    if ($LASTEXITCODE -ne 0) { throw "Festive failed ($LASTEXITCODE): $args" }
    return $result
}
$originalAppData = $env:APPDATA
$originalFestive = $env:FESTIVE_HOME
$root = Join-Path $env:RUNNER_TEMP ('festive-smoke-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $root | Out-Null
$bin = Join-Path $root 'bin'
New-Item -ItemType Directory -Force $bin | Out-Null
$script:exe = Join-Path $bin 'festive.exe'
$bg = Join-Path $bin 'festive-background.exe'
& go build -buildvcs=false -trimpath -o $exe .
if ($LASTEXITCODE -ne 0) { throw 'Console build failed' }
& go build -buildvcs=false -trimpath -ldflags '-H=windowsgui' -o $bg .
if ($LASTEXITCODE -ne 0) { throw 'Background build failed' }
$env:APPDATA = Join-Path $root 'profile'
Remove-Item Env:FESTIVE_HOME -ErrorAction SilentlyContinue
$proc = $null
try {
    $version = (Run-Festive version | Out-String).Trim()
    Assert-True ($version -eq '0.1.4') 'Unexpected version'
    $packs = (Run-Festive packs | Out-String)
    Assert-True ($packs -match 'christian-western\s+\[off\]') 'Packs not initially opt-in'
    Run-Festive enable christian-western civic-us | Write-Output
    $christmas = (Run-Festive preview '2027-12-25' | Out-String)
    Assert-True ($christmas -match 'Christmas') 'Christmas preview missing'
    Run-Festive disable christian-western civic-us | Write-Output
    $today = Get-Date
    $day = $today.ToString('yyyy-MM-dd')
    $yesterday = $today.AddDays(-1).ToString('yyyy-MM-dd')
    $tooOld = $today.AddDays(-8).ToString('yyyy-MM-dd')
    $tomorrow = $today.AddDays(1).ToString('yyyy-MM-dd')
    Assert-True ((Run-Festive catch-up | Out-String) -match '7 days') 'Unexpected catch-up default'
    $packFile = Join-Path $root 'smoke.json'
    @{
      id='windows-ci'; name='Windows CI'; rules=@(@{
        id='today'; kind='date'; date=$day
        title='Festive Windows test'; message='Automatic greeting check'
      },@{
        id='yesterday'; kind='date'; date=$yesterday
        title='Belated test'; message='Missed holiday check'
      },@{
        id='old'; kind='date'; date=$tooOld
        title='Old test'; message='Outside catch-up window'
      },@{
        id='future'; kind='date'; date=$tomorrow
        title='Future test'; message='Not yet'
      })
    } | ConvertTo-Json -Depth 5 | Set-Content -Encoding ascii $packFile
    Run-Festive import $packFile | Write-Output
    Run-Festive enable windows-ci | Write-Output
    $preview = (Run-Festive preview $day | Out-String)
    Assert-True ($preview -match 'Automatic greeting check') 'Custom date pack missing'

    Run-Festive install | Write-Output
    $link = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Startup\Festive.lnk'
    Assert-True (Test-Path -LiteralPath $link) 'Startup shortcut missing'
    $shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut($link)
    Assert-True ($shortcut.TargetPath -eq $bg) 'Incorrect startup executable'
    Assert-True ($shortcut.Arguments -eq 'autostart') 'Incorrect startup arguments'
    Assert-True ($shortcut.WorkingDirectory -eq $bin) 'Incorrect startup working directory'
    $status = (Run-Festive status | Out-String)
    Assert-True ($status -match 'Startup installed: true') 'Startup status missing'
    Write-Host 'Verified actual per-user Windows startup shortcut in isolated APPDATA.'

    # Launch the GUI-subsystem executable with exactly the generated shortcut's
    # target/arguments. This tests its background entry point, not real login.
    $proc = Start-Process -FilePath $shortcut.TargetPath -ArgumentList $shortcut.Arguments -WorkingDirectory $shortcut.WorkingDirectory -PassThru
    $marker = Join-Path $env:APPDATA "Festive\sent\$day\windows-ci\today"
    # The marker is claimed before delivering, and removed on a reported failure.
    # Allow the 12-second notification command to finish (30s outer timeout).
    Start-Sleep -Seconds 50
    Assert-True (-not $proc.HasExited) 'Background checker exited unexpectedly'
    Assert-True (Test-Path -LiteralPath $marker) 'Background greeting not acknowledged by native command'
    $lateMarker = Join-Path $env:APPDATA "Festive\sent\$yesterday\windows-ci\yesterday"
    Assert-True (Test-Path -LiteralPath $lateMarker) 'Belated background greeting missing original-date marker'
    Assert-True (-not (Test-Path -LiteralPath (Join-Path $env:APPDATA "Festive\sent\$tooOld\windows-ci\old"))) 'Out-of-window greeting delivered'
    Assert-True (-not (Test-Path -LiteralPath (Join-Path $env:APPDATA "Festive\sent\$tomorrow\windows-ci\future"))) 'Future greeting delivered'
    $lateBefore = (Get-Item -LiteralPath $lateMarker).LastWriteTimeUtc
    $before = (Get-Item -LiteralPath $marker).LastWriteTimeUtc
    Run-Festive check | Write-Output
    Assert-True ((Get-Item -LiteralPath $marker).LastWriteTimeUtc -eq $before) 'Repeated check changed the delivery marker'
    Assert-True ((Get-Item -LiteralPath $lateMarker).LastWriteTimeUtc -eq $lateBefore) 'Repeated check changed the original-date belated marker'
    Write-Host 'Windows background command returned; on-time and belated duplicate markers remained unchanged.'
    Write-Host 'A hosted runner cannot verify that a desktop user actually saw the notification.'
    Run-Festive uninstall | Write-Output
    Assert-True (-not (Test-Path -LiteralPath $link)) 'Shortcut still present after uninstall'
} finally {
    if ($null -ne $proc -and -not $proc.HasExited) { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue }
    $env:APPDATA = $originalAppData
    if ($null -eq $originalFestive) { Remove-Item Env:FESTIVE_HOME -ErrorAction SilentlyContinue } else { $env:FESTIVE_HOME = $originalFestive }
    Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue
}

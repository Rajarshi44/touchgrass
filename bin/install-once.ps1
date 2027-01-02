# Installs touchgrass as $exe for bin\touchgrass.cmd. An AI tool can start that several times at once: one
# installs, the others wait for it.
param([string]$exe, [string]$log)

# Only Windows' own modules: looking through every module on the computer can take PowerShell minutes.
$env:PSModulePath = "$PSHOME\Modules"

if (-not $log) {
    # AI tools stop waiting after a while (Claude Code after 30 seconds) and stop what they started. A
    # program whose parent has already ended is not stopped with it, so the install goes on and the next
    # start finds the program.
    $log = Join-Path ([IO.Path]::GetTempPath()) ('touchgrass-install-' + [Guid]::NewGuid().ToString('N') + '.log')
    Start-Process cmd -WindowStyle Hidden -WorkingDirectory ([IO.Path]::GetTempPath()) `
        "/c start `"`" /b powershell -NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`" `"$exe`" `"$log`""
    for ($i = 0; $i -lt 3000 -and -not (Test-Path -LiteralPath "$log.done"); $i++) { Start-Sleep -Milliseconds 200 }
    if (Test-Path -LiteralPath $log) { Get-Content -LiteralPath $log }
    Remove-Item -LiteralPath $log, "$log.done" -ErrorAction SilentlyContinue
    return
}

$mutex = New-Object Threading.Mutex($false, 'Local\touchgrass-install')
try { [void]$mutex.WaitOne(600000) } catch [Threading.AbandonedMutexException] {}
try {
    if (-not (Test-Path -LiteralPath $exe)) {
        & (Join-Path $PSScriptRoot '..\install.ps1') *>&1 | ForEach-Object { "$_" } | Out-File -LiteralPath $log -Encoding utf8
        # Make the data folder now, while nobody else is starting.
        $null | & $exe mcp | Out-Null
    }
}
catch { "$_" | Out-File -LiteralPath $log -Encoding utf8 -Append }
finally { $mutex.ReleaseMutex(); New-Item -ItemType File -Path "$log.done" | Out-Null }

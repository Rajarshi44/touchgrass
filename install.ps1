# Installs touchgrass on Windows. In PowerShell:
#   irm https://raw.githubusercontent.com/Rajarshi44/touchgrass/main/install.ps1 | iex
#
# It downloads the newest release from GitHub, compares its SHA-256 with the published one, puts one
# file into %LOCALAPPDATA%\Programs\touchgrass and adds that folder to your own PATH. It needs no
# administrator. To remove touchgrass, delete that folder.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar makes Windows PowerShell download very slowly
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $base = if ($env:TOUCHGRASS_RELEASE) { $env:TOUCHGRASS_RELEASE } else { 'https://github.com/Rajarshi44/touchgrass/releases/latest/download' }
    $bin = if ($env:TOUCHGRASS_BIN) { $env:TOUCHGRASS_BIN } else { Join-Path $env:LOCALAPPDATA 'Programs\touchgrass' }
    $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    # Some AI tools start programs with only a few variables set.
    if (-not $cpu) { $cpu = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment').PROCESSOR_ARCHITECTURE }
    $arch = switch ($cpu) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } default { throw "touchgrass was not installed: there is no build for $cpu" } }

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ('touchgrass-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        try { Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile "$tmp\checksums.txt" }
        catch { throw "touchgrass was not installed: could not reach the releases on GitHub. $($_.Exception.Message)" }
        $line = Get-Content "$tmp\checksums.txt" | Where-Object { $_ -match "_windows_$arch\.zip$" } | Select-Object -First 1
        if (-not $line) { throw "touchgrass was not installed: the newest release has no build for Windows $arch" }
        $want, $file = $line -split '\s+\*?', 2

        Write-Host "Downloading $file"
        Invoke-WebRequest -UseBasicParsing "$base/$file" -OutFile "$tmp\$file"
        $sha = [Security.Cryptography.SHA256]::Create()
        $stream = [IO.File]::OpenRead("$tmp\$file")
        try { $got = [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '') } finally { $stream.Dispose() }
        if ($got -ne $want) { throw 'touchgrass was not installed: the download does not match its published checksum. Do not use it; try again later' }

        Expand-Archive "$tmp\$file" -DestinationPath "$tmp\out" -Force
        New-Item -ItemType Directory -Force -Path $bin | Out-Null
        # Copied beside the old one and then renamed, so that nobody can start half a program.
        $new = "$bin\touchgrass-$PID.new"
        Copy-Item "$tmp\out\touchgrass.exe" $new -Force
        try { Move-Item $new "$bin\touchgrass.exe" -Force }
        catch { Remove-Item $new -Force -ErrorAction SilentlyContinue; throw 'touchgrass was not installed: the old version is still running. Close it and run this again' }
    }
    finally { Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue }

    if (-not $env:TOUCHGRASS_NO_PATH) {
        # Read unexpanded and written back as the same kind of value, so that entries such as %NVM_HOME% stay as they are.
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        try {
            $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
            $kind = if ($key.GetValueNames() -contains 'Path') { $key.GetValueKind('Path') } else { 'ExpandString' }
            $have = ($path -split ';') | ForEach-Object { [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') }
            if ($have -notcontains $bin.TrimEnd('\')) {
                $key.SetValue('Path', ((@($path.TrimEnd(';'), $bin) | Where-Object { $_ }) -join ';'), $kind)
                # Setting any variable this way tells the running programs that the environment changed.
                [Environment]::SetEnvironmentVariable('TOUCHGRASS_INSTALLED', $null, 'User')
            }
        }
        finally { $key.Dispose() }
    }
    if (($env:Path -split ';') -notcontains $bin) { $env:Path += ";$bin" }
    Write-Host "Installed: $bin\touchgrass.exe"
    Write-Host 'Start it with: touchgrass'
}

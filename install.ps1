# Install llmw on Windows with one line in PowerShell:
#
#   irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex
#
# It downloads the right build from GitHub Releases, checks it against SHA256SUMS,
# puts it in %LOCALAPPDATA%\Programs\llmw (no administrator rights), and adds that
# folder to your user PATH. Run it again to update.
#
# Settings (environment variables, set before running):
#   $env:LLMW_VERSION = 'v0.1.0-beta.1'   install this release (default: the newest, betas included)
#   $env:LLMW_INSTALL_DIR = 'C:\tools'    install here

function Install-Llmw {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'   # the progress bar makes Invoke-WebRequest very slow in Windows PowerShell 5.1
    # Windows PowerShell 5.1 may default to TLS 1.0, which GitHub refuses.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = 'jeongmisnu/llmw'
    $version = $env:LLMW_VERSION
    $dir = $env:LLMW_INSTALL_DIR
    if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'Programs\llmw' }

    # The real CPU, also when this PowerShell runs as x64 under emulation on an ARM PC.
    $cpu = $env:PROCESSOR_ARCHITEW6432
    if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
    switch ($cpu) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw "llmw install: no Windows build for CPU '$cpu'; see https://github.com/$repo#install" }
    }

    if (-not $version) {
        # The newest release, pre-releases included (only betas exist so far).
        $releases = Invoke-RestMethod -UseBasicParsing "https://api.github.com/repos/$repo/releases?per_page=1"
        $version = @($releases)[0].tag_name
        if (-not $version) { throw "llmw install: could not find the newest release; set `$env:LLMW_VERSION, for example 'v0.1.0-beta.1'" }
    }
    if (-not $version.StartsWith('v')) { $version = "v$version" }

    $file = "llmw-windows-$arch.exe"
    $base = "https://github.com/$repo/releases/download/$version"
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("llmw-install-" + [guid]::NewGuid())
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        Write-Host "Downloading llmw $version (windows/$arch)..."
        Invoke-WebRequest -UseBasicParsing "$base/$file" -OutFile (Join-Path $tmp $file)
        Invoke-WebRequest -UseBasicParsing "$base/SHA256SUMS" -OutFile (Join-Path $tmp 'SHA256SUMS')

        $want = $null
        foreach ($line in Get-Content (Join-Path $tmp 'SHA256SUMS')) {
            $parts = $line -split '\s+', 2
            if ($parts.Count -eq 2 -and $parts[1].TrimStart('*') -eq $file) { $want = $parts[0].ToLower() }
        }
        if (-not $want) { throw "llmw install: $file is not listed in SHA256SUMS" }
        $got = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $file)).Hash.ToLower()
        if ($got -ne $want) { throw "llmw install: checksum mismatch for $file (got $got, want $want); nothing was installed" }

        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        $target = Join-Path $dir 'llmw.exe'
        # A running llmw.exe cannot be overwritten, but it can be renamed out of the way.
        if (Test-Path $target) {
            $old = "$target.old"
            Remove-Item -Force $old -ErrorAction SilentlyContinue
            Rename-Item -Force $target 'llmw.exe.old'
        }
        Move-Item -Force (Join-Path $tmp $file) $target
        Remove-Item -Force "$target.old" -ErrorAction SilentlyContinue
    } finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }

    $shown = & $target --version
    Write-Host "Installed $shown to $target"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $inUserPath = @($userPath -split ';' | Where-Object { $_.TrimEnd('\') -ieq $dir.TrimEnd('\') }).Count -gt 0
    if (-not $inUserPath) {
        $newPath = if ($userPath) { "$userPath;$dir" } else { $dir }
        [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
        Write-Host "Added $dir to your user PATH."
    }
    if (-not (@($env:Path -split ';' | Where-Object { $_.TrimEnd('\') -ieq $dir.TrimEnd('\') }).Count -gt 0)) {
        $env:Path = "$env:Path;$dir"   # this window too; other open terminals need a restart
    }
    Write-Host ''
    Write-Host 'Next: llmw init --wiki ~/my-wiki   (or just run: llmw)'
}

Install-Llmw

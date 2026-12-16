<#
  Shared engine behind build.bat, build-installer.bat and download-dependencies.bat.

  It takes a fresh Windows checkout with nothing installed to a built, runnable app:
    * fetches pinned Go and Node archives named in build/manifest.tsv,
      checks every SHA-256 and size, and unpacks them under the current user's
      profile (no administrator rights are needed for any of it),
    * builds the bundled aws-nuke binary from this source tree,
    * installs the desktop app's npm packages from its lockfile,
    * packages the app with electron-builder (never code signed),
    * checks the result against a receipt tied to the exact source commit,
    * and then runs it, builds installers, or publishes a GitHub release.

  Actions:   fetch | build | installer
  Targets:   desktop (default) | cli | web | deploy
  Switches:  -Silent  -Run  -NoPublish  -NoElevate  -AllowDirty
#>
[CmdletBinding()]
param(
  [ValidateSet('fetch', 'build', 'installer')]
  [string]$Action = 'build',
  [ValidateSet('desktop', 'cli', 'web', 'deploy')]
  [string]$Target = 'desktop',
  [switch]$Silent,
  [switch]$Run,
  [switch]$NoPublish,
  [switch]$NoElevate,
  [switch]$AllowDirty,
  [switch]$Elevated,
  [string]$ToolRoot = ''
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Set-StrictMode -Version 2.0

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$ManifestPath = Join-Path $PSScriptRoot 'manifest.tsv'
if ($Target -eq 'deploy') {
  $Script:App = [pscustomobject]@{ Name = 'Material AWS Nuke Deploy'; Kind = 'deployment app'; FilePrefix = 'Material-AWS-Nuke-Deploy'; TagPrefix = 'deploy'; BundledRel = 'resources\source\source.json'; BundledKey = 'sourceInfoSha256'; MinInstallers = 1 }
} else {
  $Script:App = [pscustomobject]@{ Name = 'Material AWS Nuke'; Kind = 'desktop app'; FilePrefix = 'Material-AWS-Nuke'; TagPrefix = 'desktop'; BundledRel = 'resources\bin\aws-nuke.exe'; BundledKey = 'awsNukeSha256'; MinInstallers = 2 }
}
$Script:StartedAt = Get-Date
$Script:PhaseStarted = $null
$Script:PhaseName = $null

if ($env:SILENT -eq '1') { $Silent = $true }
if ($env:RUN_AFTER_BUILD -eq '1') { $Run = $true }

# ---------------------------------------------------------------- reporting

function Write-Phase([string]$name) {
  Complete-Phase
  $Script:PhaseName = $name
  $Script:PhaseStarted = Get-Date
  Write-Host ''
  Write-Host "==> $name" -ForegroundColor Cyan
}

function Complete-Phase {
  if ($Script:PhaseName) {
    $secs = [math]::Round(((Get-Date) - $Script:PhaseStarted).TotalSeconds, 1)
    Write-Host "    done: $($Script:PhaseName) ($secs s)" -ForegroundColor DarkGray
    $Script:PhaseName = $null
  }
}

function Invoke-Quiet([scriptblock]$block) {
  # Windows PowerShell turns a native program's stderr into a terminating error when it
  # is redirected under ErrorActionPreference Stop, so relax it for these calls only.
  $old = $ErrorActionPreference
  $ErrorActionPreference = 'Continue'
  try { & $block } finally { $ErrorActionPreference = $old }
}

function Get-Sha256([string]$path) {
  # Plain .NET, so it works even when Get-FileHash cannot load (for example when Windows
  # PowerShell is started from PowerShell 7 and inherits its module path).
  $stream = [IO.File]::OpenRead($path)
  try {
    $sha = [Security.Cryptography.SHA256]::Create()
    try { return ([BitConverter]::ToString($sha.ComputeHash($stream)) -replace '-', '').ToLowerInvariant() } finally { $sha.Dispose() }
  } finally { $stream.Dispose() }
}

function Write-Info([string]$text) { Write-Host "    $text" }
function Write-Warn([string]$text) { Write-Host "    warning: $text" -ForegroundColor Yellow }

function Stop-Build([string]$what, [string]$detail) {
  Write-Host ''
  Write-Host "FAILED: $what" -ForegroundColor Red
  if ($detail) { $detail -split "`n" | ForEach-Object { Write-Host "    $_" -ForegroundColor Red } }
  if ($Script:PhaseName) { Write-Host "    while: $($Script:PhaseName)" -ForegroundColor Red }
  exit 1
}

# ---------------------------------------------------------------- manifest

function Read-Manifest {
  if (-not (Test-Path $ManifestPath)) { Stop-Build 'build manifest is missing' "Expected $ManifestPath" }
  $tools = @()
  $paths = @{}
  foreach ($line in Get-Content -LiteralPath $ManifestPath) {
    if ($line -match '^\s*(#|$)') { continue }
    $c = $line -split "`t"
    if ($c[0] -eq 'tool') {
      if ($c.Count -lt 11) { Stop-Build 'build manifest row is malformed' $line }
      $tools += [pscustomobject]@{
        Name = $c[1]; Version = $c[2]; Platform = $c[3]; Format = $c[4]; Url = $c[5]
        Sha256 = $c[6].ToLowerInvariant(); Size = [int64]$c[7]; Root = $c[8]; Exe = $c[9]; VersionCheck = $c[10]
      }
    } elseif ($c[0] -eq 'path') {
      $paths[$c[1]] = $c[2]
    } else {
      Stop-Build 'build manifest has an unknown row kind' $line
    }
  }
  if ($Target -eq 'deploy') {
    # The deployment app uses its own folder, output folder and executables.
    foreach ($k in @($paths.Keys)) {
      if ($k -like 'deploy-*') { continue }
      $alias = if ($k -eq 'desktop-dir') { 'deploy-dir' } elseif ($k -eq 'dist-dir' -or $k -like 'unpacked-*') { "deploy-$k" } else { '' }
      if ($alias -and $paths.ContainsKey($alias)) { $paths[$k] = $paths[$alias] }
    }
  }
  [pscustomobject]@{ Tools = $tools; Paths = $paths; Sha256 = (Get-Sha256 $ManifestPath) }
}

function Get-HostPlatform {
  $arch = $env:PROCESSOR_ARCHITEW6432
  if (-not $arch) { $arch = $env:PROCESSOR_ARCHITECTURE }
  switch ($arch) {
    'ARM64' { return 'windows-arm64' }
    'AMD64' { return 'windows-x64' }
    default { Stop-Build "this processor ($arch) is not supported" 'Supported: 64-bit x86 (AMD64) and ARM64.' }
  }
}

# ---------------------------------------------------------------- elevation

function Test-Admin {
  $id = [Security.Principal.WindowsIdentity]::GetCurrent()
  (New-Object Security.Principal.WindowsPrincipal $id).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Invoke-ElevationCheck {
  # Every step below works without administrator rights. The one exception is
  # electron-builder unpacking its helper tools, which can need the right to make
  # symbolic links. Asking up front means a refusal happens at second zero, not minute six.
  if ($NoElevate -or (Test-Admin)) { return }
  if ($Silent) {
    Write-Info 'Not running as administrator. Silent mode never asks, so the build continues with user rights.'
    Write-Info 'If packaging later fails to create a symbolic link, turn on Windows Developer Mode or run without /s.'
    return
  }
  Write-Info 'Asking Windows for administrator rights once, so packaging cannot fail halfway through.'
  Write-Info 'Choose No to continue without them (add --no-elevate to skip this question).'
  $argList = @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "`"$PSCommandPath`"", '-Action', $Action, '-Target', $Target, '-NoElevate', '-Elevated')
  if ($Run) { $argList += '-Run' }
  if ($NoPublish) { $argList += '-NoPublish' }
  if ($AllowDirty) { $argList += '-AllowDirty' }
  if ($ToolRoot) { $argList += @('-ToolRoot', "`"$ToolRoot`"") }
  try {
    $p = Start-Process -FilePath 'powershell.exe' -ArgumentList $argList -Verb RunAs -Wait -PassThru -WorkingDirectory $RepoRoot
    exit $p.ExitCode
  } catch {
    Write-Warn 'Administrator rights were not granted. Continuing with user rights.'
  }
}

# ---------------------------------------------------------------- toolchain fetch

function Get-ToolRoot {
  if ($ToolRoot) { return $ToolRoot }
  $base = $env:LOCALAPPDATA
  if (-not $base) { $base = Join-Path $env:USERPROFILE 'AppData\Local' }
  Join-Path $base 'MaterialAwsNuke\toolchain'
}

function Test-ToolTree($tool, [string]$dir) {
  # A marker file alone is never trusted. The executable must exist, match the
  # SHA-256 recorded when it was unpacked from a verified archive, and report the
  # expected version when it runs.
  $exe = Join-Path $dir $tool.Exe
  $receipt = Join-Path $dir '.material-aws-nuke-receipt'
  if (-not (Test-Path -LiteralPath $exe) -or -not (Test-Path -LiteralPath $receipt)) { return $false }
  $want = (Get-Content -LiteralPath $receipt -Raw | ConvertFrom-Json)
  if ($want.archiveSha256 -ne $tool.Sha256) { return $false }
  $have = (Get-Sha256 $exe)
  if ($have -ne $want.exeSha256) { return $false }
  try {
    $out = Invoke-Quiet { if ($tool.Name -eq 'go') { & $exe version 2>&1 } else { & $exe --version 2>&1 } }
  } catch { return $false }
  return ("$out" -like "*$($tool.VersionCheck)*")
}

function Get-VerifiedArchive($tool, [string]$downloads) {
  New-Item -ItemType Directory -Force -Path $downloads | Out-Null
  $leaf = Split-Path -Leaf ([uri]$tool.Url).AbsolutePath
  $file = Join-Path $downloads $leaf
  if (Test-Path -LiteralPath $file) {
    $len = (Get-Item -LiteralPath $file).Length
    $hash = (Get-Sha256 $file)
    if ($len -eq $tool.Size -and $hash -eq $tool.Sha256) {
      Write-Info "reusing the verified download $leaf"
      return $file
    }
    Write-Info "the cached $leaf does not match the manifest, downloading it again"
    Remove-Item -LiteralPath $file -Force
  }
  $part = "$file.part-$PID"
  $mb = [math]::Round($tool.Size / 1MB, 1)
  Write-Info "downloading $($tool.Name) $($tool.Version) ($mb MB) from $($tool.Url)"
  $tries = 0
  while ($true) {
    $tries++
    try {
      [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
      Invoke-WebRequest -UseBasicParsing -Uri $tool.Url -OutFile $part
      break
    } catch {
      if (Test-Path -LiteralPath $part) { Remove-Item -LiteralPath $part -Force }
      if ($tries -ge 4) { Stop-Build "could not download $($tool.Name) $($tool.Version)" "source: $($tool.Url)`nerror: $($_.Exception.Message)`ntried 4 times" }
      Write-Warn "download failed ($($_.Exception.Message)), retrying in $([math]::Pow(2, $tries)) s"
      Start-Sleep -Seconds ([math]::Pow(2, $tries))
    }
  }
  $len = (Get-Item -LiteralPath $part).Length
  $hash = (Get-Sha256 $part)
  if ($len -ne $tool.Size -or $hash -ne $tool.Sha256) {
    Remove-Item -LiteralPath $part -Force
    Stop-Build "$($tool.Name) $($tool.Version) failed its checksum" "source: $($tool.Url)`nexpected: $($tool.Sha256) ($($tool.Size) bytes)`nreceived: $hash ($len bytes)`nNothing was unpacked."
  }
  Move-Item -LiteralPath $part -Destination $file -Force
  Write-Info "SHA-256 verified: $hash"
  return $file
}

function Expand-ToolArchive($tool, [string]$archive, [string]$staging) {
  New-Item -ItemType Directory -Force -Path $staging | Out-Null
  if ($tool.Format -ne 'zip') { Stop-Build "unsupported archive format $($tool.Format) on Windows" $tool.Url }
  Add-Type -AssemblyName System.IO.Compression.FileSystem
  $unpack = Join-Path $staging 'unpack'
  [IO.Compression.ZipFile]::ExtractToDirectory($archive, $unpack)
  $inner = Join-Path $unpack $tool.Root
  if (-not (Test-Path -LiteralPath (Join-Path $inner $tool.Exe))) {
    Stop-Build "the $($tool.Name) archive does not have the expected layout" "expected $($tool.Root)\$($tool.Exe) inside $archive"
  }
  $tree = Join-Path $staging 'tree'
  Move-Item -LiteralPath $inner -Destination $tree
  $exeHash = Get-Sha256 (Join-Path $tree $tool.Exe)
  @{ name = $tool.Name; version = $tool.Version; platform = $tool.Platform; archiveSha256 = $tool.Sha256; exeSha256 = $exeHash } |
    ConvertTo-Json | Set-Content -LiteralPath (Join-Path $tree '.material-aws-nuke-receipt') -Encoding ASCII
  return $tree
}

function Enter-ToolLock([string]$root) {
  New-Item -ItemType Directory -Force -Path $root | Out-Null
  $lockPath = Join-Path $root '.lock'
  $deadline = (Get-Date).AddMinutes(10)
  while ($true) {
    try {
      return [IO.File]::Open($lockPath, 'OpenOrCreate', 'ReadWrite', 'None')
    } catch {
      if ((Get-Date) -gt $deadline) { Stop-Build 'another build is still unpacking tools' "Waited 10 minutes for $lockPath" }
      Start-Sleep -Seconds 2
    }
  }
}

function Repair-Activation($tool, [string]$dest) {
  # Recovers a move that a crash or power cut interrupted, using a journal written
  # before the first move. Runs under the exclusive lock.
  $journal = "$dest.journal"
  $backup = "$dest.previous"
  if (-not (Test-Path -LiteralPath $journal)) {
    if ((Test-Path -LiteralPath $backup) -and (Test-ToolTree $tool $dest)) { Remove-Item -LiteralPath $backup -Recurse -Force }
    return
  }
  $state = $null
  try { $state = Get-Content -LiteralPath $journal -Raw | ConvertFrom-Json } catch { $state = $null }
  $activeOk = Test-ToolTree $tool $dest
  $backupOk = (Test-Path -LiteralPath $backup) -and (Test-ToolTree $tool $backup)
  if ($activeOk) {
    if ($null -eq $state) { Move-Item -LiteralPath $journal -Destination "$journal.bad-$PID" -Force }
    else { Remove-Item -LiteralPath $journal -Force }
    if (Test-Path -LiteralPath $backup) { Remove-Item -LiteralPath $backup -Recurse -Force }
    Write-Info "recovered an interrupted $($tool.Name) update: the new copy is complete"
    return
  }
  if ($backupOk) {
    if (Test-Path -LiteralPath $dest) { Move-Item -LiteralPath $dest -Destination "$dest.bad-$PID" -Force }
    Move-Item -LiteralPath $backup -Destination $dest
    Remove-Item -LiteralPath $journal -Force
    Write-Info "recovered an interrupted $($tool.Name) update: restored the last good copy"
    return
  }
  Write-Info "an interrupted $($tool.Name) update left no usable copy; it will be unpacked again (journal kept at $journal.bad-$PID)"
  Move-Item -LiteralPath $journal -Destination "$journal.bad-$PID" -Force
  if (Test-Path -LiteralPath $dest) { Move-Item -LiteralPath $dest -Destination "$dest.bad-$PID" -Force }
}

function Install-Tool($tool) {
  $root = Get-ToolRoot
  $dest = Join-Path $root "$($tool.Name)-$($tool.Version)-$($tool.Platform)"
  $lock = Enter-ToolLock $root
  try {
    Repair-Activation $tool $dest
    if (Test-ToolTree $tool $dest) {
      Write-Info "$($tool.Name) $($tool.Version) already present and verified at $dest"
      return $dest
    }
    $archive = Get-VerifiedArchive $tool (Join-Path $root 'downloads')
    $staging = Join-Path $root ("staging-$($tool.Name)-$PID-" + [guid]::NewGuid().ToString('N'))
    try {
      $tree = Expand-ToolArchive $tool $archive $staging
      if (-not (Test-ToolTree $tool $tree)) { Stop-Build "the unpacked $($tool.Name) does not run" "Checked $tree for $($tool.VersionCheck)" }
      $journal = "$dest.journal"
      $backup = "$dest.previous"
      @{ step = 'activate'; dest = $dest; backup = $backup; pid = $PID } | ConvertTo-Json | Set-Content -LiteralPath $journal -Encoding ASCII
      if (Test-Path -LiteralPath $dest) { Move-Item -LiteralPath $dest -Destination $backup -Force }
      try {
        Move-Item -LiteralPath $tree -Destination $dest
      } catch {
        if (Test-Path -LiteralPath $backup) { Move-Item -LiteralPath $backup -Destination $dest -Force }
        Remove-Item -LiteralPath $journal -Force
        throw
      }
      Remove-Item -LiteralPath $journal -Force
      if (Test-Path -LiteralPath $backup) { Remove-Item -LiteralPath $backup -Recurse -Force }
      Write-Info "installed $($tool.Name) $($tool.Version) to $dest"
      return $dest
    } finally {
      if (Test-Path -LiteralPath $staging) { Remove-Item -LiteralPath $staging -Recurse -Force -ErrorAction SilentlyContinue }
    }
  } finally {
    $lock.Dispose()
  }
}

function Install-Toolchain($manifest) {
  $platform = Get-HostPlatform
  $result = @{}
  foreach ($name in @('go', 'node')) {
    $tool = $manifest.Tools | Where-Object { $_.Name -eq $name -and $_.Platform -eq $platform } | Select-Object -First 1
    if (-not $tool) { Stop-Build "the manifest has no $name for $platform" $ManifestPath }
    $result[$name] = Install-Tool $tool
  }
  # A package manager or unpack only changes PATH for future shells, so set it for this one.
  $goBin = Join-Path $result['go'] 'bin'
  $env:Path = "$goBin;$($result['node']);$env:Path"
  $env:GOROOT = $result['go']
  $env:GOTOOLCHAIN = 'local'
  $env:npm_config_update_notifier = 'false'
  Write-Info "go:   $((& (Join-Path $goBin 'go.exe') version) 2>&1)"
  Write-Info "node: $((& (Join-Path $result['node'] 'node.exe') --version) 2>&1)"
  return $result
}

# ---------------------------------------------------------------- source state

function Get-SourceState {
  Push-Location $RepoRoot
  try {
    if (-not (Get-Command git -ErrorAction SilentlyContinue) -or -not (Test-Path (Join-Path $RepoRoot '.git'))) {
      return [pscustomobject]@{ IsGit = $false; Commit = 'unknown'; Tree = 'unknown'; Dirty = '' }
    }
    $commit = (git rev-parse HEAD).Trim()
    $tree = (git rev-parse 'HEAD^{tree}').Trim()
    $dirty = (git status --porcelain --untracked-files=all) -join "`n"
    [pscustomobject]@{ IsGit = $true; Commit = $commit; Tree = $tree; Dirty = $dirty }
  } finally { Pop-Location }
}

function Assert-CleanSource($state, [string]$why) {
  if (-not $state.IsGit) {
    Write-Warn 'this folder is not a git checkout, so the build cannot be tied to a commit'
    return
  }
  if ($state.Dirty) {
    if ($AllowDirty) { Write-Warn "building with uncommitted changes because --allow-dirty was given ($why)"; return }
    Stop-Build "the source has uncommitted or untracked changes ($why)" ($state.Dirty + "`nCommit or stash them, or add --allow-dirty to build anyway.")
  }
}

# ---------------------------------------------------------------- build steps

function Invoke-Checked([string]$what, [scriptblock]$block) {
  & $block
  if ($LASTEXITCODE -ne 0) { Stop-Build $what "exit code $LASTEXITCODE" }
}

function Build-Cli($manifest, $state) {
  Write-Phase 'Building the bundled aws-nuke from this source'
  $outDir = Join-Path $RepoRoot $manifest.Paths['cli-output']
  New-Item -ItemType Directory -Force -Path $outDir | Out-Null
  $out = Join-Path $outDir 'aws-nuke.exe'
  $short = if ($state.Commit.Length -ge 7) { $state.Commit.Substring(0, 7) } else { 'local' }
  Push-Location $RepoRoot
  try {
    $env:CGO_ENABLED = '0'
    # The module download can drop on a flaky network, so it gets a few tries before the build.
    $tries = 0
    do {
      $tries++
      go mod download | Out-Host
      if ($LASTEXITCODE -eq 0) { break }
      if ($tries -ge 3) { Stop-Build 'the Go modules could not be downloaded' "exit code $LASTEXITCODE after $tries tries" }
      Write-Host "Go module download failed, trying again ($tries of 3)"
      Start-Sleep -Seconds (10 * $tries)
    } while ($true)
    Invoke-Checked 'go build failed' { go build -trimpath -ldflags "-s -w -X 'github.com/ekristen/aws-nuke/v3/pkg/common.SUMMARY=local-$short'" -o $out . }
  } finally { Pop-Location }
  if (-not (Test-Path -LiteralPath $out) -or (Get-Item -LiteralPath $out).Length -lt 1MB) { Stop-Build 'aws-nuke.exe was not produced' $out }
  Invoke-Checked 'the built aws-nuke.exe does not start' { & $out version | Out-Host }
  Write-Info "built $out"
  return $out
}

function Bundle-Source {
  Write-Phase 'Packing this exact source into the deployment app'
  $script = Join-Path $RepoRoot 'deploy\scripts\bundle-source.mjs'
  $flags = @(); if ($AllowDirty) { $flags += '--allow-dirty' }
  Invoke-Checked 'the source could not be bundled' { & node $script @flags }
}

function Install-AppPackages($manifest) {
  Write-Phase "Installing the $($Script:App.Kind) packages from its lockfile"
  $dir = Join-Path $RepoRoot $manifest.Paths['desktop-dir']
  Push-Location $dir
  try {
    $cmd = $manifest.Paths['install-command'] -split ' '
    Invoke-Checked 'npm could not install the app packages' { & npm.cmd @($cmd[1..($cmd.Count - 1)]) }
  } finally { Pop-Location }
}

function Clear-Signing {
  # This project never signs. Make sure nothing on the machine can sneak a certificate in.
  $env:CSC_IDENTITY_AUTO_DISCOVERY = 'false'
  foreach ($v in 'CSC_LINK', 'CSC_KEY_PASSWORD', 'WIN_CSC_LINK', 'WIN_CSC_KEY_PASSWORD', 'CSC_NAME') { Remove-Item "Env:$v" -ErrorAction SilentlyContinue }
}

function Invoke-Package($manifest, [string]$commandKey, [string[]]$extra) {
  $dir = Join-Path $RepoRoot $manifest.Paths['desktop-dir']
  $dist = Join-Path $RepoRoot $manifest.Paths['dist-dir']
  if (Test-Path -LiteralPath $dist) {
    Write-Info "clearing the old output folder $dist"
    Remove-Item -LiteralPath $dist -Recurse -Force
  }
  Clear-Signing
  $cmd = $manifest.Paths[$commandKey] -split ' '
  $builder = Join-Path $dir 'node_modules\.bin\electron-builder.cmd'
  Push-Location $dir
  try {
    # Out-Host keeps electron-builder's own output out of this function's return value.
    Invoke-Checked 'electron-builder could not package the app' { & $builder @($cmd[1..($cmd.Count - 1)]) @extra | Out-Host }
  } finally { Pop-Location }
  return $dist
}

function Get-UnpackedExe($manifest) {
  $key = if ((Get-HostPlatform) -eq 'windows-arm64') { 'unpacked-windows-arm64' } else { 'unpacked-windows' }
  Join-Path (Join-Path $RepoRoot $manifest.Paths['dist-dir']) $manifest.Paths[$key]
}

function Write-Receipt($manifest, $state, [string]$exe) {
  $asar = Join-Path (Split-Path -Parent $exe) 'resources\app.asar'
  $bundled = Join-Path (Split-Path -Parent $exe) $Script:App.BundledRel
  foreach ($f in $exe, $asar, $bundled) {
    if (-not (Test-Path -LiteralPath $f) -or (Get-Item -LiteralPath $f).Length -eq 0) { Stop-Build 'the packaged app is incomplete' "missing or empty: $f" }
  }
  $receipt = [ordered]@{
    schema = 1
    commit = $state.Commit
    tree = $state.Tree
    dirty = [bool]$state.Dirty
    manifestSha256 = $manifest.Sha256
    exe = $exe
    exeSha256 = (Get-Sha256 $exe)
    asarSha256 = (Get-Sha256 $asar)
  }
  $receipt[$Script:App.BundledKey] = (Get-Sha256 $bundled)
  $path = Join-Path (Join-Path $RepoRoot $manifest.Paths['dist-dir']) 'build-receipt.json'
  $receipt | ConvertTo-Json | Set-Content -LiteralPath $path -Encoding ASCII
  Write-Info "app:      $exe"
  Write-Info "app.asar: $([math]::Round((Get-Item -LiteralPath $asar).Length / 1KB)) KB"
  Write-Info "receipt:  $path"
  return $path
}

function Test-Receipt($manifest, [string]$path) {
  # Launch only the exact app this run built from this exact source.
  $r = Get-Content -LiteralPath $path -Raw | ConvertFrom-Json
  $now = Get-SourceState
  if ($now.Commit -ne $r.commit -or $now.Tree -ne $r.tree) { return 'the source changed after the build' }
  if ([bool]$now.Dirty -ne [bool]$r.dirty) { return 'the working tree changed after the build' }
  if ($manifest.Sha256 -ne $r.manifestSha256) { return 'build/manifest.tsv changed after the build' }
  if (-not (Test-Path -LiteralPath $r.exe)) { return "the app is gone: $($r.exe)" }
  if ((Get-Sha256 $r.exe) -ne $r.exeSha256) { return 'the app executable changed after the build' }
  return ''
}

function Read-YesNo([string]$question) {
  if ($Silent) { return $false }
  $a = Read-Host "$question [y/N]"
  return ($a -match '^(y|yes)$')
}

# ---------------------------------------------------------------- web target

function Start-WebServer($manifest) {
  $port = $manifest.Paths['web-port']
  $dir = Join-Path $RepoRoot $manifest.Paths['desktop-dir']
  $data = Join-Path $env:LOCALAPPDATA 'MaterialAwsNuke\web-data'
  New-Item -ItemType Directory -Force -Path $data | Out-Null
  $env:PORT = $port
  $env:HOST = '127.0.0.1'
  $env:DATA_DIR = $data
  $env:MATERIAL_AWS_NUKE_BIN = Join-Path (Join-Path $RepoRoot $manifest.Paths['cli-output']) 'aws-nuke.exe'
  Write-Info "starting the web app at http://127.0.0.1:$port (data in $data). Press Ctrl+C to stop it."
  Start-Process "http://127.0.0.1:$port/" | Out-Null
  Push-Location $dir
  try { & node.exe src\server\web.js; exit $LASTEXITCODE } finally { Pop-Location }
}

# ---------------------------------------------------------------- installer and release

function Get-AppVersion($manifest) {
  $pkg = Get-Content -LiteralPath (Join-Path (Join-Path $RepoRoot $manifest.Paths['desktop-dir']) 'package.json') -Raw | ConvertFrom-Json
  return $pkg.version
}

function Assert-CanPublish($manifest, $state, [string]$tag) {
  Write-Phase 'Checking that a GitHub release can be published'
  if (-not (Get-Command gh -ErrorAction SilentlyContinue)) {
    Stop-Build 'the GitHub CLI (gh) is not installed' 'Install it from https://cli.github.com and sign in with "gh auth login", or add --no-publish to only build the installers.'
  }
  Invoke-Quiet { gh auth status 1>$null 2>$null }
  if ($LASTEXITCODE -ne 0) { Stop-Build 'the GitHub CLI is not signed in' 'Run "gh auth login", or add --no-publish to only build the installers.' }
  if (-not $state.IsGit) { Stop-Build 'a release needs a git checkout' 'This folder has no .git, so the release could not be tied to a commit.' }
  if ($state.Dirty) { Stop-Build 'a release needs a clean source tree' $state.Dirty }
  Push-Location $RepoRoot
  try {
    $remote = (git remote get-url origin).Trim()
    $default = Invoke-Quiet { git symbolic-ref --short refs/remotes/origin/HEAD 2>$null }
    if (-not $default) { $default = 'origin/main' }
    Invoke-Quiet { git fetch --quiet origin 2>$null }
    if ($LASTEXITCODE -ne 0) { Stop-Build 'could not reach the git remote to check the default branch' $remote }
    $remoteHead = (git rev-parse $default).Trim()
    if ($remoteHead -ne $state.Commit) { Stop-Build 'HEAD is not the latest commit on the default branch' "HEAD: $($state.Commit)`n$($default): $remoteHead`nPush or pull first, so the release matches what is on GitHub." }
    Invoke-Quiet { gh release view $tag 1>$null 2>$null }
    if ($LASTEXITCODE -eq 0) { Stop-Build "the release $tag already exists" 'Make a new commit first, or add --no-publish.' }
    Write-Info "will publish $tag from $remote at $($state.Commit)"
  } finally { Pop-Location }
}

function Publish-Release($manifest, $state, [string]$tag, [string[]]$files) {
  Write-Phase "Publishing the GitHub release $tag"
  $version = Get-AppVersion $manifest
  $short = $state.Commit.Substring(0, 7)
  $notes = "$($Script:App.Name) $version built locally with build-installer.bat from $short. The installers are not code signed, so Windows SmartScreen may warn before they start."
  Push-Location $RepoRoot
  try {
    Invoke-Checked 'gh could not create the release' { gh release create $tag @files --target $state.Commit --title "$($Script:App.Name) $version (local build $short)" --notes $notes }
    $json = gh release view $tag --json tagName,isDraft,isPrerelease,assets,url,targetCommitish
    if ($LASTEXITCODE -ne 0) { Stop-Build 'the new release could not be read back' $tag }
  } finally { Pop-Location }
  $rel = $json | ConvertFrom-Json
  if ($rel.isDraft -or $rel.isPrerelease) { Stop-Build 'the release came back as a draft or prerelease' $rel.url }
  $names = @($rel.assets | ForEach-Object { $_.name })
  foreach ($f in $files) {
    $leaf = (Split-Path -Leaf $f) -replace ' ', '.'
    if (-not ($names | Where-Object { $_ -eq (Split-Path -Leaf $f) -or $_ -eq $leaf })) { Stop-Build 'the release is missing a file' (Split-Path -Leaf $f) }
  }
  Write-Info "published and read back: $($rel.url)"
}

# ---------------------------------------------------------------- main

function Invoke-Main {
  Write-Host "$($Script:App.Name): $Action ($Target)$(if ($Silent) { ', silent' })$(if ($Run) { ', run after' })" -ForegroundColor White
  Set-Location $RepoRoot

  if ($Action -ne 'fetch') { Invoke-ElevationCheck }

  $manifest = Read-Manifest
  Write-Phase 'Fetching pinned, checksum-verified tools (Go and Node)'
  Write-Info "manifest: $ManifestPath ($($manifest.Sha256.Substring(0, 12)))"
  Write-Info "tools go to: $(Get-ToolRoot)"
  $null = Install-Toolchain $manifest

  if ($Action -eq 'fetch') {
    Install-AppPackages $manifest
    Complete-Phase
    Write-Host ''
    Write-Host "All build dependencies are ready ($([math]::Round(((Get-Date) - $Script:StartedAt).TotalSeconds)) s)." -ForegroundColor Green
    exit 0
  }

  Write-Phase 'Checking the source tree'
  $state = Get-SourceState
  Write-Info "source: $($state.Commit)"

  if ($Action -eq 'installer') {
    Assert-CleanSource $state 'installers are tied to a commit'
    $version = Get-AppVersion $manifest
    $tag = "$($Script:App.TagPrefix)-v$version-local.$($state.Commit.Substring(0, [math]::Min(7, $state.Commit.Length)))"
    if (-not $NoPublish) { Assert-CanPublish $manifest $state $tag }
  } elseif ($Target -ne 'cli') {
    Assert-CleanSource $state 'the app is launched only from a known commit'
  }

  if ($Target -eq 'deploy') { Bundle-Source } else { $null = Build-Cli $manifest $state }
  if ($Target -eq 'cli') {
    Complete-Phase
    Write-Host ''
    Write-Host 'aws-nuke is built. Run it with: desktop\resources\bin\aws-nuke.exe --help' -ForegroundColor Green
    exit 0
  }

  Install-AppPackages $manifest

  if ($Target -eq 'web') {
    Complete-Phase
    Write-Host ''
    Write-Host 'The web app is ready.' -ForegroundColor Green
    if ($Run -or (Read-YesNo 'Start the web app now?')) { Start-WebServer $manifest }
    exit 0
  }

  if ($Action -eq 'build') {
    Write-Phase "Packaging the $($Script:App.Kind) (unsigned)"
    $null = Invoke-Package $manifest 'package-command-dir' @('--win')
    $exe = Get-UnpackedExe $manifest
    Write-Phase 'Checking the packaged app against this source'
    $receipt = Write-Receipt $manifest $state $exe
    $problem = Test-Receipt $manifest $receipt
    if ($problem) { Stop-Build 'the build receipt does not match' $problem }
    Complete-Phase
    Write-Host ''
    Write-Host "Built in $([math]::Round(((Get-Date) - $Script:StartedAt).TotalSeconds)) s: $exe" -ForegroundColor Green
    Write-Host 'This build is not code signed.'
    $launch = $Run
    if (-not $launch -and -not $Silent) { $launch = Read-YesNo "Start $($Script:App.Name) now?" }
    if ($launch) {
      $problem = Test-Receipt $manifest $receipt
      if ($problem) { Stop-Build 'refusing to start an app that does not match this build' $problem }
      Write-Info "starting $($Script:App.Name)"
      Start-Process -FilePath $exe -WorkingDirectory (Split-Path -Parent $exe) | Out-Null
    }
    exit 0
  }

  # installer
  Write-Phase 'Building the installers (unsigned)'
  $dist = Invoke-Package $manifest 'package-command-installer' @('--win')
  $version = Get-AppVersion $manifest
  Write-Phase 'Checking the installers'
  $files = @(Get-ChildItem -LiteralPath $dist -File | Where-Object { $_.Name -like "$($Script:App.FilePrefix)-$version-*.exe" -or $_.Name -like '*.blockmap' -or $_.Name -eq 'latest.yml' })
  $exes = @($files | Where-Object { $_.Extension -eq '.exe' })
  if ($exes.Count -lt $Script:App.MinInstallers) { Stop-Build "expected $($Script:App.MinInstallers) installer file(s)" (($files | ForEach-Object { $_.Name }) -join "`n") }
  $after = Get-SourceState
  if ($after.Commit -ne $state.Commit -or $after.Tree -ne $state.Tree -or ([bool]$after.Dirty -and -not $AllowDirty)) { Stop-Build 'the source changed while the installers were being built' '' }
  foreach ($f in $exes) {
    if ($f.Length -lt 20MB) { Stop-Build 'an installer is too small to be real' "$($f.FullName) is $($f.Length) bytes" }
    $hash = (Get-Sha256 $f.FullName)
    Write-Info "$($f.FullName)"
    Write-Info "  size $([math]::Round($f.Length / 1MB, 1)) MB, SHA-256 $hash, from $($state.Commit)"
  }
  Write-Info 'These installers are not code signed. Windows SmartScreen may warn before they start.'
  if (-not $NoPublish) {
    Publish-Release $manifest $state $tag @($files | ForEach-Object { $_.FullName })
  } else {
    Write-Info 'not publishing (--no-publish)'
  }
  Complete-Phase
  Write-Host ''
  Write-Host "Installers ready in $([math]::Round(((Get-Date) - $Script:StartedAt).TotalSeconds)) s: $dist" -ForegroundColor Green
  exit 0
}

try {
  Invoke-Main
} finally {
  # A window opened by the administrator prompt closes on exit, so keep it open to read.
  if ($Elevated) { Write-Host ''; Read-Host 'Press Enter to close this window' | Out-Null }
}

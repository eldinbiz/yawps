#requires -Version 7.0
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$YawpsExe,
    [string]$NodeLts = 'lts',
    [string]$NodePrevious = '24',
    [switch]$SkipYarn,
    [switch]$SkipDrift,
    [switch]$DryRun,
    [switch]$AllowLocal
)

$ErrorActionPreference = 'Stop'

$script:YawpsExe = $YawpsExe
$script:NodeLts = $NodeLts
$script:NodePrevious = $NodePrevious
$script:SkipYarn = [bool]$SkipYarn
$script:SkipDrift = [bool]$SkipDrift
$script:AllowLocal = [bool]$AllowLocal
$script:Results = [System.Collections.Generic.List[string]]::new()
$script:Failures = [System.Collections.Generic.List[string]]::new()
$script:MutationCount = 0
$script:Root = $null
$script:OriginalUserPath = $null
$script:OriginalUserPathKind = $null
$script:OriginalProcessPath = $env:PATH
$script:OriginalEnv = @{}
$script:FakeEntryAdded = $false
$script:PreExistingEntry = 'C:\yawps-smoke-preexisting'
$script:HiddenYarn = [System.Collections.Generic.List[object]]::new()

function Write-Log {
    param([string]$Message)
    Write-Host $Message
    $script:Results.Add($Message) | Out-Null
}

function Write-DryRunPlan {
    $plan = [System.Collections.Generic.List[string]]::new()
    $plan.Add('yawps node list-remote --channel lts --limit 5')
    $plan.Add('yawps node list-remote --channel lts --limit 1')
    $plan.Add("yawps node install $($script:NodeLts) --no-use")
    $plan.Add('yawps node list')
    $plan.Add('yawps node use <installed-lts-id>')
    $plan.Add('yawps node current')
    $plan.Add('yawps node update <installed-lts-id>')
    $plan.Add('yawps node env check')
    $plan.Add('yawps node cache clean')
    $plan.Add('yawps node list')
    $plan.Add('yawps node disable')
    $plan.Add('yawps node enable')
    $plan.Add('yawps node list')
    $plan.Add('yawps pkgman status')
    $plan.Add('yawps npm status')
    $plan.Add('yawps npm packages')
    $plan.Add('yawps npm packages --outdated')
    $plan.Add('yawps npm install npm')
    $plan.Add('yawps npm install typescript')
    $plan.Add('yawps npm rebuild')
    $plan.Add('yawps npm settings list')
    $plan.Add('yawps corepack status')
    $plan.Add('yawps corepack install')
    $plan.Add('yawps corepack set-version pnpm@latest')
    $plan.Add('yawps corepack enable')
    $plan.Add('yawps pnpm status')
    $plan.Add('yawps pnpm packages --outdated')
    $plan.Add('yawps pnpm install typescript')
    $plan.Add('yawps pnpm reinstall typescript')
    $plan.Add('yawps pnpm cache status')
    $plan.Add('yawps pnpm cache prune')

    if (-not $script:SkipYarn) {
        $plan.Add('hide external Yarn executables outside YAWPS_HOME (where.exe yarn/yarnpkg + PATH scan)')
        $plan.Add('yawps corepack set-version yarn@1.22.22')
        $plan.Add('yawps corepack enable')
        $plan.Add('yawps yarn status')
        $plan.Add('yawps yarn packages')
        $plan.Add('yawps yarn packages --outdated')
        $plan.Add('yawps yarn install typescript')
        $plan.Add('yawps yarn reinstall typescript')
        $plan.Add('yawps yarn remove typescript')
        $plan.Add('yawps corepack set-version yarn@latest')
        $plan.Add('yawps corepack enable')
        $plan.Add('yawps yarn status')
        $plan.Add('yawps yarn cache status')
        $plan.Add('yawps yarn install typescript')
        $plan.Add('yawps yarn packages --outdated')
        $plan.Add('yawps yarn cleanup')
    }

    $plan.Add('yawps corepack status')
    $plan.Add('yawps corepack install')
    $plan.Add('yawps corepack set-version pnpm@latest')
    $plan.Add('yawps corepack enable')
    $plan.Add('yawps corepack disable')
    $plan.Add('yawps corepack status')
    $plan.Add('yawps corepack enable')
    $plan.Add('yawps corepack cache clean')

    if (-not $script:SkipDrift) {
        $plan.Add("yawps node install $($script:NodeLts) --no-use")
        $plan.Add("yawps node install $($script:NodePrevious) --no-use")
        $plan.Add('yawps node list')
        $plan.Add('yawps node use <installed-lts-id>')
        $plan.Add('yawps corepack set-version pnpm@latest')
        if (-not $script:SkipYarn) {
            $plan.Add('yawps corepack set-version yarn@1.22.22')
            $plan.Add('yawps corepack enable')
        }
        $plan.Add('yawps npm install typescript')
        $plan.Add('yawps pnpm install typescript')
        if (-not $script:SkipYarn) {
            $plan.Add('yawps yarn install typescript')
        }
        $plan.Add('yawps node use <installed-previous-major-id>')
        $plan.Add('yawps npm status')
        $plan.Add('yawps pnpm status')
        if (-not $script:SkipYarn) {
            $plan.Add('yawps yarn status')
        }
        $plan.Add('yawps npm rebuild')
        $plan.Add('yawps pnpm reinstall typescript')
        if (-not $script:SkipYarn) {
            $plan.Add('yawps yarn reinstall typescript')
            $plan.Add('yawps corepack set-version yarn@latest')
            $plan.Add('yawps corepack enable')
            $plan.Add('yawps yarn reinstall typescript')
        }
    }

    $plan.Add('yawps npm path disable')
    $plan.Add('yawps npm path disable --force')
    $plan.Add('yawps npm path enable')
    $plan.Add('yawps npm path status')
    $plan.Add('yawps corepack enable')
    $plan.Add('yawps npm cleanup --keep-corepack-shims -y')
    $plan.Add('yawps cleanup --purge -y')
    if (-not $script:SkipYarn) {
        $plan.Add('restore hidden external Yarn executables')
    }

    Write-Host 'DRY-RUN: no commands will be executed and no PATH/environment mutations will be made.'
    Write-Host "DRY-RUN: isolated YAWPS_HOME would be under `$env:RUNNER_TEMP\yawps-smoke-<id>."
    Write-Host 'DRY-RUN: GUI-only hidden Check Updates and drift dismissal are unit-test-covered and not claimed by CLI smoke.'
    foreach ($command in $plan) {
        Write-Host "DRY-RUN: $command"
    }
}

if ($DryRun) {
    Write-DryRunPlan
    exit 0
}

if ($env:GITHUB_ACTIONS -ne 'true' -and -not $script:AllowLocal) {
    throw 'Refusing to run destructive smoke outside GitHub Actions. Use -AllowLocal only on a disposable machine.'
}

function Normalize-PathEntry {
    param([string]$Entry)
    if ([string]::IsNullOrWhiteSpace($Entry)) { return '' }
    return $Entry.Trim().TrimEnd('\', '/')
}

function Test-UserPathEntry {
    param([string]$Entry)
    $target = Normalize-PathEntry $Entry
    if ($target -eq '') { return $false }
    $current = [Environment]::GetEnvironmentVariable('Path', 'User')
    foreach ($part in @($current -split ';')) {
        if ((Normalize-PathEntry $part).Equals($target, [System.StringComparison]::OrdinalIgnoreCase)) {
            return $true
        }
    }
    return $false
}

function Set-UserPathValue {
    param([string]$Value)
    [Environment]::SetEnvironmentVariable('Path', $Value, 'User')
    Refresh-SessionPath
}

function Add-UserPathEntry {
    param([string]$Entry)
    if (Test-UserPathEntry $Entry) { return }
    $current = [Environment]::GetEnvironmentVariable('Path', 'User')
    if ([string]::IsNullOrWhiteSpace($current)) {
        Set-UserPathValue $Entry
    } else {
        Set-UserPathValue ($current.TrimEnd(';') + ';' + $Entry)
    }
}

function Remove-UserPathEntry {
    param([string]$Entry)
    $target = Normalize-PathEntry $Entry
    $current = [Environment]::GetEnvironmentVariable('Path', 'User')
    $parts = @($current -split ';' | Where-Object {
        $_ -ne '' -and -not (Normalize-PathEntry $_).Equals($target, [System.StringComparison]::OrdinalIgnoreCase)
    })
    Set-UserPathValue ($parts -join ';')
}

function Add-PathEntries {
    param(
        [System.Collections.Generic.List[string]]$Target,
        [System.Collections.Generic.HashSet[string]]$Seen,
        [string]$PathValue
    )
    if ([string]::IsNullOrWhiteSpace($PathValue)) { return }
    foreach ($rawEntry in ($PathValue -split ';')) {
        $entry = $rawEntry.Trim()
        if ($entry -eq '') { continue }
        $normalized = $entry.TrimEnd([char[]]@('\', '/'))
        if ($normalized -match '^[A-Za-z]:$') { $normalized += '\' }
        if ($normalized -eq '') { $normalized = $entry }
        if ($Seen.Add($normalized)) { $Target.Add($entry) }
    }
}

function Refresh-SessionPath {
    $machine = [Environment]::GetEnvironmentVariable('Path', 'Machine')
    $user = [Environment]::GetEnvironmentVariable('Path', 'User')
    # Smoke-only precedence: YAWPS Node and Corepack shims must win over runner system Node/Yarn.
    # Production conflict reporting is unchanged.
    $entries = [System.Collections.Generic.List[string]]::new()
    $seen = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
    if (-not [string]::IsNullOrWhiteSpace($env:YAWPS_HOME)) {
        $nodeCurrent = Join-Path $env:YAWPS_HOME 'engines\node\current'
        $shimsDir = Join-Path $env:YAWPS_HOME 'tools\pkgman\shims'
        if (Test-Path -LiteralPath $nodeCurrent) { Add-PathEntries -Target $entries -Seen $seen -PathValue $nodeCurrent }
        if (Test-Path -LiteralPath $shimsDir) { Add-PathEntries -Target $entries -Seen $seen -PathValue $shimsDir }
    }
    Add-PathEntries -Target $entries -Seen $seen -PathValue $user
    Add-PathEntries -Target $entries -Seen $seen -PathValue $machine
    # Preserve runner tools (git, Go helpers, etc.) after YAWPS-managed entries.
    Add-PathEntries -Target $entries -Seen $seen -PathValue $script:OriginalProcessPath
    $env:PATH = $entries -join ';'
}

function Get-WhereExePaths {
    param([string]$Name)
    $results = [System.Collections.Generic.List[string]]::new()
    $previousEap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $lines = & where.exe $Name 2>$null
        $whereExit = $LASTEXITCODE
    } catch {
        $lines = @()
        $whereExit = 1
    } finally {
        $ErrorActionPreference = $previousEap
    }
    if ($whereExit -ne 0) { return $results }
    foreach ($line in @($lines)) {
        $value = "$line".Trim()
        if ($value -ne '') { $results.Add($value) }
    }
    return $results
}

function Test-UnderYawpsHome {
    param([string]$PathValue)
    if ([string]::IsNullOrWhiteSpace($env:YAWPS_HOME)) { return $false }
    try {
        $homePath = [IO.Path]::GetFullPath($env:YAWPS_HOME).TrimEnd([char[]]@('\', '/'))
        $full = [IO.Path]::GetFullPath($PathValue)
    } catch {
        return $false
    }
    if ($full.Equals($homePath, [System.StringComparison]::OrdinalIgnoreCase)) { return $true }
    return $full.StartsWith($homePath + [IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)
}

function Get-ExternalYarnFiles {
    $knownNames = @('yarn', 'yarn.cmd', 'yarn.ps1', 'yarn.exe', 'yarnpkg', 'yarnpkg.cmd', 'yarnpkg.ps1', 'yarnpkg.exe')
    $candidates = [System.Collections.Generic.List[string]]::new()
    $candidateSeen = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
    $directories = [System.Collections.Generic.List[string]]::new()
    $directorySeen = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)

    $addDirectory = {
        param([string]$Directory)
        if ([string]::IsNullOrWhiteSpace($Directory)) { return }
        $cleaned = $Directory.Trim().Trim('"')
        try { $full = [IO.Path]::GetFullPath($cleaned) } catch { return }
        if (-not (Test-Path -LiteralPath $full -PathType Container)) { return }
        if (Test-UnderYawpsHome $full) { return }
        if ($directorySeen.Add($full)) { $directories.Add($full) }
    }

    $addCandidate = {
        param([string]$Candidate)
        if ([string]::IsNullOrWhiteSpace($Candidate)) { return }
        $cleaned = $Candidate.Trim().Trim('"')
        try { $full = [IO.Path]::GetFullPath($cleaned) } catch { return }
        if (-not (Test-Path -LiteralPath $full -PathType Leaf)) { return }
        if (Test-UnderYawpsHome $full) { return }
        if ($candidateSeen.Add($full)) { $candidates.Add($full) }
    }

    $whereFiles = [System.Collections.Generic.List[string]]::new()
    foreach ($name in @('yarn', 'yarnpkg')) {
        foreach ($found in @(Get-WhereExePaths -Name $name)) {
            if (-not [string]::IsNullOrWhiteSpace($found)) { $whereFiles.Add($found) }
        }
    }

    foreach ($found in $whereFiles) {
        try { $parent = [IO.Path]::GetDirectoryName([IO.Path]::GetFullPath($found)) } catch { continue }
        & $addDirectory $parent
    }

    foreach ($source in @(
        [Environment]::GetEnvironmentVariable('Path', 'Machine'),
        [Environment]::GetEnvironmentVariable('Path', 'User'),
        $env:PATH
    )) {
        if ([string]::IsNullOrWhiteSpace($source)) { continue }
        foreach ($dir in ($source -split ';')) { & $addDirectory $dir }
    }

    foreach ($found in $whereFiles) { & $addCandidate $found }
    foreach ($dir in $directories) {
        foreach ($name in $knownNames) { & $addCandidate (Join-Path $dir $name) }
    }

    return $candidates
}

function Hide-ExternalYarn {
    $files = @(Get-ExternalYarnFiles)
    if ($files.Count -eq 0) {
        Write-Log 'No external Yarn executables found outside YAWPS_HOME; continuing.'
        Refresh-SessionPath
        return
    }
    foreach ($file in $files) {
        $backup = $file + '.yawps-smoke-bak'
        $suffix = 1
        while (Test-Path -LiteralPath $backup) {
            $backup = $file + '.yawps-smoke-bak-' + $suffix
            $suffix++
        }
        try {
            Move-Item -LiteralPath $file -Destination $backup -Force
            $script:HiddenYarn.Add([pscustomobject]@{ Original = $file; Backup = $backup }) | Out-Null
            Write-Log "HIDDEN external yarn: $file -> $backup"
        } catch {
            Write-Log "WARN: failed to hide external yarn '$file': $($_.Exception.Message)"
        }
    }
    Refresh-SessionPath
}

function Restore-ExternalYarn {
    if ($script:HiddenYarn.Count -eq 0) { return }
    for ($i = $script:HiddenYarn.Count - 1; $i -ge 0; $i--) {
        $record = $script:HiddenYarn[$i]
        $original = $record.Original
        $backup = $record.Backup
        try {
            if (-not (Test-Path -LiteralPath $backup)) {
                Write-Host "WARN: external yarn backup missing, cannot restore '$original' (expected '$backup')."
                continue
            }
            if (Test-Path -LiteralPath $original) {
                Write-Host "WARN: external yarn restore skipped because '$original' already exists; backup kept at '$backup'."
                continue
            }
            Move-Item -LiteralPath $backup -Destination $original -Force
            Write-Host "RESTORED external yarn: $backup -> $original"
        } catch {
            Write-Host "WARN: failed to restore external yarn '$original': $($_.Exception.Message)"
        }
    }
    $script:HiddenYarn.Clear()
}

function Assert-Contains {
    param([string]$Text, [string]$Needle, [string]$Context)
    if (-not $Text.Contains($Needle, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw "Expected '$Needle' in $Context. Output:`n$Text"
    }
}

function Assert-ContainsAny {
    param([string]$Text, [string[]]$Needles, [string]$Context)
    foreach ($needle in $Needles) {
        if ($Text.Contains($needle, [System.StringComparison]::OrdinalIgnoreCase)) { return }
    }
    throw "Expected one of [$($Needles -join ', ')] in $Context. Output:`n$Text"
}

function Assert-NotContains {
    param([string]$Text, [string]$Needle, [string]$Context)
    if ($Text.Contains($Needle, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw "Did not expect '$Needle' in $Context. Output:`n$Text"
    }
}

function Assert-UserPathContains {
    param([string]$Entry, [string]$Context)
    if (-not (Test-UserPathEntry $Entry)) {
        throw "Expected User PATH entry '$Entry' in $Context."
    }
}

function Assert-UserPathNotContains {
    param([string]$Entry, [string]$Context)
    if (Test-UserPathEntry $Entry) {
        throw "Did not expect User PATH entry '$Entry' in $Context."
    }
}

function Assert-PathExists {
    param([string]$Path, [string]$Context)
    if (-not (Test-Path -LiteralPath $Path)) {
        throw "Expected path to exist in ${Context}: $Path"
    }
}

function Assert-PathMissing {
    param([string]$Path, [string]$Context)
    if (Test-Path -LiteralPath $Path) {
        throw "Expected path to be absent in ${Context}: $Path"
    }
}

function Invoke-Yawps {
    param(
        [Parameter(Mandatory = $true)]
        [string[]]$Command,
        [int[]]$ExpectedExitCodes = @(0),
        [switch]$AllowDataExit,
        [switch]$Mutation
    )
    $display = ($Command -join ' ')
    Write-Log ">>> yawps $display"
    if ($AllowDataExit) { $ExpectedExitCodes = @(0, 1) }

    $previousEap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $output = & $script:YawpsExe @Command 2>&1 | Out-String
        $exitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousEap
    }

    $trimmed = $output.TrimEnd()
    if ($trimmed -ne '') {
        Write-Host $trimmed
        $script:Results.Add($trimmed) | Out-Null
    }
    if ($ExpectedExitCodes -notcontains $exitCode) {
        throw "yawps $display failed with exit code $exitCode. Output:`n$trimmed"
    }
    if ($Mutation) {
        $script:MutationCount++
        Refresh-SessionPath
    }
    return [pscustomobject]@{
        Command = "yawps $display"
        ExitCode = $exitCode
        Output = $trimmed
    }
}

function Get-FirstNodeId {
    param([string]$Text)
    $match = [regex]::Match($Text, 'node-v[0-9]+\.[0-9]+\.[0-9]+-win-x64')
    if (-not $match.Success) { throw "Could not parse a Node.js x64 version ID from output:`n$Text" }
    return $match.Value
}

function Get-NodeIdForMajor {
    param([string]$Text, [string]$Major)
    $base = ($Major -split '\.')[0]
    $pattern = 'node-v' + [regex]::Escape($base) + '\.[0-9]+\.[0-9]+-win-x64'
    $match = [regex]::Match($Text, $pattern)
    if (-not $match.Success) { throw "Could not parse Node.js $base x64 version ID from output:`n$Text" }
    return $match.Value
}

function Get-NodeIds {
    param([string]$Text)
    $ids = @([regex]::Matches($Text, 'node-v[0-9]+\.[0-9]+\.[0-9]+-win-x64') | ForEach-Object { $_.Value } | Sort-Object -Unique)
    return $ids
}

function Resolve-LtsId {
    $remote = (Invoke-Yawps -Command @('node', 'list-remote', '--channel', 'lts', '--limit', '1')).Output
    $id = Get-FirstNodeId $remote
    $installed = (Invoke-Yawps -Command @('node', 'list')).Output
    if (-not $installed.Contains($id, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw "Resolved Node.js LTS build '$id' from list-remote was not present in 'node list' after install:`n$installed"
    }
    return $id
}

function Get-CurrentNodeId {
    param([string]$Text)
    $match = [regex]::Match($Text, 'node-v[0-9]+\.[0-9]+\.[0-9]+-win-x64')
    if ($match.Success) { return $match.Value }
    return $null
}

function Write-Summary {
    $status = if ($script:Failures.Count -eq 0) { 'PASS' } else { 'FAIL' }
    $lines = @(
        "YAWPS destructive smoke: $status",
        "Root: $script:Root",
        "Mutations: $script:MutationCount",
        "Failures: $($script:Failures.Count)"
    )
    foreach ($failure in $script:Failures) {
        $lines += "FAIL: $failure"
    }
    if ($script:SkipDrift) { $lines += 'Drift smoke skipped by -SkipDrift.' }
    if ($script:SkipYarn) { $lines += 'Yarn smoke skipped by -SkipYarn.' }
    $lines += 'GUI-only hidden Check Updates and drift dismissal are covered by renderer/unit tests and are not claimed by CLI smoke.'
    $lines += 'pnpm runtime was never invoked by this smoke script.'

    $resultsPath = Join-Path (Get-Location) 'windows-smoke-results.txt'
    $lines | Set-Content -Path $resultsPath -Encoding utf8
    if (-not [string]::IsNullOrWhiteSpace($env:GITHUB_STEP_SUMMARY)) {
        $lines | Out-File -FilePath $env:GITHUB_STEP_SUMMARY -Append -Encoding utf8
    }
    Write-Host ''
    Write-Host ($lines -join [Environment]::NewLine)
}

if (-not (Test-Path -LiteralPath $script:YawpsExe)) {
    throw "Yawps executable not found: $script:YawpsExe"
}

$envNames = @(
    'YAWPS_HOME',
    'NPM_CONFIG_PREFIX',
    'NPM_CONFIG_CACHE',
    'PNPM_HOME',
    'COREPACK_HOME',
    'YARN_CACHE_FOLDER',
    'YARN_GLOBAL_FOLDER',
    'USERPROFILE'
)
$script:OriginalUserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
try {
    $userEnvKey = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $false)
    if ($userEnvKey) {
        $script:OriginalUserPathKind = $userEnvKey.GetValueKind('Path')
        $userEnvKey.Close()
    }
} catch {
    $script:OriginalUserPathKind = $null
}
foreach ($name in $envNames) {
    $script:OriginalEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}

$exitCode = 1
try {
    $runnerTemp = if (-not [string]::IsNullOrWhiteSpace($env:RUNNER_TEMP)) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
    $script:Root = Join-Path $runnerTemp ('yawps-smoke-' + [guid]::NewGuid().ToString('N').Substring(0, 8))
    $directories = @{
        YAWPS_HOME = Join-Path $script:Root 'yawps'
        NPM_CONFIG_PREFIX = Join-Path $script:Root 'npm-prefix'
        NPM_CONFIG_CACHE = Join-Path $script:Root 'npm-cache'
        PNPM_HOME = Join-Path $script:Root 'pnpm'
        COREPACK_HOME = Join-Path $script:Root 'corepack'
        YARN_CACHE_FOLDER = Join-Path $script:Root 'yarn-cache'
        YARN_GLOBAL_FOLDER = Join-Path $script:Root 'yarn-global'
        USERPROFILE = Join-Path $script:Root 'userprofile'
    }
    New-Item -ItemType Directory -Force -Path $script:Root | Out-Null
    foreach ($name in $directories.Keys) {
        New-Item -ItemType Directory -Force -Path $directories[$name] | Out-Null
        Set-Item -Path "Env:$name" -Value $directories[$name]
    }
    Write-Log "Isolated YAWPS_HOME: $env:YAWPS_HOME"
    Write-Log "NPM_CONFIG_PREFIX: $env:NPM_CONFIG_PREFIX"
    Write-Log "PNPM_HOME: $env:PNPM_HOME"
    Write-Log "COREPACK_HOME: $env:COREPACK_HOME"

    if (-not (Test-UserPathEntry $script:PreExistingEntry)) {
        Add-UserPathEntry $script:PreExistingEntry
        $script:FakeEntryAdded = $true
    }
    Refresh-SessionPath
    Assert-UserPathContains $script:PreExistingEntry 'initial fake pre-existing PATH entry'

    $nodeRoot = Join-Path $env:YAWPS_HOME 'engines\node\current'
    $nodeExe = Join-Path $nodeRoot 'node.exe'
    $shimsDir = Join-Path $env:YAWPS_HOME 'tools\pkgman\shims'

    # 9.6 Node install, switch, current and junction/PATH checks.
    Invoke-Yawps -Command @('node', 'list-remote', '--channel', 'lts', '--limit', '5') | Out-Null
    Invoke-Yawps -Command @('node', 'install', $script:NodeLts, '--no-use') -Mutation | Out-Null
    $nodeLtsId = Resolve-LtsId
    Write-Log "Installed LTS Node ID: $nodeLtsId"
    Invoke-Yawps -Command @('node', 'use', $nodeLtsId) -Mutation | Out-Null
    $nodeCurrent = (Invoke-Yawps -Command @('node', 'current')).Output
    Assert-Contains $nodeCurrent $nodeLtsId 'node current after use'
    Assert-PathExists $nodeExe 'node current junction'
    Assert-UserPathContains $nodeRoot 'node use PATH wiring'

    $previousEap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $nodeVersion = & $nodeExe --version 2>&1 | Out-String
        $nodeVersionExit = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousEap
    }
    if ($nodeVersionExit -ne 0 -or $nodeVersion.Trim() -notmatch '^v[0-9]+\.') {
        throw "engines\node\current\node.exe --version failed: $($nodeVersion.Trim())"
    }
    Write-Log "node.exe --version: $($nodeVersion.Trim())"

    # 9.7 Update, env check, cache clean, disable/enable.
    Invoke-Yawps -Command @('node', 'update', $nodeLtsId) -Mutation | Out-Null
    $nodeCurrent = (Invoke-Yawps -Command @('node', 'current')).Output
    $nodeLtsId = Get-CurrentNodeId $nodeCurrent
    if ([string]::IsNullOrWhiteSpace($nodeLtsId)) { throw "Could not determine active Node.js ID after update:`n$nodeCurrent" }
    Invoke-Yawps -Command @('node', 'env', 'check') | Out-Null
    Invoke-Yawps -Command @('node', 'cache', 'clean') -Mutation | Out-Null
    $nodeListBeforeDisable = (Invoke-Yawps -Command @('node', 'list')).Output
    $nodeIdsBeforeDisable = Get-NodeIds $nodeListBeforeDisable
    Invoke-Yawps -Command @('node', 'disable') -Mutation | Out-Null
    Assert-UserPathNotContains $nodeRoot 'node disable PATH cleanup'
    Assert-PathMissing $nodeExe 'node disable junction cleanup'
    Invoke-Yawps -Command @('node', 'enable') -Mutation | Out-Null
    Assert-UserPathContains $nodeRoot 'node enable PATH restore'
    Assert-PathExists $nodeExe 'node enable junction restore'
    $nodeListAfterEnable = (Invoke-Yawps -Command @('node', 'list')).Output
    $nodeIdsAfterEnable = Get-NodeIds $nodeListAfterEnable
    if ($nodeIdsBeforeDisable.Count -ne $nodeIdsAfterEnable.Count -or (Compare-Object $nodeIdsBeforeDisable $nodeIdsAfterEnable)) {
        throw "Node disable/enable changed installed versions. Before: $($nodeIdsBeforeDisable -join ', '); After: $($nodeIdsAfterEnable -join ', ')"
    }

    # 9.8 npm and pnpm package operations.
    Invoke-Yawps -Command @('pkgman', 'status') | Out-Null
    Invoke-Yawps -Command @('npm', 'status') | Out-Null
    Invoke-Yawps -Command @('npm', 'packages') | Out-Null
    Invoke-Yawps -Command @('npm', 'packages', '--outdated') -AllowDataExit | Out-Null
    $reservedInstall = (Invoke-Yawps -Command @('npm', 'install', 'npm') -ExpectedExitCodes @(1)).Output
    Assert-Contains $reservedInstall 'managed by Node/Corepack' 'npm reserved-name rejection'
    $isolatedNpmrc = Join-Path $env:USERPROFILE '.npmrc'
    Set-Content -Path $isolatedNpmrc -Value "registry=https://registry.npmjs.org/`n//invalid.example/:_authToken=smoke-secret-token" -Encoding utf8
    $settingsList = (Invoke-Yawps -Command @('npm', 'settings', 'list')).Output
    Assert-NotContains $settingsList 'smoke-secret-token' 'npm settings secret masking'
    Assert-Contains $settingsList 'registry' 'npm settings list content'
    Remove-Item -LiteralPath $isolatedNpmrc -Force
    Invoke-Yawps -Command @('npm', 'install', 'typescript') -Mutation | Out-Null
    Invoke-Yawps -Command @('npm', 'rebuild') -Mutation | Out-Null
    $npmPackages = (Invoke-Yawps -Command @('npm', 'packages')).Output
    Assert-Contains $npmPackages 'typescript' 'npm packages after install'

    # Ensure Corepack exists even on Node distributions that no longer bundle it.
    Invoke-Yawps -Command @('corepack', 'status') | Out-Null
    Invoke-Yawps -Command @('corepack', 'install') -Mutation | Out-Null
    Invoke-Yawps -Command @('corepack', 'set-version', 'pnpm@latest') -Mutation | Out-Null
    Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
    Invoke-Yawps -Command @('pnpm', 'status') | Out-Null
    Invoke-Yawps -Command @('pnpm', 'packages', '--outdated') -AllowDataExit | Out-Null
    Invoke-Yawps -Command @('pnpm', 'install', 'typescript') -Mutation | Out-Null
    Invoke-Yawps -Command @('pnpm', 'reinstall', 'typescript') -Mutation | Out-Null
    Invoke-Yawps -Command @('pnpm', 'cache', 'status') | Out-Null
    Invoke-Yawps -Command @('pnpm', 'cache', 'prune') -Mutation | Out-Null
    $pnpmPackages = (Invoke-Yawps -Command @('pnpm', 'packages')).Output
    Assert-Contains $pnpmPackages 'typescript' 'pnpm packages after install'

    if (-not $script:SkipYarn) {
        # 9.9 Yarn Classic and Yarn Modern.
        # YAWPS reads the persisted Machine+User PATH, so temporarily hide runner-provided
        # Yarn executables; the YAWPS Corepack shims are then the only Yarn on PATH.
        Hide-ExternalYarn
        Invoke-Yawps -Command @('corepack', 'set-version', 'yarn@1.22.22') -Mutation | Out-Null
        Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
        $yarnClassicStatus = (Invoke-Yawps -Command @('yarn', 'status')).Output
        Assert-Contains $yarnClassicStatus 'yarn-classic' 'Yarn Classic status'
        Assert-NotContains $yarnClassicStatus 'Shadowed:' 'Yarn Classic shim shadowing'
        Invoke-Yawps -Command @('yarn', 'packages') | Out-Null
        $yarnOutdated = (Invoke-Yawps -Command @('yarn', 'packages', '--outdated') -AllowDataExit).Output
        Assert-Contains $yarnOutdated 'yarn global upgrade' 'Yarn Classic outdated guidance'
        Invoke-Yawps -Command @('yarn', 'install', 'typescript') -Mutation | Out-Null
        Invoke-Yawps -Command @('yarn', 'reinstall', 'typescript') -Mutation | Out-Null
        Invoke-Yawps -Command @('yarn', 'remove', 'typescript') -Mutation | Out-Null

        Invoke-Yawps -Command @('corepack', 'set-version', 'yarn@latest') -Mutation | Out-Null
        Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
        $yarnModernStatus = (Invoke-Yawps -Command @('yarn', 'status')).Output
        Assert-Contains $yarnModernStatus 'yarn-modern' 'Yarn Modern status'
        Assert-NotContains $yarnModernStatus 'Shadowed:' 'Yarn Modern shim shadowing'
        $yarnModernCache = (Invoke-Yawps -Command @('yarn', 'cache', 'status')).Output
        Assert-Contains $yarnModernCache 'cache' 'Yarn Modern cache status'
        Assert-NotContains $yarnModernCache 'undefined' 'Yarn Modern cache directory value'
        $yarnModernRefusal = (Invoke-Yawps -Command @('yarn', 'install', 'typescript') -ExpectedExitCodes @(1)).Output
        Assert-ContainsAny $yarnModernRefusal @('project-local', 'yarn dlx') 'Yarn Modern global install refusal'
        $yarnModernOutdated = (Invoke-Yawps -Command @('yarn', 'packages', '--outdated') -AllowDataExit).Output
        Assert-ContainsAny $yarnModernOutdated @('yarn dlx', 'not supported') 'Yarn Modern outdated guidance'
        $yarnModernCleanup = (Invoke-Yawps -Command @('yarn', 'cleanup')).Output
        Assert-ContainsAny $yarnModernCleanup @('guidance-only', 'yarn dlx') 'Yarn Modern guidance-only cleanup'
    }

    # 9.10 Corepack lifecycle.
    $corepackStatus = (Invoke-Yawps -Command @('corepack', 'status')).Output
    Assert-Contains $corepackStatus 'Source:' 'Corepack status source'
    Assert-Contains $corepackStatus 'Shims in PATH:' 'Corepack status shims PATH'
    Invoke-Yawps -Command @('corepack', 'install') -Mutation | Out-Null
    Invoke-Yawps -Command @('corepack', 'set-version', 'pnpm@latest') -Mutation | Out-Null
    Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
    Assert-UserPathContains $shimsDir 'corepack enable shims PATH'
    $corepackEnabled = (Invoke-Yawps -Command @('corepack', 'status')).Output
    Assert-Contains $corepackEnabled 'Shims in PATH:  true' 'corepack enabled status'
    Invoke-Yawps -Command @('corepack', 'disable') -Mutation | Out-Null
    Assert-UserPathNotContains $shimsDir 'corepack disable shims PATH'
    $corepackDisabled = (Invoke-Yawps -Command @('corepack', 'status')).Output
    Assert-ContainsAny $corepackDisabled @('corepack-disabled', 'Shims are not enabled') 'corepack disabled status'
    Assert-Contains $corepackDisabled 'provisioned=' 'corepack provisioned probes'
    Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
    Assert-UserPathContains $shimsDir 'corepack re-enable shims PATH'
    Invoke-Yawps -Command @('corepack', 'cache', 'clean') | Out-Null

    # 9.11 Per-manager ABI drift and repair (unless skipped).
    if (-not $script:SkipDrift) {
        Invoke-Yawps -Command @('node', 'install', $script:NodeLts, '--no-use') -Mutation | Out-Null
        $nodeLtsId = Resolve-LtsId
        Invoke-Yawps -Command @('node', 'install', $script:NodePrevious, '--no-use') -Mutation | Out-Null
        $nodeList = (Invoke-Yawps -Command @('node', 'list')).Output
        $nodePreviousId = Get-NodeIdForMajor $nodeList $script:NodePrevious
        if ($nodePreviousId -eq $nodeLtsId) {
            throw "NodePrevious '$($script:NodePrevious)' resolved to the same build as LTS ($nodeLtsId); choose a different previous major."
        }
        Invoke-Yawps -Command @('node', 'use', $nodeLtsId) -Mutation | Out-Null

        # 9.10 cache clean removed Corepack's cached managers; re-provision pnpm
        # before the drift/reinstall package operations run offline.
        Invoke-Yawps -Command @('corepack', 'set-version', 'pnpm@latest') -Mutation | Out-Null

        if (-not $script:SkipYarn) {
            Invoke-Yawps -Command @('corepack', 'set-version', 'yarn@1.22.22') -Mutation | Out-Null
            Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
        }
        Invoke-Yawps -Command @('npm', 'install', 'typescript') -Mutation | Out-Null
        Invoke-Yawps -Command @('pnpm', 'install', 'typescript') -Mutation | Out-Null
        if (-not $script:SkipYarn) {
            Invoke-Yawps -Command @('yarn', 'install', 'typescript') -Mutation | Out-Null
        }

        Invoke-Yawps -Command @('node', 'use', $nodePreviousId) -Mutation | Out-Null
        $npmDrift = (Invoke-Yawps -Command @('npm', 'status')).Output
        Assert-Contains $npmDrift 'Drift:' 'npm ABI drift'
        $pnpmDrift = (Invoke-Yawps -Command @('pnpm', 'status')).Output
        Assert-Contains $pnpmDrift 'Drift:' 'pnpm ABI drift'
        if (-not $script:SkipYarn) {
            $yarnDrift = (Invoke-Yawps -Command @('yarn', 'status')).Output
            Assert-Contains $yarnDrift 'Drift:' 'Yarn Classic ABI drift'
        }

        Invoke-Yawps -Command @('npm', 'rebuild') -Mutation | Out-Null
        Invoke-Yawps -Command @('pnpm', 'reinstall', 'typescript') -Mutation | Out-Null
        if (-not $script:SkipYarn) {
            Invoke-Yawps -Command @('yarn', 'reinstall', 'typescript') -Mutation | Out-Null
        }
        $npmDriftAfter = (Invoke-Yawps -Command @('npm', 'status')).Output
        Assert-NotContains $npmDriftAfter 'Drift:' 'npm drift repair'
        $pnpmDriftAfter = (Invoke-Yawps -Command @('pnpm', 'status')).Output
        Assert-NotContains $pnpmDriftAfter 'Drift:' 'pnpm drift repair'
        if (-not $script:SkipYarn) {
            $yarnDriftAfter = (Invoke-Yawps -Command @('yarn', 'status')).Output
            Assert-NotContains $yarnDriftAfter 'Drift:' 'Yarn Classic drift repair'

            Invoke-Yawps -Command @('corepack', 'set-version', 'yarn@latest') -Mutation | Out-Null
            Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
            $modernRepair = (Invoke-Yawps -Command @('yarn', 'reinstall', 'typescript') -ExpectedExitCodes @(1)).Output
            Assert-ContainsAny $modernRepair @('project-local', 'yarn dlx') 'Yarn Modern repair refusal'
        }
        Write-Log 'pnpm runtime was never invoked by this smoke script.'
    }

    # 9.12 Cleanup, PATH ownership, shims and warnings.
    Add-UserPathEntry $env:NPM_CONFIG_PREFIX
    Refresh-SessionPath
    $pathDisable = (Invoke-Yawps -Command @('npm', 'path', 'disable') -ExpectedExitCodes @(1)).Output
    Assert-Contains $pathDisable 'pre-existing' 'npm path disable pre-existing refusal'
    Assert-Contains $pathDisable '--force' 'npm path disable force guidance'
    Assert-UserPathContains $env:NPM_CONFIG_PREFIX 'pre-existing npm prefix before forced disable'
    Invoke-Yawps -Command @('npm', 'path', 'disable', '--force') -Mutation | Out-Null
    Assert-UserPathNotContains $env:NPM_CONFIG_PREFIX 'npm path disable --force removal'

    Add-UserPathEntry $env:NPM_CONFIG_PREFIX
    Refresh-SessionPath
    Invoke-Yawps -Command @('npm', 'path', 'enable') -Mutation | Out-Null
    $pathEnableStatus = (Invoke-Yawps -Command @('npm', 'path', 'status')).Output
    Assert-Contains $pathEnableStatus 'pre-existing' 'npm path enable pre-existing preservation'
    Invoke-Yawps -Command @('corepack', 'enable') -Mutation | Out-Null
    Assert-UserPathContains $shimsDir 'cleanup keep-shims precondition'
    Invoke-Yawps -Command @('npm', 'cleanup', '--keep-corepack-shims', '-y') -Mutation | Out-Null
    Assert-UserPathContains $shimsDir 'npm cleanup --keep-corepack-shims'

    $cleanupOutput = (Invoke-Yawps -Command @('cleanup', '--purge', '-y') -Mutation).Output
    Assert-Contains $cleanupOutput 'Warning:' 'cleanup warnings'
    Assert-Contains $cleanupOutput 'preserved pre-existing PATH entry' 'cleanup preserved pre-existing warning'
    Assert-UserPathContains $script:PreExistingEntry 'cleanup fake pre-existing PATH preservation'
    Assert-UserPathContains $env:NPM_CONFIG_PREFIX 'cleanup npm pre-existing PATH preservation'
    Assert-UserPathNotContains $shimsDir 'cleanup owned shims removal'
    Assert-PathMissing $env:YAWPS_HOME 'cleanup baseDir purge'

    Write-Log 'All destructive smoke checks completed successfully.'
    $exitCode = 0
} catch {
    $message = $_.Exception.Message
    $script:Failures.Add($message) | Out-Null
    Write-Host "FAIL: $message"
} finally {
    try { Restore-ExternalYarn } catch { Write-Host "WARN: failed to restore hidden Yarn executables: $($_.Exception.Message)" }
    if ($script:FakeEntryAdded) {
        try { Remove-UserPathEntry $script:PreExistingEntry } catch { Write-Host "WARN: failed to remove fake PATH entry: $($_.Exception.Message)" }
    }
    # Restore the original User PATH value and, where available, its registry value kind.
    # The runner is disposable; this is still best-effort rather than a registry transaction.
    try {
        if ($null -eq $script:OriginalUserPath) {
            [Environment]::SetEnvironmentVariable('Path', $null, 'User')
        } elseif ($null -ne $script:OriginalUserPathKind) {
            $userEnvKey = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
            if ($userEnvKey) {
                $userEnvKey.SetValue('Path', $script:OriginalUserPath, $script:OriginalUserPathKind)
                $userEnvKey.Close()
            } else {
                [Environment]::SetEnvironmentVariable('Path', $script:OriginalUserPath, 'User')
            }
        } else {
            [Environment]::SetEnvironmentVariable('Path', $script:OriginalUserPath, 'User')
        }
    } catch {
        Write-Host "WARN: failed to restore User PATH: $($_.Exception.Message)"
        if ($null -ne $script:OriginalUserPath) {
            [Environment]::SetEnvironmentVariable('Path', $script:OriginalUserPath, 'User')
        }
    }
    $env:PATH = $script:OriginalProcessPath
    foreach ($name in $envNames) {
        $original = $script:OriginalEnv[$name]
        if ($null -eq $original) {
            Remove-Item -Path "Env:$name" -ErrorAction SilentlyContinue
        } else {
            Set-Item -Path "Env:$name" -Value $original
        }
    }
    Write-Summary
}

if ($script:Failures.Count -gt 0) {
    exit 1
}
exit $exitCode

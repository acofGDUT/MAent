Set-StrictMode -Version Latest

$script:AgentScriptDirectory = Split-Path -Parent $PSCommandPath
$script:AgentProjectRoot = Split-Path -Parent (Split-Path -Parent $PSCommandPath)
$script:AgentRunDirectory = Join-Path $script:AgentScriptDirectory 'run'
$script:AgentPidFile = Join-Path $script:AgentRunDirectory 'local-agent.pid'

function Get-AgentContainerName {
    if ($env:CONTAINER_NAME) { return $env:CONTAINER_NAME }
    return 'agent'
}

function Test-AgentProcessAlive {
    if (-not (Test-Path -LiteralPath $script:AgentPidFile)) { return $false }
    $raw = (Get-Content -LiteralPath $script:AgentPidFile -Raw).Trim()
    $processId = 0
    if (-not [int]::TryParse($raw, [ref]$processId)) { return $false }
    return $null -ne (Get-Process -Id $processId -ErrorAction SilentlyContinue)
}

function Stop-AgentLocal {
    if (Test-AgentProcessAlive) {
        Write-Host '[agent_mutex] 停止宿主机 local-agent ...'
        & (Join-Path $script:AgentScriptDirectory 'stop_local_agent.ps1')
        if ($LASTEXITCODE -ne 0) { throw 'failed to stop local-agent' }
        return
    }
    Remove-Item -LiteralPath $script:AgentPidFile, (Join-Path $script:AgentRunDirectory 'local-agent.port') -Force -ErrorAction SilentlyContinue
}

function Test-AgentDockerRunning {
    if ($null -eq (Get-Command docker -ErrorAction SilentlyContinue)) { return $false }
    $names = @(& docker ps --format '{{.Names}}' 2>$null)
    return $names -contains (Get-AgentContainerName)
}

function Stop-AgentDocker {
    if (-not (Test-AgentDockerRunning)) { return }
    Write-Host '[agent_mutex] 停止 Docker agent 容器 ...'
    $container = Get-AgentContainerName
    $composeFile = Join-Path $script:AgentProjectRoot 'docker-compose.yml'
    $project = if ($env:COMPOSE_PROJECT_NAME) { $env:COMPOSE_PROJECT_NAME } else { 'simpleclaw' }
    $appId = @(& docker compose -f $composeFile -p $project ps --status running -q app 2>$null)
    if ($appId.Count -gt 0 -and $appId[0]) {
        & docker compose -f $composeFile -p $project stop
    } else {
        & docker stop $container 2>$null
    }
    if ($LASTEXITCODE -ne 0) { throw 'failed to stop Docker agent' }
    Write-Host '[agent_mutex] Docker agent 已停止'
}

function Prepare-AgentDocker { Stop-AgentLocal }
function Prepare-AgentLocal { Stop-AgentDocker }

function Show-AgentMutexStatus {
    $docker = if (Test-AgentDockerRunning) { 'running' } else { 'stopped' }
    $local = if (Test-AgentProcessAlive) { 'running' } else { 'stopped' }
    Write-Host "[agent_mutex] Docker agent: $docker"
    Write-Host "[agent_mutex] Local agent:  $local"
}

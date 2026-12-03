[CmdletBinding()]
param(
    [Parameter(Position = 0)]
    [ValidateSet('build', 'start', 'stop', 'restart', 'pause', 'unpause', 'status', 'logs', 'deploy', 'down', 'help')]
    [string]$Command = 'help'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$scriptDirectory = Split-Path -Parent $PSCommandPath
$projectRoot = Split-Path -Parent (Split-Path -Parent $PSCommandPath)
$composeFile = Join-Path $projectRoot 'docker-compose.yml'
$containerName = if ($env:CONTAINER_NAME) { $env:CONTAINER_NAME } else { 'agent' }
$imageName = if ($env:IMAGE_NAME) { $env:IMAGE_NAME } else { 'simpleclaw-agent' }
$tag = if ($env:TAG) { $env:TAG } else { 'latest' }
$appPort = if ($env:APP_PORT) { [int]$env:APP_PORT } else { 8000 }
$projectName = if ($env:COMPOSE_PROJECT_NAME) { $env:COMPOSE_PROJECT_NAME } else { 'simpleclaw' }

$env:COMPOSE_PROJECT_NAME = $projectName
$env:TAG = $tag
$env:APP_PORT = $appPort.ToString()
. (Join-Path $scriptDirectory 'agent_mutex.ps1')

function Invoke-Compose {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
    & docker compose -f $composeFile -p $projectName @Arguments
    if ($LASTEXITCODE -ne 0) { throw "docker compose failed: $($Arguments -join ' ')" }
}

function Require-Docker {
    if ($null -eq (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw '未找到 docker 命令；请安装并启动 Docker Desktop。'
    }
    & docker version --format '{{.Server.Version}}' 2>$null | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Docker Desktop 未运行或当前用户无权访问 Docker。' }
}

function Require-EnvironmentFile {
    if (-not (Test-Path -LiteralPath (Join-Path $projectRoot '.env'))) {
        throw "缺少 $projectRoot/.env；请先从 .env.example 创建并填写 MYSQL / VOLC / REDIS 等变量。"
    }
}

function Test-LegacyContainer {
    $names = @(& docker ps -a --format '{{.Names}}' 2>$null)
    if ($names -notcontains $containerName) { return $false }
    $project = [string](& docker inspect $containerName --format '{{ index .Config.Labels "com.docker.compose.project" }}' 2>$null)
    $project = $project.Trim()
    return [string]::IsNullOrWhiteSpace($project)
}

function Backup-LegacyContainer {
    if (-not (Test-LegacyContainer)) { return }
    $image = [string](& docker inspect $containerName --format '{{.Config.Image}}' 2>$null)
    $image = $image.Trim()
    if (-not $image) { $image = 'unknown' }
    $backup = "$containerName-backup-$(Get-Date -Format 'yyyyMMddHHmmss')"
    Write-Host "[docker_agent] 检测到非 compose 管理的旧容器 $containerName (image=$image)"
    & docker stop $containerName 2>$null | Out-Null
    & docker rename $containerName $backup
    if ($LASTEXITCODE -ne 0) { throw "cannot rename legacy container to $backup" }
    Write-Host "[docker_agent] 旧容器已备份为 $backup"
}

function Test-Health {
    try {
        $response = Invoke-WebRequest -UseBasicParsing -Uri "http://127.0.0.1:$appPort/health" -TimeoutSec 2
        return $response.StatusCode -ge 200 -and $response.StatusCode -lt 300
    } catch { return $false }
}

function Wait-Healthy {
    Write-Host "[docker_agent] 等待健康检查 http://127.0.0.1:$appPort/health ..."
    for ($attempt = 0; $attempt -lt 60; $attempt++) {
        if (Test-Health) {
            Write-Host '[docker_agent] 启动成功'
            Invoke-Compose ps
            return
        }
        Start-Sleep -Seconds 2
    }
    Invoke-Compose ps
    throw '健康检查超时，请执行 .\script\windows\docker_agent.ps1 logs 查看日志。'
}

function Show-Usage {
    @'
用法: .\script\windows\docker_agent.ps1 <command>
命令: build, start, stop, restart, pause, unpause, status, logs, deploy, down
可选环境变量: APP_PORT, TAG, IMAGE_NAME, CONTAINER_NAME, COMPOSE_PROJECT_NAME, TAIL
'@ | Write-Host
}

if ($Command -eq 'help') { Show-Usage; exit 0 }
Require-Docker
switch ($Command) {
    'build' {
        Require-EnvironmentFile; Write-Host "[docker_agent] 构建镜像 ${imageName}:${tag} ..."; Invoke-Compose build app
    }
    'start' {
        Require-EnvironmentFile; Prepare-AgentDocker; Invoke-Compose build app; Backup-LegacyContainer; Invoke-Compose up -d; Wait-Healthy
    }
    'stop' { Invoke-Compose stop; Write-Host '[docker_agent] 已停止' }
    'restart' { Prepare-AgentDocker; Invoke-Compose restart; Wait-Healthy }
    'pause' { Invoke-Compose pause; Write-Host '[docker_agent] 已暂停' }
    'unpause' { Invoke-Compose unpause; Write-Host '[docker_agent] 已恢复' }
    'status' {
        Show-AgentMutexStatus; Write-Host '---'; Invoke-Compose ps
        Write-Host '---'; if (Test-Health) { Write-Host "health:$appPort OK" } else { Write-Host "health:$appPort FAIL" }
    }
    'logs' { Invoke-Compose logs -f --tail $(if ($env:TAIL) { $env:TAIL } else { '100' }) app }
    'deploy' {
        Require-EnvironmentFile; Prepare-AgentDocker; Invoke-Compose build app; Backup-LegacyContainer; Invoke-Compose up -d --force-recreate; Wait-Healthy
    }
    'down' { Invoke-Compose down; Write-Host '[docker_agent] 已移除' }
    default { Show-Usage }
}

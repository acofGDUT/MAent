[CmdletBinding()]
param(
    [Parameter(Position = 0)]
    [int]$Port = 0
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$scriptDirectory = Split-Path -Parent $PSCommandPath
$projectRoot = Split-Path -Parent (Split-Path -Parent $PSCommandPath)
$runDirectory = Join-Path $scriptDirectory 'run'
$pidFile = Join-Path $runDirectory 'local-agent.pid'
$portFile = Join-Path $runDirectory 'local-agent.port'
$logDirectory = Join-Path (Join-Path $runDirectory 'logs') (Get-Date -Format 'yyyy-MM-dd')
$stdoutLog = Join-Path $logDirectory 'local-agent.stdout.log'
$stderrLog = Join-Path $logDirectory 'local-agent.stderr.log'
$envFile = Join-Path $projectRoot '.env'

if ($Port -eq 0) { $Port = if ($env:LOCAL_AGENT_PORT) { [int]$env:LOCAL_AGENT_PORT } else { 8000 } }

. (Join-Path $scriptDirectory 'agent_mutex.ps1')

function Test-PortInUse {
    $listener = Get-Command Get-NetTCPConnection -ErrorAction SilentlyContinue
    if ($listener) {
        return $null -ne (Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1)
    }
    return $null -ne ((netstat -ano -p tcp) | Select-String -Pattern (':{0}\s+.*LISTENING' -f $Port) | Select-Object -First 1)
}

function Import-DotEnv {
    param([string]$Path)
    foreach ($line in Get-Content -LiteralPath $Path) {
        $text = $line.Trim()
        if (-not $text -or $text.StartsWith('#')) { continue }
        if ($text.StartsWith('export ')) { $text = $text.Substring(7).TrimStart() }
        $separator = $text.IndexOf('=')
        if ($separator -le 0) { throw "invalid .env line: $line" }
        $name = $text.Substring(0, $separator).Trim()
        $value = $text.Substring($separator + 1).Trim()
        if ($value.Length -ge 2 -and (($value.StartsWith('"') -and $value.EndsWith('"')) -or ($value.StartsWith("'") -and $value.EndsWith("'")))) {
            $value = $value.Substring(1, $value.Length - 2)
        }
        [Environment]::SetEnvironmentVariable($name, $value, 'Process')
    }
}

New-Item -ItemType Directory -Path $runDirectory, $logDirectory -Force | Out-Null
Prepare-AgentLocal

if (Test-AgentProcessAlive) {
    $existingPort = if (Test-Path -LiteralPath $portFile) { (Get-Content -LiteralPath $portFile -Raw).Trim() } else { '?' }
    throw "local-agent 已在运行：port=$existingPort。请先执行 .\script\windows\stop_local_agent.ps1"
}
Remove-Item -LiteralPath $pidFile, $portFile -Force -ErrorAction SilentlyContinue

if (Test-PortInUse) { throw "端口 $Port 已被占用，请换端口或先释放。" }

if (-not (Test-Path -LiteralPath $envFile)) {
    $dockerEnv = if (Get-Command docker -ErrorAction SilentlyContinue) { @(& docker ps --format '{{.Names}}' 2>$null) } else { @() }
    if ($dockerEnv -contains 'agent') {
        & docker exec agent cat /app/.env | Set-Content -LiteralPath $envFile -Encoding utf8
        (Get-Content -LiteralPath $envFile -Raw).Replace('REDIS_URL=redis://redis:', 'REDIS_URL=redis://127.0.0.1:') | Set-Content -LiteralPath $envFile -Encoding utf8
    } else {
        throw "缺少 $envFile，且找不到 Docker 容器 agent 用于复制配置。请从 .env.example 创建它。"
    }
}

$python = if ($env:PYTHON) { $env:PYTHON } elseif (Test-Path -LiteralPath (Join-Path $projectRoot '.venv\Scripts\python.exe')) { Join-Path $projectRoot '.venv\Scripts\python.exe' } elseif (Get-Command python -ErrorAction SilentlyContinue) { (Get-Command python).Source } elseif (Get-Command py -ErrorAction SilentlyContinue) { (Get-Command py).Source } else { throw '未找到 Python 3。' }
$venvPython = Join-Path $projectRoot '.venv\Scripts\python.exe'
if (-not (Test-Path -LiteralPath $venvPython)) {
    Write-Host '[start_local_agent] 创建虚拟环境 .venv 并安装依赖...'
    & $python -m venv (Join-Path $projectRoot '.venv')
    if ($LASTEXITCODE -ne 0) { throw '创建 Python 虚拟环境失败。' }
    & (Join-Path $projectRoot '.venv\Scripts\pip.exe') install -r (Join-Path $projectRoot 'requirements.txt') -q
    if ($LASTEXITCODE -ne 0) { throw '安装 Python 依赖失败。' }
    $python = $venvPython
}

Import-DotEnv $envFile
Write-Host "[start_local_agent] Python: $python"
Write-Host "[start_local_agent] 项目: $projectRoot"
Write-Host "[start_local_agent] 端口: $Port"
Write-Host "[start_local_agent] 日志: $stdoutLog / $stderrLog"

$process = Start-Process -FilePath $python -ArgumentList @('-m', 'uvicorn', 'Mojing.api.server:app', '--host', '0.0.0.0', '--port', $Port, '--log-level', 'info') -WorkingDirectory $projectRoot -RedirectStandardOutput $stdoutLog -RedirectStandardError $stderrLog -PassThru
$process.Id | Set-Content -LiteralPath $pidFile -NoNewline
$Port | Set-Content -LiteralPath $portFile -NoNewline

for ($attempt = 0; $attempt -lt 30; $attempt++) {
    try {
        $response = Invoke-WebRequest -UseBasicParsing -Uri "http://127.0.0.1:$Port/health" -TimeoutSec 2
        if ($response.StatusCode -ge 200 -and $response.StatusCode -lt 300) {
            Write-Host "[start_local_agent] 启动成功 pid=$($process.Id)"
            Write-Host "[start_local_agent] health: http://127.0.0.1:$Port/health"
            exit 0
        }
    } catch { }
    if ($process.HasExited) {
        Get-Content -LiteralPath $stderrLog -Tail 30 -ErrorAction SilentlyContinue | Write-Error
        Remove-Item -LiteralPath $pidFile -Force -ErrorAction SilentlyContinue
        throw 'local-agent 启动后立即退出。'
    }
    Start-Sleep -Seconds 1
}

Write-Warning "健康检查超时，进程可能仍在启动。请查看 $stdoutLog 和 $stderrLog"

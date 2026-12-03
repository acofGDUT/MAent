[CmdletBinding()]
param()

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$scriptDirectory = Split-Path -Parent $PSCommandPath
$runDirectory = Join-Path $scriptDirectory 'run'
$pidFile = Join-Path $runDirectory 'local-agent.pid'
$portFile = Join-Path $runDirectory 'local-agent.port'

if (-not (Test-Path -LiteralPath $pidFile)) {
    Write-Host '[stop_local_agent] 无 PID 文件，视为未运行'
    return
}

$raw = (Get-Content -LiteralPath $pidFile -Raw).Trim()
$processId = 0
if (-not [int]::TryParse($raw, [ref]$processId)) {
    Remove-Item -LiteralPath $pidFile, $portFile -Force -ErrorAction SilentlyContinue
    Write-Host '[stop_local_agent] PID 文件无效，已清理'
    return
}

$process = Get-Process -Id $processId -ErrorAction SilentlyContinue
if ($null -eq $process) {
    Remove-Item -LiteralPath $pidFile, $portFile -Force -ErrorAction SilentlyContinue
    Write-Host "[stop_local_agent] 进程 $processId 已不存在，已清理 PID 文件"
    return
}

Write-Host "[stop_local_agent] 停止 pid=$processId ..."
Stop-Process -Id $processId -ErrorAction Stop
for ($attempt = 0; $attempt -lt 30; $attempt++) {
    Start-Sleep -Seconds 1
    if ($null -eq (Get-Process -Id $processId -ErrorAction SilentlyContinue)) {
        Remove-Item -LiteralPath $pidFile, $portFile -Force -ErrorAction SilentlyContinue
        Write-Host '[stop_local_agent] 已停止'
        return
    }
}

Write-Host '[stop_local_agent] 超时，强制停止 ...'
Stop-Process -Id $processId -Force -ErrorAction SilentlyContinue
Remove-Item -LiteralPath $pidFile, $portFile -Force -ErrorAction SilentlyContinue
Write-Host '[stop_local_agent] 已强制停止'

$ErrorActionPreference = 'Stop'
$runtime = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) 'GoPractice\PostgreSQL17'
$runtime = (New-Object -ComObject Scripting.FileSystemObject).GetFolder($runtime).ShortPath
$control = Join-Path $runtime 'pgsql\bin\pg_ctl.exe'
$data = Join-Path $runtime 'data'
if (-not (Test-Path -LiteralPath $control) -or -not (Test-Path -LiteralPath (Join-Path $data 'PG_VERSION'))) {
    throw 'Локальная учебная установка PostgreSQL пока не настроена.'
}
& $control -D $data status
if ($LASTEXITCODE -ne 0) {
    & $control -D $data -l (Join-Path $runtime 'server.log') -o '-h 127.0.0.1 -p 55432' -w -t 30 start
    if ($LASTEXITCODE -ne 0) { throw 'PostgreSQL не запущен. Проверьте server.log в папке установки.' }
}

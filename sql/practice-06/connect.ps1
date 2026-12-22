# Аргументы передаются непосредственно в psql, например: -f sql/practice-06/03_select.sql
$ErrorActionPreference = 'Stop'
$runtime = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) 'GoPractice\PostgreSQL17'
$runtime = (New-Object -ComObject Scripting.FileSystemObject).GetFolder($runtime).ShortPath
$client = Join-Path $runtime 'pgsql\bin\psql.exe'
if (-not (Test-Path -LiteralPath $client)) { throw 'Не найдена локальная учебная установка PostgreSQL.' }
$oldPassFile = $env:PGPASSFILE
$oldEncoding = $env:PGCLIENTENCODING
$oldConsoleEncoding = [Console]::OutputEncoding
try {
    [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
    $env:PGPASSFILE = Join-Path $runtime 'pgpass.conf'
    $env:PGCLIENTENCODING = 'UTF8'
    & $client -X -w -v ON_ERROR_STOP=1 -h 127.0.0.1 -p 55432 -U student -d tasks_lab @args
    $resultCode = $LASTEXITCODE
} finally {
    $env:PGPASSFILE = $oldPassFile
    $env:PGCLIENTENCODING = $oldEncoding
    [Console]::OutputEncoding = $oldConsoleEncoding
}
exit $resultCode

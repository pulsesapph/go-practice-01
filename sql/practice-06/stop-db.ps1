$ErrorActionPreference = 'Stop'
$runtime = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) 'GoPractice\PostgreSQL17'
$runtime = (New-Object -ComObject Scripting.FileSystemObject).GetFolder($runtime).ShortPath
& (Join-Path $runtime 'pgsql\bin\pg_ctl.exe') -D (Join-Path $runtime 'data') -m fast -w stop
if ($LASTEXITCODE -ne 0) { throw 'Не удалось остановить учебный PostgreSQL.' }

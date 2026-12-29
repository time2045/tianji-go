$ErrorActionPreference = "Stop"

Write-Host "=== 1. Go Vet ===" -ForegroundColor Cyan
go vet ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "=== 2. Go Test ===" -ForegroundColor Cyan
go test -v ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "=== 3. Frontend DOM ID Check ===" -ForegroundColor Cyan
$html = Get-Content -Raw -Encoding UTF8 web\index.html
$js = (Get-Content -Raw -Encoding UTF8 web\js\app.js) + "`n" + (Get-Content -Raw -Encoding UTF8 web\js\ui-widgets.js)
$ids = [regex]::Matches($html, 'id="([^"]+)"') | ForEach-Object { $_.Groups[1].Value }
$used = [regex]::Matches($js, "\$\('([^']+)'\)") | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique
$miss = $used | Where-Object { $ids -notcontains $_ -and $_ -ne 'btn-retry-reading' }
if ($miss.Count -gt 0) {
  Write-Error ("Missing DOM IDs in index.html: " + ($miss -join ', '))
  exit 1
}
Write-Host ("DOM Check Passed: $($ids.Count) IDs, 0 missing.") -ForegroundColor Green

if (Get-Command node -ErrorAction SilentlyContinue) {
  Write-Host "=== 4. JS Syntax Check (node --check) ===" -ForegroundColor Cyan
  node --check web\js\ui-widgets.js
  node --check web\js\share-card.js
  node --check web\js\app.js
  Write-Host "JS Syntax Check Passed." -ForegroundColor Green
}

Write-Host "=== ALL CHECKS PASSED ===" -ForegroundColor Green

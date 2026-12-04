# Qalqon — Windows integratsion testi (GitHub Actions windows-latest, administrator)
param([string]$Exe = ".\qalqon.exe")
$ErrorActionPreference = 'Continue'
$script:fail = 0
$PIN = 'Test-2026x'
function Ok($cond, $msg) {
  if ($cond) { Write-Host "PASS: $msg" } else { Write-Host "::error::FAIL: $msg"; $script:fail++ }
}
function Api($method, $path, $body, $session) {
  $h = @{ 'X-Qalqon' = '1' }
  try {
    $p = @{ Uri = "http://127.0.0.1:47800$path"; Method = $method; Headers = $h; UseBasicParsing = $true; WebSession = $session; ContentType = 'application/json' }
    if ($body) { $p.Body = ($body | ConvertTo-Json -Depth 10 -Compress) }
    $r = Invoke-WebRequest @p
    return @{ code = [int]$r.StatusCode; body = $r.Content }
  } catch {
    $code = 0; if ($_.Exception.Response) { $code = [int]$_.Exception.Response.StatusCode }
    return @{ code = $code; body = "$_" }
  }
}
function Resolve($name, $server) {
  try {
    if ($server) { return Resolve-DnsName $name -Type A -Server $server -DnsOnly -QuickTimeout -ErrorAction Stop }
    Clear-DnsClientCache
    return Resolve-DnsName $name -Type A -DnsOnly -ErrorAction Stop
  } catch { return $null }
}
function IPs($r) { @($r | Where-Object { $_.Type -eq 'A' } | ForEach-Object { $_.IPAddress }) }

Write-Host "== Boshlang'ich holat"
$before = Get-DnsClientServerAddress -AddressFamily IPv4 | Where-Object { $_.ServerAddresses.Count -gt 0 } | Select-Object InterfaceAlias, ServerAddresses
$before | Format-Table | Out-String | Write-Host
$me = Get-Process -Id $PID
Write-Host "Test jarayoni sessiyasi: $($me.SessionId)"

Write-Host "== O'rnatish (noto'g'ri PIN rad etilishi)"
& $Exe install --pin 123 2>&1 | Write-Host
Ok ($LASTEXITCODE -ne 0) "oddiy/qisqa PIN rad etildi"

Write-Host "== O'rnatish"
$sw = [Diagnostics.Stopwatch]::StartNew()
& $Exe install --pin $PIN --child "Test bola" 2>&1 | Write-Host
Ok ($LASTEXITCODE -eq 0) "install exit code 0 ($($sw.Elapsed.TotalSeconds)s)"
Start-Sleep -Seconds 6
$svc = Get-Service Qalqon -ErrorAction SilentlyContinue
Ok ($svc -and $svc.Status -eq 'Running') "xizmat ishlayapti"
Ok ((Get-CimInstance Win32_Service -Filter "Name='Qalqon'").StartMode -eq 'Auto') "avtomatik ishga tushadi"
Ok (Test-Path "$env:ProgramFiles\Qalqon\qalqon.exe") "exe Program Files'da"
$acl = (Get-Acl "$env:ProgramData\Qalqon").Access | ForEach-Object { $_.IdentityReference.Value }
Write-Host "Data ACL: $($acl -join ', ')"
Ok (-not ($acl | Where-Object { $_ -match 'Users|Everyone|Authenticated' })) "ma'lumotlar papkasi oddiy foydalanuvchilarga yopiq"

Write-Host "== DNS sozlamalari"
Start-Sleep -Seconds 4
$after = Get-DnsClientServerAddress -AddressFamily IPv4 | Where-Object { $_.ServerAddresses.Count -gt 0 -and $_.InterfaceAlias -notmatch 'Loopback' }
$after | Format-Table InterfaceAlias, ServerAddresses | Out-String | Write-Host
Ok (@($after | Where-Object { $_.ServerAddresses -notcontains '127.0.0.1' }).Count -eq 0) "barcha adapterlar 127.0.0.1 ga yo'naltirilgan"

Write-Host "== DNS filtr"
$r = Resolve 'example.com' '127.0.0.1'
Ok ((IPs $r).Count -gt 0 -and (IPs $r)[0] -ne '0.0.0.0') "ruxsat etilgan sayt ochiladi: example.com -> $((IPs $r) -join ',')"
$r = Resolve 'www.pornhub.com' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "18+ sayt bloklandi"
$r = Resolve 'mostbet.com' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "bukmeker bloklandi"
$r = Resolve 'uz-1xbet-zerkalo.com' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "1xbet oynasi (kalit so'z) bloklandi"
$r = Resolve 'nordvpn.com' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "VPN sayti bloklandi"
$r = Resolve 'dns.google' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "Google DoH bloklandi"
$r = Resolve 'www.google.com' '127.0.0.1'
$cn = @($r | Where-Object { $_.Type -eq 'CNAME' } | ForEach-Object { $_.NameHost })
Ok ($cn -contains 'forcesafesearch.google.com') "Google SafeSearch majburiy (CNAME: $($cn -join ','))"
$r = Resolve 'www.google.fr' '127.0.0.1'
$cn = @($r | Where-Object { $_.Type -eq 'CNAME' } | ForEach-Object { $_.NameHost })
Ok ($cn -contains 'forcesafesearch.google.com') "boshqa davlat Google domeni ham SafeSearch (google.fr)"
$r = Resolve 'www.youtube.com' '127.0.0.1'
$cn = @($r | Where-Object { $_.Type -eq 'CNAME' } | ForEach-Object { $_.NameHost })
Ok ($cn -contains 'restrictmoderate.youtube.com') "YouTube cheklangan rejim (CNAME: $($cn -join ','))"
$r = Resolve 'www.pornhub.com' $null
Ok ((IPs $r) -contains '0.0.0.0') "tizim resolveri ham filtrdan o'tadi"
try { $t = Resolve-DnsName -Name use-application-dns.net -Server 127.0.0.1 -DnsOnly -ErrorAction Stop; Ok $false "Firefox canary NXDOMAIN" } catch { Ok ($_.Exception.Message -match 'not exist|DNS name does not exist|9003') "Firefox canary NXDOMAIN" }

Write-Host "== Aylanib o'tishdan himoya"
$r = Resolve 'example.com' '8.8.8.8'
Ok ($null -eq $r) "tashqi DNS (8.8.8.8:53) yopiq"
$tcp = Test-NetConnection 1.1.1.1 -Port 443 -WarningAction SilentlyContinue -InformationLevel Quiet
Ok (-not $tcp) "ochiq DoH serveri (1.1.1.1:443) yopiq"
$fam = Test-NetConnection 1.1.1.3 -Port 443 -WarningAction SilentlyContinue -InformationLevel Quiet
Ok $fam "oilaviy DoH (1.1.1.3:443) ochiq"
$chrome = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Google\Chrome' -ErrorAction SilentlyContinue
Ok ($chrome.DnsOverHttpsMode -eq 'off' -and $chrome.IncognitoModeAvailability -eq 1) "Chrome: Secure DNS va inkognito o'chirilgan"
$edge = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -ErrorAction SilentlyContinue
Ok ($edge.InPrivateModeAvailability -eq 1) "Edge: InPrivate o'chirilgan"
$ff = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Mozilla\Firefox\DNSOverHTTPS' -ErrorAction SilentlyContinue
Ok ($ff.Enabled -eq 0 -and $ff.Locked -eq 1) "Firefox: DoH o'chirilgan va qulflangan"
Ok ($chrome.ProxyMode -eq 'direct' -and $edge.ProxyMode -eq 'direct') "Chrome/Edge: proksi o'rnatib bo'lmaydi"
$ffp = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Mozilla\Firefox\Proxy' -ErrorAction SilentlyContinue
Ok ($ffp.Mode -eq 'none' -and $ffp.Locked -eq 1) "Firefox: proksi qulflangan"
$wp = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\CurrentVersion\Internet Settings' -ErrorAction SilentlyContinue
Ok ($wp.ProxySettingsPerUser -eq 0) "Windows proksi: foydalanuvchi o'zgartira olmaydi"
$acl = (Get-Acl "$env:ProgramData\Qalqon\state.json").Access | ForEach-Object { $_.IdentityReference.Value }
Ok (($acl -match 'SYSTEM') -and -not ($acl -match 'Users|Everyone')) "ma'lumot fayllari ham yopiq va xizmatga o'qiladi"
Ok (Test-Path 'HKLM:\SYSTEM\CurrentControlSet\Control\SafeBoot\Minimal\Qalqon') "Safe Mode'da ham ishlaydi"

Write-Host "== Ota-ona paneli xavfsizligi"
$x = Api GET '/api/session' $null $null
Ok ($x.code -eq 200) "panel javob beradi"
try { $e = Invoke-WebRequest -Uri 'http://127.0.0.1:47800/api/session' -Headers @{ Host = 'evil.example' } -UseBasicParsing; $code = [int]$e.StatusCode } catch { $code = [int]$_.Exception.Response.StatusCode }
Ok ($code -eq 403) "begona Host (DNS rebinding) rad etildi ($code)"
$x = Api GET '/api/status' $null $null
Ok ($x.code -eq 401) "kirishsiz status yopiq"
$x = Api POST '/api/login' @{ pin = 'wrong-pin' } $null
Ok ($x.code -eq 401) "noto'g'ri PIN rad etildi"
try { $e = Invoke-WebRequest -Uri 'http://127.0.0.1:47800/api/login' -Method POST -Body '{"pin":"x"}' -ContentType 'application/json' -UseBasicParsing; $code = [int]$e.StatusCode } catch { $code = [int]$_.Exception.Response.StatusCode }
Ok ($code -eq 403) "CSRF sarlavhasisiz so'rov rad etildi ($code)"
$sess = New-Object Microsoft.PowerShell.Commands.WebRequestSession
$x = Api POST '/api/login' @{ pin = $PIN } $sess
Ok ($x.code -eq 200) "to'g'ri PIN bilan kirish"
$x = Api GET '/api/status' $null $sess
Ok ($x.code -eq 200) "status olindi"
$st = $x.body | ConvertFrom-Json
Ok ($st.config.childName -eq 'Test bola') "bola ismi saqlangan"
Write-Host "Ogohlantirishlar: $($st.warnings -join ' | ')"

Write-Host "== Sozlamalarni o'zgartirish"
$cfg = $st.config
$cfg.web.block = @('example.org')
$cfg.apps.rules = @(@{ name = 'Test ilova'; match = 'qtestapp.exe'; limit = 0 })
$cfg.apps.blockGames = $true
$cfg.protection.enforceAdmins = $true  # CI administrator sifatida ishlaydi
$x = Api PUT '/api/config' $cfg $sess
Ok ($x.code -eq 200) "sozlama saqlandi ($($x.body.Substring(0, [Math]::Min(120, $x.body.Length))))"
Start-Sleep -Seconds 1
$r = Resolve 'www.example.org' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "yangi qo'shilgan sayt darhol bloklandi"
$bad = $st.config; $bad.limits.daily = @(-5, 0, 0, 0, 0, 0, 0)
$x = Api PUT '/api/config' $bad $sess
Ok ($x.code -eq 400) "noto'g'ri sozlama rad etildi"

Write-Host "== Ilovani bloklash"
function TryRun($path, $label) {
  New-Item -ItemType Directory -Force -Path (Split-Path $path) | Out-Null
  Copy-Item "$env:SystemRoot\System32\PING.EXE" $path -Force
  $p = Start-Process $path -ArgumentList '-n','60','127.0.0.1' -PassThru -WindowStyle Hidden
  Start-Sleep -Seconds 6
  $alive = Get-Process -Id $p.Id -ErrorAction SilentlyContinue
  if ($alive) { Stop-Process -Id $p.Id -Force }
  Ok ($null -eq $alive) "$label avtomatik yopildi (sessiya $($me.SessionId))"
}
if ($me.SessionId -eq 0) {
  Write-Host "::warning::Test sessiya 0 da — ilova bloklash testlari o'tkazib yuborildi"
} else {
  TryRun "$env:TEMP\qt\qtestapp.exe" "ota-ona bloklagan ilova"
  TryRun "$env:LOCALAPPDATA\Roblox\Versions\v1\svchost.exe" "svchost.exe deb qayta nomlangan o'yin"
  TryRun "$env:TEMP\qt\opera.exe" "nazoratsiz brauzer (Opera)"
  TryRun "$env:TEMP\qt\v2rayN.exe" "VPN ilovasi (v2rayN)"
  # nazorat: oddiy ilova yopilmasligi kerak
  Copy-Item "$env:SystemRoot\System32\PING.EXE" "$env:TEMP\qt\homework.exe" -Force
  $p = Start-Process "$env:TEMP\qt\homework.exe" -ArgumentList '-n','60','127.0.0.1' -PassThru -WindowStyle Hidden
  Start-Sleep -Seconds 6
  Ok ($null -ne (Get-Process -Id $p.Id -ErrorAction SilentlyContinue)) "oddiy ilova yopilmadi"
  Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
}

Write-Host "== Pipe himoyasi"
try {
  $pc = New-Object System.IO.Pipes.NamedPipeClientStream('.', 'qalqon-helper', [System.IO.Pipes.PipeDirection]::InOut)
  $pc.Connect(3000)
  $bytes = [Text.Encoding]::UTF8.GetBytes('{"type":"request","minutes":60,"reason":"soxta"}')
  try { $pc.Write($bytes, 0, $bytes.Length); $buf = New-Object byte[] 4096; $n = $pc.Read($buf, 0, 4096) } catch { $n = 0 }
  $pc.Dispose()
  Ok ($n -eq 0) "begona jarayon pipe orqali so'rov yubora olmaydi"
} catch { Ok $true "begona jarayon pipe'ga ulana olmadi" }
$st2 = (Api GET '/api/status' $null $sess).body | ConvertFrom-Json
Ok (@($st2.requests | Where-Object { $_.reason -eq 'soxta' }).Count -eq 0) "soxta so'rov yaratilmadi"

Write-Host "== Qulflash"
$x = Api POST '/api/action' @{ action = 'lock' } $sess
$st = (Api GET '/api/status' $null $sess).body | ConvertFrom-Json
Ok ($st.status.locked -eq $true -and $st.status.reason -eq 'paused') "kompyuter qulflandi"
Start-Sleep -Seconds 20
$helpers = @(Get-Process qalqon -ErrorAction SilentlyContinue | Where-Object { $_.SessionId -ne 0 })
Write-Host "Yordamchi jarayonlar: $($helpers.Count) (sessiyalar: $(($helpers | ForEach-Object SessionId) -join ','))"
if ($helpers.Count -gt 0) {
  $h = $helpers[0]
  try { Stop-Process -Id $h.Id -Force -ErrorAction Stop; $killed = $true } catch { $killed = $false; Write-Host "Kill xatosi: $_" }
  Write-Host "Administrator yordamchini to'xtata oldimi: $killed (oddiy foydalanuvchi to'xtata olmaydi — DACL)"
}
$x = Api POST '/api/action' @{ action = 'unlock' } $sess
$x = Api POST '/api/action' @{ action = 'bonus'; minutes = 30 } $sess
Ok ($x.code -eq 200) "bonus vaqt berildi"
$st = (Api GET '/api/status' $null $sess).body | ConvertFrom-Json
Ok ($st.usage.bonus -eq 30) "bonus hisobga olindi"

Write-Host "== Xizmatni qayta tiklash (crash)"
$p = Get-CimInstance Win32_Service -Filter "Name='Qalqon'"
Stop-Process -Id $p.ProcessId -Force
Start-Sleep -Seconds 8
Ok ((Get-Service Qalqon).Status -eq 'Running') "xizmat o'ldirilgandan keyin avtomatik qayta ishga tushdi"
$r = Resolve 'www.pornhub.com' '127.0.0.1'
Ok ((IPs $r) -contains '0.0.0.0') "qayta ishga tushgandan keyin filtr ishlayapti"
$x = Api GET '/api/status' $null $sess
Ok ($x.code -eq 401) "qayta ishga tushgandan keyin eski sessiya yaroqsiz"

Write-Host "== O'chirish"
& $Exe uninstall --pin 'wrong-pin-1' 2>&1 | Write-Host
Ok ($LASTEXITCODE -ne 0) "noto'g'ri PIN bilan o'chirib bo'lmaydi"
Ok ((Get-Service Qalqon -ErrorAction SilentlyContinue).Status -eq 'Running') "xizmat hali ishlayapti"
& $Exe uninstall --pin $PIN 2>&1 | Write-Host
Ok ($LASTEXITCODE -eq 0) "to'g'ri PIN bilan o'chirildi"
for ($i = 0; $i -lt 30 -and (Test-Path "$env:ProgramFiles\Qalqon"); $i++) { Start-Sleep -Seconds 1 }
Ok ($null -eq (Get-Service Qalqon -ErrorAction SilentlyContinue)) "xizmat o'chirildi"
$after = Get-DnsClientServerAddress -AddressFamily IPv4 | Where-Object { $_.InterfaceAlias -notmatch 'Loopback' }
$after | Format-Table InterfaceAlias, ServerAddresses | Out-String | Write-Host
Ok (@($after | Where-Object { $_.ServerAddresses -contains '127.0.0.1' }).Count -eq 0) "DNS asl holiga qaytdi"
Ok (-not (Get-NetFirewallRule -DisplayName 'Qalqon*' -ErrorAction SilentlyContinue)) "firewall qoidalari o'chirildi"
$chrome = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Google\Chrome' -ErrorAction SilentlyContinue
Ok (-not $chrome.DnsOverHttpsMode -and -not $chrome.ProxyMode) "brauzer siyosatlari olib tashlandi"
$wp = Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\CurrentVersion\Internet Settings' -ErrorAction SilentlyContinue
Ok ($null -eq $wp.ProxySettingsPerUser) "Windows proksi siyosati olib tashlandi"
Ok (-not (Test-Path 'HKLM:\SYSTEM\CurrentControlSet\Control\SafeBoot\Minimal\Qalqon')) "SafeBoot yozuvi olib tashlandi"
Ok (-not (Test-Path "$env:ProgramData\Qalqon")) "ma'lumotlar o'chirildi"
Ok (-not (Test-Path "$env:ProgramFiles\Qalqon")) "dastur papkasi o'chirildi"
$r = Resolve 'example.com' $null
Ok ((IPs $r).Count -gt 0) "o'chirilgandan keyin internet ishlayapti"

if ($script:fail -gt 0) { Write-Host "::error::$($script:fail) ta test muvaffaqiyatsiz"; exit 1 }
Write-Host "Barcha integratsion testlar muvaffaqiyatli"
exit 0

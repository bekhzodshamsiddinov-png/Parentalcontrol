param([string]$Exe = ".\qalqon.exe", [string]$Out = "overlay.png")
$p = Start-Process $Exe -ArgumentList 'helper-demo' -PassThru
Start-Sleep -Seconds 4
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$b = [System.Windows.Forms.SystemInformation]::VirtualScreen
$bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
$g = [System.Drawing.Graphics]::FromImage($bmp)
$g.CopyFromScreen($b.Left, $b.Top, 0, 0, $bmp.Size)
$bmp.Save($Out, [System.Drawing.Imaging.ImageFormat]::Png)
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Write-Host "Screenshot: $Out ($($b.Width)x$($b.Height)), helper session $($p.SessionId)"

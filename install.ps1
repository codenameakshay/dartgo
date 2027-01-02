# Install the latest dartgo release, or the tag in DARTGO_VERSION, into DARTGO_BIN
# (default %LOCALAPPDATA%\Programs\dartgo), and put that folder on the user's PATH.
#   irm https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.ps1 | iex
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue'
  $repo = 'codenameakshay/dartgo'
  $bin = if ($env:DARTGO_BIN) { $env:DARTGO_BIN } else { Join-Path $env:LOCALAPPDATA 'Programs\dartgo' }
  $arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
  $base = if ($env:DARTGO_VERSION) { "https://github.com/$repo/releases/download/$env:DARTGO_VERSION" } else { "https://github.com/$repo/releases/latest/download" }
  $dir = "dartgo-windows-$arch"
  $name = "$dir.tar.gz"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    Invoke-WebRequest -UseBasicParsing "$base/$name" -OutFile "$tmp\$name"
    Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile "$tmp\checksums.txt"
    $want = (Select-String -Path "$tmp\checksums.txt" -Pattern " $([regex]::Escape($name))$").Line.Split(' ')[0]
    if ((Get-FileHash "$tmp\$name" -Algorithm SHA256).Hash -ne $want) { throw "checksum of $name does not match" }
    & "$env:SystemRoot\System32\tar.exe" -xzf "$tmp\$name" -C $tmp
    if ($LASTEXITCODE) { throw "could not unpack $name" }
    New-Item -ItemType Directory -Force $bin | Out-Null
    Move-Item -Force "$tmp\$dir\dartgo.exe" "$bin\dartgo.exe"
  } finally { Remove-Item -Recurse -Force $tmp }
  "installed $(& "$bin\dartgo.exe" --version) to $bin\dartgo.exe"
  # Read and write the value as it is stored: it can hold names such as %USERPROFILE%.
  $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
  $path = $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
  if (($path -split ';') -notcontains $bin) {
    $key.SetValue('Path', (@($path.TrimEnd(';'), $bin) -ne '' -join ';'), 'ExpandString')
    [Environment]::SetEnvironmentVariable('DARTGO_INSTALL', $null, 'User') # tells Windows that the variables changed
    "added $bin to your PATH: open a new terminal to use dartgo"
  }
  $key.Close()
}

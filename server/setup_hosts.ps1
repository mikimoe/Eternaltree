# Eternal Tree private server hosts configuration
# Run as Administrator to enable/disable client redirect to private server.

$hostsFile = "$env:SystemRoot\System32\drivers\etc\hosts"
$marker = "# eternaltree-ps"
$domains = @(
    "l1-prod-static.yjzs.orlesh.com"
    "l2-prod-static.yjzs.orlesh.com"
    "l3-prod-static.yjzs.orlesh.com"
    "l1-prod-version.yjzs.orlesh.com"
    "l1-prod-patch.yjzs.orlesh.com"
    "pserver.api.orlesh.com"
)

function Enable-Hosts {
    $content = Get-Content $hostsFile -ErrorAction SilentlyContinue
    $changed = $false
    foreach ($d in $domains) {
        $line = "127.0.0.1 $d $marker"
        if ($content -notcontains $line) {
            Add-Content $hostsFile $line
            $changed = $true
            Write-Host "Added: $line"
        }
    }
    if ($changed) { Write-Host "Hosts configured. Client will connect to private server." }
    else { Write-Host "Hosts already configured." }
}

function Disable-Hosts {
    $content = Get-Content $hostsFile -ErrorAction SilentlyContinue
    $filtered = $content | Where-Object { $_ -notmatch $marker }
    Set-Content $hostsFile $filtered
    Write-Host "Hosts entries removed. Client will connect to official server."
}

$action = if ($args[0]) { $args[0] } else { "status" }

switch ($action.ToLower()) {
    "on" { Enable-Hosts }
    "off" { Disable-Hosts }
    "status" {
        $content = Get-Content $hostsFile -ErrorAction SilentlyContinue
        $found = $content | Where-Object { $_ -match $marker }
        if ($found) {
            Write-Host "Private server redirect is ENABLED:"
            $found | ForEach-Object { Write-Host "  $_" }
        } else {
            Write-Host "Private server redirect is DISABLED."
        }
    }
    default {
        Write-Host "Usage: .\setup_hosts.ps1 [on|off|status]"
        Write-Host "  on     - Redirect client to private server (requires Admin)"
        Write-Host "  off    - Remove redirect (requires Admin)"
        Write-Host "  status - Show current status"
    }
}

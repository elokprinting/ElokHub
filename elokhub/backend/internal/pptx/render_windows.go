//go:build windows

package pptx

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// RenderPPTXSlidesToPNG invokes local Windows PowerPoint COM automation (hidden/windowless)
// to export every slide at 1920x1080 PNG so imported decks appear 100% identical to PowerPoint.
func RenderPPTXSlidesToPNG(pptxBytes []byte, outDir string) (int, error) {
	if len(pptxBytes) == 0 || outDir == "" {
		return 0, fmt.Errorf("empty input or output directory")
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return 0, err
	}

	tmpDir, err := os.MkdirTemp("", "elokhub-ppt-render-*")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmpDir)

	inFile := filepath.Join(tmpDir, "deck.pptx")
	if err := os.WriteFile(inFile, pptxBytes, 0644); err != nil {
		return 0, err
	}

	absOut, err := filepath.Abs(outDir)
	if err != nil {
		return 0, err
	}
	absIn, err := filepath.Abs(inFile)
	if err != nil {
		return 0, err
	}

	psScript := fmt.Sprintf(`
$ErrorActionPreference = 'Stop'
$ppt = $null
$pres = $null
$initialCount = 0
try {
  $ppt = New-Object -ComObject PowerPoint.Application
  try { $initialCount = $ppt.Presentations.Count } catch { $initialCount = 0 }
  $pres = $ppt.Presentations.Open(%q, $true, $true, $false)
  $count = $pres.Slides.Count
  for ($i = 1; $i -le $count; $i++) {
    $slide = $pres.Slides.Item($i)
    $dst = Join-Path %q ("render_{0:D3}.png" -f $i)
    $slide.Export($dst, "PNG", 1920, 1080)
  }
  Write-Output ("OK:" + $count)
} finally {
  if ($pres -ne $null) { try { $pres.Close() } catch {} }
  if ($ppt -ne $null -and $initialCount -eq 0) { try { $ppt.Quit() } catch {} }
}
`, absIn, absOut)

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("powerpoint export failed: %v (%s)", err, string(out))
	}

	matches, _ := filepath.Glob(filepath.Join(absOut, "render_*.png"))
	return len(matches), nil
}

//go:build !windows

package pptx

import "fmt"

// RenderPPTXSlidesToPNG is only available on Windows hosts with PowerPoint desktop COM automation.
func RenderPPTXSlidesToPNG(pptxBytes []byte, outDir string) (int, error) {
	return 0, fmt.Errorf("powerpoint COM render unavailable on non-Windows OS")
}

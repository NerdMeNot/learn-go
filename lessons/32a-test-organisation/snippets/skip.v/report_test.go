package report

import (
	"os/exec"
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	if got := Words("one two  three"); got != 3 {
		t.Errorf("Words = %d, want 3", got)
	}
}

func TestWordsHuge(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: builds a 10-million-word text; skipped with -short")
	}
	if got := Words(strings.Repeat("go ", 10_000_000)); got != 10_000_000 {
		t.Errorf("Words = %d, want 10000000", got)
	}
}

func TestPDFExport(t *testing.T) {
	path, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skipf("needs pdftotext on the PATH: %v", err)
	}
	t.Log("would check the PDF with", path)
}

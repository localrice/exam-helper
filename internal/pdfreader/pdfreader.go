package pdfreader

import (
	"os/exec"
	"strings"
)

func ExtractText(pdfPath string) (string, error) {
	cmd := exec.Command("pdftotext", pdfPath, "-")

	out, err := cmd.Output()

	if err != nil {
		return "", err
	}

	text := strings.TrimSpace(string(out))

	return text, nil
}

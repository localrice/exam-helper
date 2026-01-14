package main

import (
	"exam-partner/internal/gemini"
	"exam-partner/internal/pdfreader"
	"exam-partner/internal/prompt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.LoadHTMLGlob("templates/*")

	r.POST("/generate", generateHandler)

	r.Static("/static", "./static")
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "mainpage.html", nil)
	})
	r.GET("/paper", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	r.Run()
}

func generateHandler(c *gin.Context) {
	form, err := c.MultipartForm()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid multipart form",
		})
		return
	}

	pyqFiles := form.File["pyqs"]

	if len(pyqFiles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "pyq PDFS are required",
		})
		return
	}

	tmpDir := "temporary_pdfs"

	os.MkdirAll(tmpDir, 0755)

	var pyqText string

	for _, file := range pyqFiles {
		text, err := saveAndExtract(c, file, tmpDir)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		pyqText += "\n\n" + text
	}

	finalPrompt := prompt.BuildExamPrompt(pyqText)

	questions, err := gemini.GeneratePaper(finalPrompt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"questions": questions,
	})
}

func saveAndExtract(
	c *gin.Context,
	file *multipart.FileHeader,
	tmpDir string,
) (string, error) {

	dst := filepath.Join(tmpDir, file.Filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		return "", err
	}

	text, err := pdfreader.ExtractText(dst)
	if err != nil {
		return "", err
	}

	_ = os.Remove(dst)
	return text, nil
}

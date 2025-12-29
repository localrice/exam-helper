package gemini

import (
	"context"
	"errors"

	"google.golang.org/genai"
)

func GeneratePaper(prompt string) (string, error) {
	ctx := context.Background()

	// The client gets the API key from the environment variable `GEMINI_API_KEY`.
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		return "", err
	}

	result, err := client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return "", err
	}

	text := result.Text()
	println(text)
	if text == "" {
		return "", errors.New("empty response from gemini")
	}

	return text, nil
}

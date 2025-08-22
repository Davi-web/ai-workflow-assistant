package utils

import (
	"context"
	"os"

	"github.com/sashabaranov/go-openai"
)

func SummarizeDiff(diff string) (string, error) {
	var openaiKey = os.Getenv("OPENAI_API_KEY")

	client := openai.NewClient(openaiKey)
	ctx := context.Background()

	prompt := `You are an AI assistant summarizing GitHub pull requests for non-technical stakeholders.
Please structure your summary like this:

Title: <one line summary>
Summary: <brief, non-technical description>
Changes:
- <list the technical changes>
Impact: <describe affected parts>
Action Required: <what reviewers or team members should do>

Here is the PR diff:
` + diff

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.3,
	})
	if err != nil {
		return "", err
	}

	return resp.Choices[0].Message.Content, nil
}

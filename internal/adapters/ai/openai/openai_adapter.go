package openai

import (
	"context"

	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"ws.com/internal/core/ports"
)

type OpenAIAdapter struct {
	client openai.Client
}

func NewOpenAIAdapter(apiKey string) *OpenAIAdapter {
	return &OpenAIAdapter{
		client: openai.NewClient(option.WithAPIKey(apiKey)),
	}
}

func (a *OpenAIAdapter) StreamCompletionMessages(
	ctx context.Context,
	messages []ports.Message,
	onToken func(string),
) (string, error) {
	var formatted []openai.ChatCompletionMessageParamUnion

	for _, msg := range messages {
		formatted = append(formatted, openai.UserMessage(msg.Content))
	}

	stream := a.client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Messages: formatted,
		Seed:     openai.Int(0),
		Model:    openai.ChatModelGPT4o,
	})

	acc := openai.ChatCompletionAccumulator{}

	for stream.Next() {
		chunk := stream.Current()
		acc.AddChunk(chunk)

		if content, ok := acc.JustFinishedContent(); ok {
			println("Content stream finished:", content)
		}

		// if using tool calls
		if tool, ok := acc.JustFinishedToolCall(); ok {
			println("Tool call stream finished:", tool.Index, tool.Name, tool.Arguments)
		}

		if refusal, ok := acc.JustFinishedRefusal(); ok {
			println("Refusal stream finished:", refusal)
		}

		if len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			println(content)
			onToken(content)
		}
	}

	if stream.Err() != nil {
		return "", stream.Err()
	}

	completeMessage := acc.Choices[0].Message.Content
	println("mensagem ccompleta: " + completeMessage)

	return completeMessage, nil
}

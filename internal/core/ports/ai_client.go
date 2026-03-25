package ports

import "context"

type AIClient interface {
	StreamCompletionMessages(ctx context.Context, messages []Message, onToken func(string)) (string, error)
}

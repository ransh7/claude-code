package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))
	messages := []openai.ChatCompletionMessageParamUnion{
		{
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(prompt),
				},
			},
		},
	}
	tools := []openai.ChatCompletionToolUnionParam{
		openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
			Name:        "Read",
			Description: openai.String("Read and return the contents of a file"),
			Parameters: openai.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"file_path": map[string]any{
						"type":        "string",
						"description": "The path to the file to read",
					},
				},
				"required": []string{"file_path"},
			},
		}),
	}
	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    "anthropic/claude-haiku-4.5",
				Messages: messages,
				Tools:    tools,
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}
		messages = append(messages, resp.Choices[0].Message.ToParam())
		toolCalls := resp.Choices[0].Message.ToolCalls
		if len(toolCalls) == 0 {
			fmt.Print(resp.Choices[0].Message.Content)
			os.Exit(0)
		}
		for _, toolCall := range toolCalls {
			if toolCall.Function.Name == "Read" {
				result := read(toolCall.Function.Arguments)
				messages = append(messages, openai.ToolMessage(result, toolCall.ID))
			}
		}
		if resp.Choices[0].FinishReason == "stop" {
			os.Exit(0)
		}
	}

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	// fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")
}

func read(params string) string {
	type Params struct {
		FilePath string `json:"file_path"`
	}
	var p Params
	json.Unmarshal([]byte(params), &p)
	file, _ := os.Open(p.FilePath)
	defer file.Close()

	var result string
	buffer := make([]byte, 1024) // 1KB chunk
	for {
		n, err := file.Read(buffer)
		if err == io.EOF {
			break
		}
		result += string(buffer[:n])
	}
	return result
}

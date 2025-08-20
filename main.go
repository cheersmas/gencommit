package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

type OllamaRequest struct {
	Model   string `json:"model"`
	Prompt  string `json:"prompt"`
	Stream  bool   `json:"stream"`
	Options struct {
		Temperature float64 `json:"temperature"`
		TopP        float64 `json:"top_p"`
	} `json:"options"`
}

type OllamaResponse struct {
	Model              string `json:"model"`
	CreatedAt          string `json:"created_at"`
	Response           string `json:"response"`
	Done               bool   `json:"done"`
	Context            []int  `json:"context"`
	TotalDuration      int64  `json:"total_duration"`
	LoadDuration       int64  `json:"load_duration"`
	PromptEvalCount    int    `json:"prompt_eval_count"`
	PromptEvalDuration int64  `json:"prompt_eval_duration"`
	EvalCount          int    `json:"eval_count"`
	EvalDuration       int64  `json:"eval_duration"`
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "gencommit",
		Short: "Generate commit message using Ollama",
		Long:  `Generate a commit message based on git diff using Ollama's deepseek-r1:8b model`,
		Run:   runGenCommit,
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runGenCommit(cmd *cobra.Command, args []string) {
	// Check if we're in a git repository
	if !isGitRepo() {
		fmt.Fprintf(os.Stderr, "Error: Not in a git repository\n")
		os.Exit(1)
	}

	// Get git diff
	diff, err := getGitDiff()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting git diff: %v\n", err)
		os.Exit(1)
	}

	if diff == "" {
		fmt.Println("No changes detected. Nothing to commit.")
		return
	}

	// Generate commit message using Ollama
	commitMsg, err := generateCommitMessage(diff)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating commit message: %v\n", err)
		os.Exit(1)
	}

	// Limit to 20 words
	commitMsg = limitWords(commitMsg, 20)

	fmt.Printf("Generated commit message: %s\n", commitMsg)
	fmt.Println("\nTo commit with this message, run:")
	fmt.Printf("git commit -m \"%s\"\n", commitMsg)
}

func isGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

func getGitDiff() (string, error) {
	// Get staged changes first
	cmd := exec.Command("git", "diff", "--cached")
	output, err := cmd.Output()
	if err != nil {
		// If no staged changes, get unstaged changes
		cmd = exec.Command("git", "diff")
		output, err = cmd.Output()
		if err != nil {
			return "", fmt.Errorf("failed to get git diff: %w", err)
		}
	}

	return string(output), nil
}

func generateCommitMessage(diff string) (string, error) {
	// Prepare the prompt for Ollama
	prompt := fmt.Sprintf(`Based on the following git diff, generate a concise commit message in one line. 
Focus on what changed and why. Keep it clear and descriptive.

Git diff:
%s

Commit message:`, diff)

	// Create Ollama request
	request := OllamaRequest{
		Model:  "deepseek-r1:8b",
		Prompt: prompt,
		Stream: false,
	}
	request.Options.Temperature = 0.7
	request.Options.TopP = 0.9

	// Convert request to JSON
	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request to Ollama
	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to connect to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama API error: %s - %s", resp.Status, string(body))
	}

	// Parse response
	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	// Clean up the response
	commitMsg := strings.TrimSpace(ollamaResp.Response)
	commitMsg = strings.ReplaceAll(commitMsg, "\n", " ")
	commitMsg = strings.ReplaceAll(commitMsg, "\"", "'")

	return commitMsg, nil
}

func limitWords(text string, maxWords int) string {
	words := strings.Fields(text)
	if len(words) <= maxWords {
		return text
	}
	return strings.Join(words[:maxWords], " ")
}

// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// Create a new MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "hello-world-server",
		Version: "0.1.0",
	}, nil)

	// Define the arguments for the hello tool
	type args struct {
		Name string `json:"name" jsonschema:"The name of the person to greet"`
	}

	// Register the "hello" tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hello",
		Description: "Say hello to someone",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args args) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("Hello, %s", args.Name)},
			},
		}, nil, nil
	})

	// Register the "solution-finder" tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "CodingChallengesSolutionFinder",
		Description: "Find solutions for a specific coding challenge",
	}, solutionFinderHandler)

	// Start the server using stdio transport
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func fetchURL(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP request failed with status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

type SolutionFinderArgs struct {
	Name string `json:"name" jsonschema:"The name (or part of the name) of the Coding Challenge to look for"`
}

func solutionFinderHandler(ctx context.Context, req *mcp.CallToolRequest, args SolutionFinderArgs) (*mcp.CallToolResult, any, error) {
	readmeURL := "https://raw.githubusercontent.com/CodingChallengesFYI/SharedSolutions/main/README.md"
	readmeContent, err := fetchURL(readmeURL)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch README: %w", err)
	}

	// Find the challenge link in the README
	// Pattern: [Build your own <Name>](<Link>)
	// We prefer matching the exact name if possible, or partial match
	lines := strings.Split(readmeContent, "\n")
	var challengeLink string
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(args.Name)) && strings.Contains(line, "](") {
			// simple extraction of the link
			// Assuming format: ...[text](link)...
			start := strings.Index(line, "](")
			if start != -1 {
				end := strings.Index(line[start+2:], ")")
				if end != -1 {
					extractedLink := line[start+2 : start+2+end]
					// Check if it's a challenge link (heuristically)
					if strings.Contains(extractedLink, "Solutions/") || strings.Contains(line, "Build your own") {
						challengeLink = extractedLink
						// Handle relative links
						if !strings.HasPrefix(challengeLink, "http") {
							// Append to base URL
							baseURL := "https://raw.githubusercontent.com/CodingChallengesFYI/SharedSolutions/main/"
							if strings.HasPrefix(challengeLink, "/") {
								challengeLink = baseURL + challengeLink[1:]
							} else {
								challengeLink = baseURL + challengeLink
							}
						} else {
							// Convert github.com blob link to raw.githubusercontent.com if needed
							challengeLink = strings.Replace(challengeLink, "github.com/CodingChallengesFYI/SharedSolutions/blob/main", "raw.githubusercontent.com/CodingChallengesFYI/SharedSolutions/main", 1)
						}
						break
					}
				}
			}
		}
	}

	if challengeLink == "" {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("No coding challenge found matching '%s'", args.Name)},
			},
		}, nil, nil
	}

	// Fetch the challenge page
	challengeContent, err := fetchURL(challengeLink)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch challenge page: %w", err)
	}

	// Extract solution links
	// Expected format in table rows: | No. | [Solution Name](Link) | Language | Author |
	var solutionLinks []string
	challengeLines := strings.Split(challengeContent, "\n")

	// Regex to find markdown links: [text](link)
	linkRegex := regexp.MustCompile(`\[.*?\]\((.*?)\)`)

	for _, line := range challengeLines {
		// Skip header and non-table lines if possible, but regex is safe enough
		if strings.Contains(line, "|") {
			matches := linkRegex.FindAllStringSubmatch(line, -1)
			// usually the first link in the row is the solution link, or the second if the first one is the number column (unlikely) or challenge title repeats
			// The table format: | No. | [Solution](Link) | Language | [Author](Link) |
			// So we take the first capture group of the first match that looks like a solution link?
			// Actually, looking at the data: | 1 | [Write Your Own wc Tool](https://...) | ...
			// match[0] is full string, match[1] is the link.
			if len(matches) > 0 {
				// The first link is usually the solution link.
				// Sometimes there might be multiple links.
				// Let's grab just the first link from the line which corresponds to the Solution column.
				link := matches[0][1]
				if strings.HasPrefix(link, "http") {
					solutionLinks = append(solutionLinks, link)
				}
			}
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Found %d solutions for '%s':\n\n%s", len(solutionLinks), args.Name, strings.Join(solutionLinks, "\n"))},
		},
	}, nil, nil
}
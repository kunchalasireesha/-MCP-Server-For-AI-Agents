package main

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSolutionFinder(t *testing.T) {
	// This test hits the real network, which is generally not recommended for unit tests,
	// but serves the purpose of "testing it" as requested without complex mocking setup.
	// ideally we would mock fetchURL.

	args := SolutionFinderArgs{
		Name: "wc",
	}

	result, _, err := solutionFinderHandler(context.Background(), &mcp.CallToolRequest{}, args)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result.Content) == 0 {
		t.Fatal("Expected content, got empty")
	}

	textContent, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatal("Expected TextContent")
	}

	if !strings.Contains(textContent.Text, "Found") {
		t.Errorf("Expected result to contain 'Found', got: %s", textContent.Text)
	}
	
	// Check for a known domain that should be present in solutions for wc
	if !strings.Contains(textContent.Text, "http") {
		t.Errorf("Expected result to contain links (http), got: %s", textContent.Text)
	}
}

func TestSolutionFinderNotFound(t *testing.T) {
	args := SolutionFinderArgs{
		Name: "nonexistentchallengexyz",
	}

	result, _, err := solutionFinderHandler(context.Background(), &mcp.CallToolRequest{}, args)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	textContent, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatal("Expected TextContent")
	}

	if !strings.Contains(textContent.Text, "No coding challenge found") {
		t.Errorf("Expected result to confirm not found, got: %s", textContent.Text)
	}
}

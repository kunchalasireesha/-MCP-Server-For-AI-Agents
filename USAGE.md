# MCP Server Usage Guide

This guide explains how to add your MCP server to Claude Desktop and use the CodingChallengesSolutionFinder tool.

## What This Server Does

This MCP server provides two tools:

1. **hello** - A simple greeting tool that says hello to someone
2. **CodingChallengesSolutionFinder** - Finds solutions for coding challenges from the [CodingChallengesFYI](https://github.com/CodingChallengesFYI/SharedSolutions) repository

## Adding to Claude Desktop

### Step 1: Locate Your Configuration File

The Claude Desktop configuration file is located at:
```
~/Library/Application Support/Claude/claude_desktop_config.json
```

### Step 2: Add Your MCP Server

Open the configuration file and add your server to the `mcpServers` section:

```json
{
  "mcpServers": {
    "coding-challenges": {
      "command": "go",
      "args": [
        "run",
        "/Users/sireeshakunchala/Documents/Projects/-MCP-Server-For-AI-Agents/main.go"
      ]
    }
  }
}
```

**Note:** Make sure Go is in your PATH. If you're using a shell configuration file (like `~/.zshrc`), ensure it exports the Go path.

### Step 3: Restart Claude Desktop

After updating the configuration, completely quit and restart Claude Desktop for the changes to take effect.

## Using the Solution Finder Tool

Once configured, you can ask Claude to find solutions for coding challenges:

### Example Queries

1. **Find solutions for the "wc" challenge:**
   ```
   Use the CodingChallengesSolutionFinder tool to find solutions for "wc"
   ```

2. **Find solutions for "JSON Parser":**
   ```
   Find solutions for the JSON Parser coding challenge
   ```

3. **Find solutions for "Redis":**
   ```
   Show me solutions for the Redis coding challenge
   ```

### What You'll Get

The tool will return:
- The number of solutions found
- Links to each solution (typically GitHub repositories)
- Solutions are from the CodingChallengesFYI community

## Troubleshooting

### Server Not Appearing in Claude

1. Check that the configuration file is valid JSON
2. Verify the path to `main.go` is correct
3. Ensure Go is installed and in your PATH
4. Check Claude Desktop logs for errors

### No Solutions Found

If the tool returns "No coding challenge found matching...", try:
- Using a shorter or more specific name (e.g., "wc" instead of "word count")
- Checking the [CodingChallengesFYI repository](https://github.com/CodingChallengesFYI/SharedSolutions) for the exact challenge name

## Testing Without Claude Desktop

You can also test the server using the MCP Inspector:

```bash
npx -y @modelcontextprotocol/inspector go run main.go
```

Then open `http://localhost:6274` in your browser to interact with the tools.

---
title: Claude Code Plugin
description: Install and configure grepai as a Claude Code plugin with MCP server, skills, and agents
---

# Claude Code Plugin

grepai integrates seamlessly with [Claude Code](https://docs.anthropic.com/en/docs/claude-code) as a plugin, providing semantic code search and call graph tracing directly within your AI coding sessions.

## Features

The Claude Code plugin provides:

- **MCP Server** - Native tool integration via Model Context Protocol
- **Skills** - Semantic search skill that guides Claude to use grepai
- **Agents** - Deep exploration subagent for complex codebase analysis
- **Commands** - Slash commands for issue workflow and PR review

## Quick Installation

### Option 1: Plugin Install Command (Recommended)

```bash
# Install for current project
grepai plugin-install

# Install globally for all projects
grepai plugin-install --global

# Install with search reminder hook
grepai plugin-install --with-hook
```

### Option 2: Agent Setup Command

```bash
# Configure agent files (CLAUDE.md, etc.) with grepai instructions
grepai agent-setup

# Also create deep-explore subagent
grepai agent-setup --with-subagent

# Also register MCP server
grepai agent-setup --with-mcp
```

### Option 3: Manual MCP Registration

```bash
# Register grepai MCP server with Claude Code
claude mcp add grepai -- grepai mcp-serve
```

## MCP Tools

Once installed, Claude Code has access to these tools:

| Tool | Description |
|------|-------------|
| `grepai_search` | Semantic code search with natural language queries |
| `grepai_trace_callers` | Find all functions that call a specific symbol |
| `grepai_trace_callees` | Find all functions called by a specific symbol |
| `grepai_trace_graph` | Build a complete call graph around a symbol |
| `grepai_index_status` | Check index health and statistics |

### Example Tool Usage

Claude Code can use these tools directly:

```
User: "Find where user authentication is handled"
Claude: [Uses grepai_search with query "user authentication handling"]

User: "What functions call validateToken?"
Claude: [Uses grepai_trace_callers with symbol "validateToken"]
```

## Skills

### grepai Skill

Located at `.claude/skills/grepai/SKILL.md`, this skill teaches Claude when and how to use grepai for semantic code exploration.

The skill is automatically activated when:
- User asks to find code by intent
- User wants to understand what code does
- User asks to explore functionality
- Claude needs to understand code relationships

## Agents

### deep-explore Agent

Located at `.claude/agents/deep-explore.md`, this specialized agent provides deep codebase exploration capabilities.

Invoke it when you need:
- Comprehensive code architecture analysis
- Finding implementations by intent
- Analyzing function relationships
- Exploring unfamiliar code areas

```
User: Use deep-explore to understand how the indexing system works
```

## Commands

### /work-issue

Complete issue implementation workflow:
1. Fetches issue details from GitHub
2. Creates feature branch
3. Plans and implements changes
4. Tests locally with actual CLI binary
5. Creates PR and monitors CI
6. Merges and creates release

```
/work-issue 42
```

### /review-pr

Pull request review workflow:
1. Analyzes PR changes
2. Checks CI status
3. Reviews code quality
4. Merges with proper squash

```
/review-pr 123
```

## Plugin Structure

```
.claude/
├── plugin.json          # Plugin manifest
├── settings.json        # Permissions and hooks
├── skills/
│   └── grepai/
│       └── SKILL.md     # Semantic search skill
├── agents/
│   └── deep-explore.md  # Exploration agent
└── commands/
    ├── work-issue.md    # Issue workflow
    └── review-pr.md     # PR review workflow
```

## Configuration

### Settings

The `.claude/settings.json` file configures permissions and hooks:

```json
{
  "permissions": {
    "allow": [
      "Bash(grepai:*)",
      "mcp__grepai__*"
    ]
  }
}
```

### Hooks (Optional)

Enable search reminders to suggest grepai when using Grep/Glob:

```bash
grepai plugin-install --with-hook
```

This adds a PostToolUse hook that reminds users about semantic search.

## Prerequisites

1. **grepai installed and in PATH**
   ```bash
   # macOS/Linux
   brew install yoanbernabeu/tap/grepai

   # or from source
   go install github.com/yoanbernabeu/grepai@latest
   ```

2. **Index built**
   ```bash
   grepai init
   grepai watch
   ```

3. **Claude Code installed**
   ```bash
   # Follow installation at https://docs.anthropic.com/en/docs/claude-code
   ```

## Troubleshooting

### MCP server not working

1. Check if grepai is in PATH:
   ```bash
   which grepai
   ```

2. Verify MCP registration:
   ```bash
   claude mcp list
   ```

3. Check index status:
   ```bash
   grepai status
   ```

### Tools not appearing

1. Restart Claude Code session
2. Ensure the index is built (`grepai watch`)
3. Check embedder is running (Ollama/OpenAI)

### Search returns no results

1. Verify index has content:
   ```bash
   grepai status
   ```

2. Check query language (use English for best results)

3. Ensure embedder is accessible:
   ```bash
   grepai search "test query"
   ```

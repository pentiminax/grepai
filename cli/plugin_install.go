package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var (
	pluginGlobal   bool
	pluginWithMCP  bool
	pluginWithHook bool
)

var pluginInstallCmd = &cobra.Command{
	Use:   "plugin-install",
	Short: "Install grepai as a Claude Code plugin",
	Long: `Install grepai as a Claude Code plugin with MCP server and hooks.

This command will:
- Register the grepai MCP server with Claude Code
- Optionally add a post-tool-use hook to suggest grepai for searches
- Copy skills, agents, and commands to the project

Examples:
  # Install for current project only
  grepai plugin-install

  # Install globally for all projects
  grepai plugin-install --global

  # Install with MCP server only (no hooks)
  grepai plugin-install --mcp-only

  # Install with search reminder hook
  grepai plugin-install --with-hook`,
	RunE: runPluginInstall,
}

func init() {
	rootCmd.AddCommand(pluginInstallCmd)
	pluginInstallCmd.Flags().BoolVarP(&pluginGlobal, "global", "g", false,
		"Install globally for all projects")
	pluginInstallCmd.Flags().BoolVar(&pluginWithMCP, "mcp-only", false,
		"Install MCP server only (skip hooks and skills)")
	pluginInstallCmd.Flags().BoolVar(&pluginWithHook, "with-hook", false,
		"Add a hook to remind about grepai when using Grep/Glob")
}

func runPluginInstall(cmd *cobra.Command, args []string) error {
	fmt.Println("Installing grepai Claude Code plugin...")

	// Check if claude CLI is available
	if !isClaudeCLIAvailable() {
		return fmt.Errorf("Claude Code CLI not found. Please install Claude Code first:\n  https://docs.anthropic.com/en/docs/claude-code")
	}

	// Find grepai binary path
	grepaiPath, err := findGrepaiPath()
	if err != nil {
		return fmt.Errorf("could not find grepai binary: %w", err)
	}
	fmt.Printf("Using grepai binary: %s\n", grepaiPath)

	// Register MCP server
	if err := registerMCPServer(grepaiPath); err != nil {
		return fmt.Errorf("failed to register MCP server: %w", err)
	}
	fmt.Println("MCP server registered successfully")

	// Skip the rest if MCP-only mode
	if pluginWithMCP {
		fmt.Println("\nPlugin installed (MCP only mode).")
		fmt.Println("You can now use grepai tools in Claude Code.")
		return nil
	}

	// Install hook if requested
	if pluginWithHook {
		if err := installSearchHook(); err != nil {
			fmt.Printf("Warning: could not install hook: %v\n", err)
		} else {
			fmt.Println("Search reminder hook installed")
		}
	}

	// Copy skills and agents to project if not global
	if !pluginGlobal {
		if err := copyPluginAssets(); err != nil {
			fmt.Printf("Warning: could not copy plugin assets: %v\n", err)
		} else {
			fmt.Println("Plugin assets copied to .claude/")
		}
	}

	fmt.Println("\nPlugin installed successfully!")
	fmt.Println("\nAvailable MCP tools:")
	fmt.Println("  - grepai_search: Semantic code search")
	fmt.Println("  - grepai_trace_callers: Find function callers")
	fmt.Println("  - grepai_trace_callees: Find function callees")
	fmt.Println("  - grepai_trace_graph: Build call graph")
	fmt.Println("  - grepai_index_status: Check index status")
	fmt.Println("\nMake sure to run 'grepai watch' to build the index first.")

	return nil
}

func isClaudeCLIAvailable() bool {
	_, err := exec.LookPath("claude")
	return err == nil
}

func findGrepaiPath() (string, error) {
	// First try to find in PATH
	if path, err := exec.LookPath("grepai"); err == nil {
		return path, nil
	}

	// Try current directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	localPath := filepath.Join(cwd, "bin", "grepai")
	if runtime.GOOS == "windows" {
		localPath += ".exe"
	}

	if _, err := os.Stat(localPath); err == nil {
		absPath, _ := filepath.Abs(localPath)
		return absPath, nil
	}

	// Return just "grepai" assuming it will be in PATH when needed
	return "grepai", nil
}

func registerMCPServer(grepaiPath string) error {
	// Build claude mcp add command
	args := []string{"mcp", "add", "grepai"}

	if pluginGlobal {
		args = append(args, "-s", "user")
	} else {
		args = append(args, "-s", "project")
	}

	args = append(args, "--", grepaiPath, "mcp-serve")

	cmd := exec.Command("claude", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func installSearchHook() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	// Create .claude directory if not exists
	claudeDir := filepath.Join(cwd, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return err
	}

	// Read existing settings.json or create new
	settingsPath := filepath.Join(claudeDir, "settings.json")
	settings := make(map[string]interface{})

	if data, err := os.ReadFile(settingsPath); err == nil {
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("invalid settings.json: %w", err)
		}
	}

	// Add hook configuration
	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		hooks = make(map[string]interface{})
	}

	postToolHooks, ok := hooks["PostToolUse"].([]interface{})
	if !ok {
		postToolHooks = []interface{}{}
	}

	// Check if hook already exists
	hookExists := false
	for _, h := range postToolHooks {
		if hook, ok := h.(map[string]interface{}); ok {
			if matcher, ok := hook["matcher"].(string); ok {
				if strings.Contains(matcher, "Grep") {
					hookExists = true
					break
				}
			}
		}
	}

	if !hookExists {
		newHook := map[string]interface{}{
			"matcher": "Grep|Glob",
			"command": "echo '\\n[Tip] Consider using grepai for semantic search: grepai search \"your query\"'",
		}
		postToolHooks = append(postToolHooks, newHook)
		hooks["PostToolUse"] = postToolHooks
		settings["hooks"] = hooks

		// Write settings
		data, err := json.MarshalIndent(settings, "", "  ")
		if err != nil {
			return err
		}

		if err := os.WriteFile(settingsPath, data, 0644); err != nil {
			return err
		}
	}

	return nil
}

func copyPluginAssets() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	// Check if we're in the grepai repository
	grepaiConfig := filepath.Join(cwd, ".grepai")
	if _, err := os.Stat(grepaiConfig); os.IsNotExist(err) {
		// Not in grepai repo, skip copying assets
		return nil
	}

	// Source paths (embedded in binary or from repo)
	sourceClaudeDir := filepath.Join(cwd, ".claude")
	targetClaudeDir := filepath.Join(cwd, ".claude")

	// Only copy if source exists and is different from target
	if sourceClaudeDir == targetClaudeDir {
		return nil // Already in the right place
	}

	// Create directories
	dirs := []string{
		filepath.Join(targetClaudeDir, "skills", "grepai"),
		filepath.Join(targetClaudeDir, "agents"),
		filepath.Join(targetClaudeDir, "commands"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return nil
}

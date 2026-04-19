package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

type RepoConfig struct {
	RepoName   string
	BranchName string
	IsPrivate  bool
	Mode       string // "remote" or "local"
}

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n❌ Operation cancelled by user.")
		os.Exit(0)
	}()

	fmt.Println("🚀 GitHub Repository Setup Automation")
	fmt.Println("=====================================")
	fmt.Println("💡 Press Ctrl+C at any time to exit")
	fmt.Printf("📁 Current directory: %s\n\n", getCurrentDirectory())

	config := RepoConfig{}
	reader := bufio.NewReader(os.Stdin)

	// --- Mode selection ---
	fmt.Println("📌 Select mode:")
	fmt.Println("   [1] Remote — creates a new GitHub repo only, no local file changes")
	fmt.Println("   [2] Local  — commits all files in the current directory and pushes to a new GitHub repo")
	fmt.Println()
	config.Mode = promptMode(reader)

	// --- Auth check (needed for both modes) ---
	fmt.Println("\n🔐 Checking GitHub authentication...")
	username := getGitHubUsername()
	if username == "" {
		fmt.Println("❌ Error: Not authenticated with GitHub. Please run 'gh auth login' first.")
		os.Exit(1)
	}
	fmt.Printf("✅ Authenticated as: %s\n", username)

	// --- Repo name + existence checks ---
	config.RepoName = promptRepoName(reader, username, config.Mode)

	// --- Visibility ---
	config.IsPrivate = promptYesNo(reader, "Make repository private?")

	// --- Branch name (only asked in local mode; remote always uses "main") ---
	if config.Mode == "local" {
		config.BranchName = promptInputWithDefault(reader, "Enter branch name", "main")
	} else {
		config.BranchName = "main"
	}

	// --- Summary ---
	visibility := "public"
	if config.IsPrivate {
		visibility = "private"
	}
	fmt.Println("\n📋 Configuration Summary:")
	fmt.Printf("  Mode:       %s\n", config.Mode)
	fmt.Printf("  Repository: %s/%s\n", username, config.RepoName)
	fmt.Printf("  Branch:     %s\n", config.BranchName)
	fmt.Printf("  Visibility: %s\n", visibility)

	if !promptYesNo(reader, "\nProceed with setup?") {
		fmt.Println("❌ Setup cancelled.")
		return
	}

	// --- Execute ---
	var err error
	if config.Mode == "remote" {
		err = setupRemote(config, username)
	} else {
		err = setupLocal(config, username)
	}

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Repository setup completed successfully!")
}

// promptRepoName asks for a repo name and validates it doesn't already exist.
// Remote mode: checks GitHub only.
// Local mode: checks GitHub + ensures current directory is not already a git repo.
func promptRepoName(reader *bufio.Reader, username, mode string) string {
	// For local mode, do the git-repo check once up front before prompting for a name
	// (the directory state won't change between retries).
	if mode == "local" && isGitRepo() {
		fmt.Println("❌ The current directory is already a git repository.")
		fmt.Println("   Local mode only supports fresh directories with no existing git history.")
		fmt.Println("   Please run this script from a non-git directory.")
		os.Exit(1)
	}

	for {
		repoName := promptInput(reader, "Enter new repository name")

		fmt.Println("\n🔍 Checking repository name availability...")

		// Always check GitHub
		if repoExists(username, repoName) {
			fmt.Printf("❌ Repository '%s/%s' already exists on GitHub. Please choose a different name.\n\n", username, repoName)
			continue
		}
		fmt.Println("  ✅ GitHub: name is available")

		if mode == "local" {
			fmt.Println("  ✅ Local: directory has no existing git history")
		}

		return repoName
	}
}

// setupRemote creates a new GitHub repo without touching any local files.
func setupRemote(config RepoConfig, username string) error {
	fmt.Println("\n🔨 Creating GitHub repository (remote mode — no local changes)...")

	visibility := "--public"
	if config.IsPrivate {
		visibility = "--private"
	}

	if err := runCommand("gh", "repo", "create", config.RepoName, visibility); err != nil {
		return fmt.Errorf("failed to create GitHub repository: %w", err)
	}

	// Rename default branch if user wants something other than GitHub's default
	if config.BranchName != "main" {
		fmt.Printf("\n🌿 Renaming default branch to '%s'...\n", config.BranchName)
		repoSlug := fmt.Sprintf("%s/%s", username, config.RepoName)
		if err := runCommand("gh", "api", "--method", "PATCH",
			fmt.Sprintf("repos/%s", repoSlug),
			"--field", fmt.Sprintf("default_branch=%s", config.BranchName),
		); err != nil {
			fmt.Printf("⚠️  Repository created but could not rename default branch: %v\n", err)
			fmt.Println("   You can rename it manually in GitHub Settings → Branches.")
		} else {
			fmt.Printf("✅ Default branch set to '%s'\n", config.BranchName)
		}
	}

	fmt.Printf("\n🔗 Repository created: https://github.com/%s/%s\n", username, config.RepoName)
	fmt.Printf("   Default branch: %s\n", config.BranchName)
	return nil
}

// setupLocal initialises git in the current directory, commits all files, creates
// a new GitHub repo, and pushes — all from scratch.
func setupLocal(config RepoConfig, username string) error {
	fmt.Println("\n⚠️  Committing ALL files in the current directory and pushing to GitHub.")

	// Init with target branch name (git >= 2.28 supports -b)
	fmt.Println("\n📦 Initializing git repository...")
	if err := runCommand("git", "init", "-b", config.BranchName); err != nil {
		// Fallback for older git versions
		if err2 := runCommand("git", "init"); err2 != nil {
			return fmt.Errorf("failed to initialize git: %w", err2)
		}
		if getCurrentBranch() != config.BranchName {
			if err2 := runCommand("git", "checkout", "-b", config.BranchName); err2 != nil {
				return fmt.Errorf("failed to create branch '%s': %w", config.BranchName, err2)
			}
		}
	}

	// Stage all files
	fmt.Println("\n📝 Staging all files...")
	if err := runCommand("git", "add", "."); err != nil {
		return fmt.Errorf("failed to stage files: %w", err)
	}

	// Commit
	fmt.Println("\n💾 Committing...")
	commitMsg := fmt.Sprintf("Initial commit for %s", config.RepoName)
	if err := runCommand("git", "commit", "-m", commitMsg); err != nil {
		return fmt.Errorf("failed to commit (are there any files to commit?): %w", err)
	}

	// Create GitHub repo, link as origin, and push in one command
	fmt.Println("\n🔨 Creating GitHub repository, linking remote, and pushing...")
	visibility := "--public"
	if config.IsPrivate {
		visibility = "--private"
	}
	if err := runCommand("gh", "repo", "create", config.RepoName, visibility, "--source=.", "--remote=origin", "--push"); err != nil {
		return fmt.Errorf("failed to create and push GitHub repository: %w", err)
	}

	fmt.Printf("\n🔗 Repository: https://github.com/%s/%s\n", username, config.RepoName)
	fmt.Printf("   Branch pushed: %s\n", config.BranchName)
	return nil
}

// --- Prompt helpers ---

func promptMode(reader *bufio.Reader) string {
	for {
		fmt.Print("Select mode (1 = remote, 2 = local): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		switch input {
		case "1", "remote":
			fmt.Println("✅ Mode: Remote")
			return "remote"
		case "2", "local":
			fmt.Println("✅ Mode: Local")
			return "local"
		default:
			fmt.Println("⚠️  Please enter 1 or 2.")
		}
	}
}

func promptInput(reader *bufio.Reader, prompt string) string {
	for {
		fmt.Printf("%s: ", prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input != "" {
			return input
		}
		fmt.Println("⚠️  Input cannot be empty. Please try again.")
	}
}

func promptInputWithDefault(reader *bufio.Reader, prompt, defaultValue string) string {
	fmt.Printf("%s [%s]: ", prompt, defaultValue)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}
	return input
}

func promptYesNo(reader *bufio.Reader, prompt string) bool {
	for {
		fmt.Printf("%s (y/n): ", prompt)
		input, _ := reader.ReadString('\n')
		input = strings.ToLower(strings.TrimSpace(input))
		if input == "y" || input == "yes" {
			return true
		}
		if input == "n" || input == "no" {
			return false
		}
		fmt.Println("⚠️  Please enter 'y' or 'n'.")
	}
}

// --- Git / GH helpers ---

func isGitRepo() bool {
	return exec.Command("git", "rev-parse", "--git-dir").Run() == nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func getGitHubUsername() string {
	output, err := exec.Command("gh", "api", "user", "-q", ".login").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func repoExists(username, repoName string) bool {
	return exec.Command("gh", "repo", "view", fmt.Sprintf("%s/%s", username, repoName)).Run() == nil
}

func getCurrentBranch() string {
	output, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func getCurrentDirectory() string {
	dir, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	return dir
}

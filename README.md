# GitHub CLI Automation Tool

A Go-based automation tool for setting up Git repositories and pushing code to GitHub with interactive prompts. This tool simplifies the process of initializing repositories, creating branches, and pushing code to GitHub with a user-friendly command-line interface from Mac.

## Features

- 🚀 Interactive setup with user-friendly prompts
- 📦 Automatic Git repository initialization
- 🌿 Custom branch creation and management
- 🔨 Create new GitHub repositories (public or private)
- 🔗 Connect to existing GitHub repositories
- ⬆️ Automatic code pushing to GitHub
- ✅ Confirmation prompts before executing actions

## Prerequisites

Before using this tool, ensure you have the following installed on your Mac:

### 1. Install Homebrew (if not already installed)
```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

### 2. Install Git
```bash
brew install git
```

### 3. Install Go (Golang)
```bash
brew install go
```

Verify installation:
```bash
go version
```

### 4. Install GitHub CLI
```bash
brew install gh
```

### 5. Authenticate GitHub CLI
```bash
gh auth login
```

Follow the prompts to authenticate with your GitHub account. Choose:
- GitHub.com
- HTTPS or SSH (your preference)
- Authenticate via web browser or token

Verify authentication:
```bash
gh auth status
```

## Installation

### Quick Start with Makefile

The easiest way to build and install:

```bash
# Check prerequisites
make check

# Build the application
make build

# Install globally (optional)
make install
```

### Option 1: Clone and Build
```bash
# Clone the repository
git clone https://github.com/yourusername/GitHub-CLI.git
cd GitHub-CLI

# Build using Makefile
make build

# Or build manually
go build -o github-setup main.go
```

### Option 2: Build from Source
If you already have the source code:
```bash
# Navigate to the project directory
cd /path/to/GitHub-CLI

# Build using Makefile
make build

# Or build manually
go build -o github-setup main.go
```

### Option 3: Install Globally (Recommended)
To use the tool from anywhere on your system:
```bash
# Using Makefile (recommended)
make install

# Or manually
go build -o github-setup main.go
sudo mv github-setup /usr/local/bin/

# Now you can run it from anywhere
github-setup
```

### Uninstall
```bash
# Using Makefile
make uninstall

# Or manually
sudo rm /usr/local/bin/github-setup
```

## Usage

### Basic Usage

1. Navigate to your project directory:
```bash
cd /path/to/your/project
```

2. Run the automation tool:
```bash
./github-setup
```

Or if installed globally:
```bash
github-setup
```

**💡 Tip:** Press `Ctrl+C` at any time during the prompts to exit the tool safely.

### Interactive Prompts

The tool will guide you through the following steps:

1. **Repository Name**: Enter the name for your GitHub repository
   ```
   Enter repository name: my-awesome-project
   ```

2. **Create New Repository**: Choose whether to create a new GitHub repository
   ```
   Create a new GitHub repository? (y/n): y
   ```

3. **Repository Visibility** (if creating new): Choose between private or public
   ```
   Make repository private? (y/n): n
   ```

4. **Branch Name**: Specify the branch name (default: main)
   ```
   Enter branch name [Default: main]: main
   ```

5. **Remote URL** (if using existing repository): Provide the repository URL
   ```
   Enter remote repository URL: https://github.com/username/repo.git
   ```

6. **Confirmation**: Review and confirm your configuration
   ```
   📋 Configuration Summary:
     Repository: my-awesome-project
     Branch: main
     New Repository: Yes (public)
   
   Proceed with setup? (y/n): y
   ```

### Example Workflows

#### Workflow 1: Create a New Public Repository
```bash
./github-setup

# Follow prompts:
# Repository name: my-new-project
# Create new repo: y
# Make private: n
# Branch name: main
# Proceed: y
```

#### Workflow 2: Create a New Private Repository
```bash
./github-setup

# Follow prompts:
# Repository name: secret-project
# Create new repo: y
# Make private: y
# Branch name: develop
# Proceed: y
```

#### Workflow 3: Push to Existing Repository
```bash
./github-setup

# Follow prompts:
# Repository name: existing-project
# Create new repo: n
# Remote URL: https://github.com/username/existing-project.git
# Branch name: feature-branch
# Proceed: y
```

## What the Tool Does

When you run the tool, it automatically performs the following actions:

1. **Git Initialization**: Initializes a Git repository if not already initialized
2. **Branch Creation**: Creates or switches to the specified branch
3. **File Staging**: Adds all files in the current directory to Git
4. **Commit**: Creates an initial commit with your changes
5. **Repository Creation** (if new): Creates a new GitHub repository using GitHub CLI
6. **Remote Setup**: Configures the remote origin
7. **Push**: Pushes your code to GitHub

## Commands Reference

### Manual Git Commands (if needed)

If you need to perform operations manually:

```bash
# Initialize a Git repository
git init

# Check repository status
git status

# Add files to staging
git add .

# Commit changes
git commit -m "Your commit message"

# Create a new branch
git checkout -b branch-name

# Switch to existing branch
git checkout branch-name

# Add remote repository
git remote add origin https://github.com/username/repo.git

# Push to GitHub
git push -u origin branch-name

# View remote repositories
git remote -v
```

### GitHub CLI Commands

```bash
# Create a new public repository
gh repo create repo-name --public --source=. --remote=origin

# Create a new private repository
gh repo create repo-name --private --source=. --remote=origin

# View repository information
gh repo view

# List your repositories
gh repo list

# Clone a repository
gh repo clone username/repo-name
```

### Go Commands

```bash
# Build the application
go build -o github-setup main.go

# Run without building
go run main.go

# Format code
go fmt main.go

# Check for errors
go vet main.go

# Run tests (if any)
go test
```

### Makefile Commands

The project includes a Makefile for easier management:

```bash
# Check prerequisites (Git, Go, GitHub CLI)
make check

# Build the application
make build

# Run the application
make run

# Install globally to /usr/local/bin
make install

# Uninstall from system
make uninstall

# Clean build artifacts
make clean

# Format Go code
make fmt

# Run go vet for code analysis
make vet

# Show help with all available commands
make help
```

## Troubleshooting

### Common Issues

1. **"gh: command not found"**
   - Install GitHub CLI: `brew install gh`
   - Authenticate: `gh auth login`

2. **"git: command not found"**
   - Install Git: `brew install git`

3. **"Permission denied" when pushing**
   - Check GitHub authentication: `gh auth status`
   - Re-authenticate: `gh auth login`

4. **"Repository already exists"**
   - Use a different repository name
   - Or choose to push to existing repository

5. **"Nothing to commit"**
   - Ensure you have files in your project directory
   - Check `.gitignore` to ensure files aren't being ignored

6. **"Remote 'origin' already exists"**
   - The tool will automatically update the remote URL
   - Or manually remove it: `git remote remove origin`

7. **"Branch already exists"**
   - The tool will automatically switch to the existing branch
   - No action needed

8. **"Remote repository does not exist"**
   - When choosing not to create a new repo, ensure the repository exists on GitHub first
   - Or choose "y" to create a new repository

### Verify Prerequisites

```bash
# Check Git installation
git --version

# Check Go installation
go version

# Check GitHub CLI installation
gh --version

# Check GitHub authentication
gh auth status
```

### Exiting the Tool

You can exit the tool at any time by:
- Pressing `Ctrl+C` during any prompt
- Answering "n" when asked "Proceed with setup?"
- The tool will exit gracefully without making any changes

## Project Structure

```
GitHub-CLI/
├── main.go           # Main application code
├── go.mod            # Go module file
├── README.md         # This file
├── .gitignore        # Git ignore rules
└── github-setup      # Compiled binary (after build)
```

## Configuration

The tool uses the following default settings:
- Default branch name: `main`
- Default visibility: Public (if creating new repository)
- Remote name: `origin`

## Security Notes

- Never commit sensitive information (API keys, passwords, etc.)
- Use `.gitignore` to exclude sensitive files
- Consider using private repositories for proprietary code
- The tool uses GitHub CLI authentication, which is secure

## Contributing

To contribute to this project:

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Commit: `git commit -m "Add feature"`
5. Push: `git push origin feature-name`
6. Create a Pull Request

## License

This project is open source and available under the MIT License.

## Support

For issues or questions:
- Check the troubleshooting section above
- Review GitHub CLI documentation: https://cli.github.com/manual/
- Review Git documentation: https://git-scm.com/doc

## Version

Current Version: 1.0.0
# Git Setup & Commit Guide

## Initial Setup

### 1. Initialize Git Repository

```bash
cd backend

# Initialize repository
git init

# Configure git (one-time setup)
git config user.name "Ummadisetty Charan Sai"
git config user.email "2303031300047@paruluniversity.ac.in"

# Or configure globally
git config --global user.name "Ummadisetty Charan Sai"
git config --global user.email "2303031300047@paruluniversity.ac.in"
```

### 2. Check Git Status

```bash
git status
```

Expected output: `nothing to commit` (after commits below)

### 3. Verify .gitignore

The `.gitignore` file is already configured to exclude:
- `.env` (secrets)
- `.exe` and binaries
- `logs/` directory
- `*.test` files
- IDE files (`.vscode/`, `.idea/`)

---

## Making Commits

### Commit Strategy

Follow logical commits that represent completed features or fixes:

```bash
git add .
git commit -m "Initial project setup"

git add config/
git commit -m "Added configuration management"

git add logger/
git commit -m "Implemented logging middleware with external service integration"

git add auth/
git commit -m "Implemented authentication (registration and token generation)"

git add middleware/
git commit -m "Added HTTP middleware (logging, recovery, auth)"

git add controllers/ models/ routes/
git commit -m "Implemented API endpoints (health, auth, profile)"

git add utils/
git commit -m "Added utilities (validation, error handling, response formatting)"

git add main.go
git commit -m "Implemented graceful shutdown and server configuration"

git add *.md Makefile test-*.sh test-*.bat *.json
git commit -m "Added documentation, testing scripts, and deployment guides"

git add go.mod go.sum
git commit -m "Updated dependencies"
```

### Atomic Commits

Each commit should be atomic (complete unit of work):

```bash
# Good ✓
git commit -m "Added email validation in utils"

# Bad ✗
git commit -m "Fixed various issues"
```

---

## Commit Message Format

### Format Template

```
<type>: <subject>

<body (optional)>

<footer (optional)>
```

### Types

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Code style (formatting)
- `refactor`: Code refactoring
- `test`: Tests
- `chore`: Dependencies, config

### Examples

```bash
# New feature
git commit -m "feat: Add logging middleware with external service integration"

# Bug fix
git commit -m "fix: Handle missing Authorization header gracefully"

# Documentation
git commit -m "docs: Add API documentation and deployment guide"

# Refactoring
git commit -m "refactor: Simplify error handling in controllers"

# Chore
git commit -m "chore: Update go.mod dependencies"
```

---

## Complete Commit History (Recommended)

After implementing the project in stages, your commit history should look like:

```
* abc1234 docs: Add project documentation
* def5678 Added deployment guides and testing scripts
* ghi9012 Implemented all API endpoints
* jkl3456 Implemented authentication system
* mno7890 Implemented logging middleware
* pqr1234 Added configuration management
* stu5678 Initial project setup with folder structure
```

View this with:
```bash
git log --oneline
```

---

## Viewing Commits

### View commit log

```bash
# Simple log
git log

# One-line log
git log --oneline

# Pretty formatted log
git log --oneline --graph --all

# Log with stats
git log --stat

# See changes in specific file
git log -- path/to/file
```

### View specific commit

```bash
# Show a specific commit
git show <commit_hash>

# Show changes introduced by a commit
git show <commit_hash> --stat
```

---

## Staging and Committing

### Stage specific files

```bash
# Stage specific file
git add config/config.go

# Stage entire folder
git add controllers/

# Stage multiple files
git add auth/ middleware/ routes/

# Stage all changes
git add .
```

### Unstage changes

```bash
# Unstage specific file
git reset HEAD config/config.go

# Unstage all changes
git reset HEAD
```

### View changes before committing

```bash
# View unstaged changes
git diff

# View staged changes
git diff --staged

# View changes for specific file
git diff config/config.go
```

---

## Fixing Commits

### Amend last commit

```bash
# Add forgotten file to last commit
git add forgotten_file.go
git commit --amend --no-edit

# Edit last commit message
git commit --amend -m "New message"
```

### Revert a commit

```bash
# Create new commit that undoes previous commit
git revert <commit_hash>
```

### Reset to previous commit

```bash
# Keep changes (unstaged)
git reset <commit_hash>

# Discard changes completely
git reset --hard <commit_hash>
```

---

## Remote Repository (GitHub/GitLab)

### Add remote repository

```bash
# Add GitHub remote
git remote add origin https://github.com/ummadisettycharansai/affordmed-backend.git

# View remotes
git remote -v
```

### Push to remote

```bash
# Push to main branch (create if doesn't exist)
git push -u origin main

# Push commits after initial push
git push

# Push specific branch
git push origin <branch_name>

# Push all branches
git push --all
```

### Pull from remote

```bash
# Pull latest changes
git pull

# Pull from specific remote/branch
git pull origin main
```

---

## Branching

### Create and switch branches

```bash
# Create new branch
git branch feature/new-feature

# Switch to branch
git checkout feature/new-feature

# Create and switch in one command
git checkout -b feature/new-feature
```

### Merge branches

```bash
# Switch to main branch
git checkout main

# Merge feature branch
git merge feature/new-feature

# Delete feature branch after merge
git branch -d feature/new-feature
```

### List branches

```bash
# Local branches
git branch

# All branches (including remote)
git branch -a
```

---

## Pre-Commit Checklist

Before committing, ensure:

```bash
# 1. Code is formatted
go fmt ./...

# 2. Code compiles
go build ./...

# 3. No syntax errors
go vet ./...

# 4. Dependencies are tidy
go mod tidy

# 5. Verify what you're committing
git diff

# 6. Review staged changes
git diff --staged
```

Or use the make command:
```bash
make all  # Runs: fmt, tidy, vet, build
```

---

## Example Workflow

### Step-by-step committing the project

```bash
# 1. Initialize repo
cd backend
git init
git config user.name "Your Name"
git config user.email "your@email.com"

# 2. Create commits in logical units

# First commit: Project structure and setup
git add .
git commit -m "Initial project setup with folder structure and dependencies"

# Second commit: Configuration
git add config/ go.mod .env.example
git commit -m "feat: Add configuration management and environment setup"

# Third commit: Logging
git add logger/
git commit -m "feat: Implement logging middleware with external service integration"

# Fourth commit: Authentication
git add auth/
git commit -m "feat: Implement authentication (registration and token generation)"

# Fifth commit: Middleware
git add middleware/
git commit -m "feat: Add HTTP middleware (logging, recovery, authentication)"

# Sixth commit: API endpoints
git add controllers/ models/ routes/
git commit -m "feat: Implement API endpoints (health, auth, profile, status)"

# Seventh commit: Utilities
git add utils/
git commit -m "feat: Add utility functions (validation, error handling, responses)"

# Eighth commit: Main application
git add main.go
git commit -m "feat: Implement graceful shutdown and server configuration"

# Ninth commit: Documentation and tools
git add *.md Makefile *.sh *.bat *.json
git commit -m "docs: Add comprehensive documentation and testing tools"

# 3. Verify your commits
git log --oneline

# 4. Push to GitHub (if remote is set up)
git push -u origin main
```

---

## Git Commands Cheat Sheet

```bash
# View status
git status

# View unstaged changes
git diff

# View staged changes
git diff --staged

# Stage changes
git add .

# Commit changes
git commit -m "message"

# View commit history
git log --oneline

# Undo last commit (keep changes)
git reset HEAD~1

# Undo last commit (discard changes)
git reset --hard HEAD~1

# Create branch
git branch branch-name

# Switch branch
git checkout branch-name

# Create and switch branch
git checkout -b branch-name

# Merge branch
git merge branch-name

# Push to remote
git push

# Pull from remote
git pull
```

---

## Common Issues & Solutions

### Issue: .env file got committed

**Solution**:
```bash
# Remove .env from git tracking
git rm --cached .env

# Add to gitignore (already done)
echo ".env" >> .gitignore

# Commit
git commit -m "Remove .env from version control"
```

### Issue: Committed wrong file

**Solution**:
```bash
# Undo last commit, keep changes
git reset HEAD~1

# Remove unwanted file
git reset HEAD wrong_file.go

# Commit correctly
git add correct_files/
git commit -m "Correct commit message"
```

### Issue: Need to change last commit message

**Solution**:
```bash
git commit --amend -m "New commit message"
```

### Issue: Large binary committed by mistake

**Solution**:
```bash
# Remove from git history
git filter-branch --tree-filter 'rm -f large_binary' HEAD

# Force push (careful!)
git push --force origin main
```

---

## GitHub Ready Checklist

- [ ] Repository initialized with `git init`
- [ ] All commits made with descriptive messages
- [ ] `.gitignore` is properly configured
- [ ] `.env` file is NOT committed
- [ ] `go.mod` and `go.sum` are committed
- [ ] README.md exists and is comprehensive
- [ ] API documentation exists
- [ ] Project structure is documented
- [ ] Code compiles: `go build ./...`
- [ ] Code is formatted: `go fmt ./...`
- [ ] Remote added (if pushing to GitHub)
- [ ] All commits pushed to remote

---

## Resources

- [Pro Git Book](https://git-scm.com/book/en/v2)
- [Git Documentation](https://git-scm.com/doc)
- [GitHub Hello World](https://guides.github.com/activities/hello-world/)

---

**Version**: 1.0.0  
**Last Updated**: 2024

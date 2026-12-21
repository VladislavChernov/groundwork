package ciwatch

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

var githubRemotePatterns = []*regexp.Regexp{
	regexp.MustCompile(`^git@github\.com:([^/\s]+)/([^/\s]+?)(?:\.git)?$`),
	regexp.MustCompile(`^(?:https?|ssh)://(?:[^@/\s]+@)?github\.com/([^/\s]+)/([^/\s]+?)(?:\.git)?$`),
	regexp.MustCompile(`^ssh://git@github\.com(?::[0-9]+)?/([^/\s]+)/([^/\s]+?)(?:\.git)?$`),
}

// deriveRepository returns owner/name for a GitHub remote configured in git.
func deriveRepository(ctx context.Context, remote string) (string, error) {
	if strings.TrimSpace(remote) == "" {
		remote = "origin"
	}
	command := exec.CommandContext(ctx, "git", "config", "--get", "remote."+remote+".url")
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("read remote %q URL: %w", remote, err)
	}
	repository, err := repositoryFromRemoteURL(strings.TrimSpace(string(output)))
	if err != nil {
		return "", err
	}
	return repository, nil
}

func repositoryFromRemoteURL(rawURL string) (string, error) {
	for _, pattern := range githubRemotePatterns {
		matches := pattern.FindStringSubmatch(rawURL)
		if matches != nil {
			return matches[1] + "/" + matches[2], nil
		}
	}
	return "", fmt.Errorf("remote URL is not a GitHub repository: %q", rawURL)
}

type pushedBranch struct {
	Branch string
	SHA    string
}

// parseRefsFile reads the lines git passes to a pre-push hook:
// <local ref> <local sha> <remote ref> <remote sha>.
func parseRefsFile(data []byte) ([]pushedBranch, error) {
	var pushed []pushedBranch
	seen := make(map[string]struct{})
	for lineNumber, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 {
			return nil, fmt.Errorf("refs line %d must contain 4 fields", lineNumber+1)
		}
		localRef, localSHA := fields[0], fields[1]
		if !strings.HasPrefix(localRef, "refs/heads/") {
			continue
		}
		if localSHA == "" || strings.Trim(localSHA, "0") == "" {
			continue
		}
		branch := strings.TrimPrefix(localRef, "refs/heads/")
		if branch == "" {
			continue
		}
		key := branch + "\x00" + localSHA
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		pushed = append(pushed, pushedBranch{Branch: branch, SHA: localSHA})
	}
	if len(pushed) == 0 {
		return nil, errors.New("refs file contains no pushed branch heads")
	}
	return pushed, nil
}

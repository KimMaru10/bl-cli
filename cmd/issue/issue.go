package issue

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/KimMaru10/bl-cli/internal/api"
	"github.com/spf13/cobra"
)

// NewIssueCmd returns the issue subcommand group.
func NewIssueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "課題の管理",
	}

	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newViewCmd())
	cmd.AddCommand(newCreateCmd())
	cmd.AddCommand(newEditCmd())
	cmd.AddCommand(newCommentCmd())
	cmd.AddCommand(newAttachmentCmd())

	return cmd
}

// addDescriptionFlags registers --description/-d and --description-file,
// which cannot be used together.
func addDescriptionFlags(cmd *cobra.Command, description, file *string) {
	cmd.Flags().StringVarP(description, "description", "d", "", "説明")
	cmd.Flags().StringVar(file, "description-file", "", "説明をファイルから読む（- で標準入力）")
	cmd.MarkFlagsMutuallyExclusive("description", "description-file")
}

// readDescriptionFile returns the contents of path, or of stdin when path is "-".
func readDescriptionFile(path string) (string, error) {
	var (
		b   []byte
		err error
	)
	if path == "-" {
		b, err = io.ReadAll(os.Stdin)
	} else {
		b, err = os.ReadFile(path)
	}
	if err != nil {
		return "", fmt.Errorf("説明ファイルを読み込めませんでした: %w", err)
	}
	return string(b), nil
}

// resolveCategoryIDs converts category names to IDs. Unlike milestones it fails
// on an unknown name, so a typo is not silently dropped from the issue.
func resolveCategoryIDs(client *api.Client, projectKey string, names []string) ([]int, error) {
	categories, err := client.GetCategories(projectKey)
	if err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(names))
	for _, name := range names {
		id := 0
		for _, c := range categories {
			if c.Name == name {
				id = c.ID
				break
			}
		}
		if id == 0 {
			return nil, fmt.Errorf("カテゴリー '%s' が見つかりません", name)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// addMentionFlags registers --mention and --honorific.
func addMentionFlags(cmd *cobra.Command, mentions *[]string, honorific *string) {
	cmd.Flags().StringArrayVar(mentions, "mention", nil, "コメントの先頭で呼びかける人の名前（複数指定はフラグを繰り返す）")
	cmd.Flags().StringVar(honorific, "honorific", "さま", "呼びかけの敬称（\"\" で付けない）")
}

// mentionPrefix returns the greeting line that comments written in the Backlog
// web UI start with, followed by a blank line. Plain "@name" text is not a
// mention over the API, so it uses the <@U{id}> notation, which Backlog stores
// as "@name" (e.g. "@山田 太郎 さま") and which notifies the user.
func mentionPrefix(client *api.Client, projectKey string, names []string, honorific string) (string, error) {
	if len(names) == 0 {
		return "", nil
	}
	users, err := client.GetProjectUsers(projectKey)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(names)+1)
	for _, name := range names {
		id := 0
		for _, u := range users {
			if u.Name == name {
				id = u.ID
				break
			}
		}
		if id == 0 {
			return "", fmt.Errorf("ユーザー '%s' が見つかりません", name)
		}
		parts = append(parts, fmt.Sprintf("<@U%d>", id))
	}
	if honorific != "" {
		parts = append(parts, honorific)
	}
	return strings.Join(parts, " ") + "\n\n", nil
}

// projectKeyOf returns the project key of an issue key ("PROJ-1" -> "PROJ").
func projectKeyOf(issueKey string) string {
	if i := strings.LastIndex(issueKey, "-"); i > 0 {
		return issueKey[:i]
	}
	return issueKey
}

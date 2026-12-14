package issue

import (
	"fmt"
	"io"
	"os"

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

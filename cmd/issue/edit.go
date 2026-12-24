package issue

import (
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/KimMaru10/bl-cli/internal/api"
	"github.com/KimMaru10/bl-cli/internal/cmdutil"
	"github.com/KimMaru10/bl-cli/internal/tui"
	"github.com/spf13/cobra"
)

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }

// parseHours validates an hours flag. An empty value clears the field.
func parseHours(flag, value string) (*string, error) {
	if value == "" {
		return strPtr(""), nil
	}
	h, err := strconv.ParseFloat(value, 64)
	if err != nil || h < 0 || math.IsNaN(h) || math.IsInf(h, 0) {
		return nil, fmt.Errorf("--%s は 0 以上の数値で指定してください: '%s'", flag, value)
	}
	return strPtr(strconv.FormatFloat(h, 'f', -1, 64)), nil
}

func newEditCmd() *cobra.Command {
	var (
		status      string
		assignee    string
		startDate   string
		dueDate     string
		priority    string
		milestone   string
		categories  []string
		description string
		descFile    string
		comment     string
		mentions    []string
		honorific   string
		summary     string
		issueType   string
		resolution  string
		estimated   string
		actual      string
		attach      []string
	)

	cmd := &cobra.Command{
		Use:   "edit [issueKey]",
		Short: "課題を更新する",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := cmdutil.LoadConfigAndClient()
			if err != nil {
				return err
			}

			issueKey, err := resolveIssueKey(args)
			if err != nil {
				return err
			}

			// Get current issue to determine project key
			currentIssue, err := client.GetIssue(issueKey)
			if err != nil {
				return err
			}

			// Extract project key from issue key (e.g. "TEST-1" -> "TEST")
			projectKey := projectKeyOf(issueKey)

			hasFlags := cmd.Flags().Changed("status") || cmd.Flags().Changed("assignee") ||
				cmd.Flags().Changed("start-date") || cmd.Flags().Changed("due-date") ||
				cmd.Flags().Changed("priority") || cmd.Flags().Changed("milestone") ||
				cmd.Flags().Changed("comment") || cmd.Flags().Changed("category") ||
				cmd.Flags().Changed("description") || cmd.Flags().Changed("description-file") ||
				cmd.Flags().Changed("mention") || cmd.Flags().Changed("summary") ||
				cmd.Flags().Changed("type") || cmd.Flags().Changed("resolution") ||
				cmd.Flags().Changed("estimated-hours") || cmd.Flags().Changed("actual-hours") ||
				cmd.Flags().Changed("attach")

			opts := &api.UpdateIssueOptions{}

			if hasFlags {
				// Flag mode
				if status != "" {
					statuses, err := client.GetStatuses(projectKey)
					if err != nil {
						return err
					}
					for _, s := range statuses {
						if s.Name == status {
							opts.StatusID = intPtr(s.ID)
							break
						}
					}
					if opts.StatusID == nil {
						return fmt.Errorf("ステータス '%s' が見つかりません", status)
					}
				}

				if assignee != "" {
					users, err := client.GetProjectUsers(projectKey)
					if err != nil {
						return err
					}
					for _, u := range users {
						if u.Name == assignee {
							opts.AssigneeID = intPtr(u.ID)
							break
						}
					}
				}

				if startDate != "" {
					opts.StartDate = strPtr(startDate)
				}

				if dueDate != "" {
					opts.DueDate = strPtr(dueDate)
				}

				if priority != "" {
					priorities, err := client.GetPriorities()
					if err != nil {
						return err
					}
					for _, p := range priorities {
						if p.Name == priority {
							opts.PriorityID = intPtr(p.ID)
							break
						}
					}
					if opts.PriorityID == nil {
						return fmt.Errorf("優先度 '%s' が見つかりません", priority)
					}
				}

				if milestone != "" {
					milestones, err := client.GetMilestones(projectKey)
					if err != nil {
						return err
					}
					for _, m := range milestones {
						if m.Name == milestone {
							opts.MilestoneIDs = []int{m.ID}
							break
						}
					}
				}

				if len(categories) > 0 {
					if opts.CategoryIDs, err = resolveCategoryIDs(client, projectKey, categories); err != nil {
						return err
					}
				}

				// Changed, not != "", so that -d "" clears the description.
				if cmd.Flags().Changed("description") {
					opts.Description = strPtr(description)
				}
				if cmd.Flags().Changed("description-file") {
					body, err := readDescriptionFile(descFile)
					if err != nil {
						return err
					}
					opts.Description = strPtr(body)
				}

				if len(mentions) > 0 && comment == "" {
					return fmt.Errorf("--mention は --comment と一緒に指定してください")
				}
				if comment != "" {
					prefix, err := mentionPrefix(client, projectKey, mentions, honorific)
					if err != nil {
						return err
					}
					opts.Comment = strPtr(prefix + comment)
				}

				if cmd.Flags().Changed("summary") {
					if summary == "" {
						return fmt.Errorf("タイトルは空にできません")
					}
					opts.Summary = strPtr(summary)
				}

				if cmd.Flags().Changed("type") {
					issueTypes, err := client.GetIssueTypes(projectKey)
					if err != nil {
						return err
					}
					for _, it := range issueTypes {
						if it.Name == issueType {
							opts.IssueTypeID = intPtr(it.ID)
							break
						}
					}
					if opts.IssueTypeID == nil {
						return fmt.Errorf("課題種別 '%s' が見つかりません", issueType)
					}
				}

				if cmd.Flags().Changed("resolution") {
					if resolution == "" {
						opts.ResolutionID = strPtr("")
					} else {
						resolutions, err := client.GetResolutions()
						if err != nil {
							return err
						}
						for _, r := range resolutions {
							if r.Name == resolution {
								opts.ResolutionID = strPtr(strconv.Itoa(r.ID))
								break
							}
						}
						if opts.ResolutionID == nil {
							return fmt.Errorf("完了理由 '%s' が見つかりません", resolution)
						}
					}
				}

				if cmd.Flags().Changed("estimated-hours") {
					if opts.EstimatedHours, err = parseHours("estimated-hours", estimated); err != nil {
						return err
					}
				}
				if cmd.Flags().Changed("actual-hours") {
					if opts.ActualHours, err = parseHours("actual-hours", actual); err != nil {
						return err
					}
				}

				// Reject extra files instead of silently sending only one of them.
				if len(attach) > 1 {
					return fmt.Errorf("添付できるファイルは1つだけです")
				}
				// Check the path first, and upload last, so that a local input
				// error does not leave files behind in the space.
				if len(attach) == 1 {
					info, err := os.Stat(attach[0])
					if err != nil {
						return fmt.Errorf("添付ファイルを開けませんでした: %w", err)
					}
					if !info.Mode().IsRegular() {
						return fmt.Errorf("添付できるのは通常のファイルだけです: %s", attach[0])
					}
					id, err := client.UploadAttachment(attach[0])
					if err != nil {
						return err
					}
					opts.AttachmentIDs = []int{id}
				}
			} else {
				// Interactive mode
				editItems := []tui.SelectItem{
					{ID: 1, Label: "ステータスを変更"},
					{ID: 2, Label: "担当者を変更"},
					{ID: 3, Label: "期日を変更"},
					{ID: 4, Label: "優先度を変更"},
					{ID: 5, Label: "マイルストーンを変更"},
					{ID: 6, Label: "開始日を変更"},
				}

				selected := tui.Select("編集項目を選択", editItems)
				if selected == nil {
					return nil
				}

				switch selected.ID {
				case 1: // Status
					statuses, err := client.GetStatuses(projectKey)
					if err != nil {
						return err
					}
					items := make([]tui.SelectItem, len(statuses))
					for i, s := range statuses {
						label := s.Name
						if currentIssue.Status != nil && s.ID == currentIssue.Status.ID {
							label += " (現在)"
						}
						items[i] = tui.SelectItem{ID: s.ID, Label: label}
					}
					sel := tui.Select("ステータスを選択", items)
					if sel == nil {
						return nil
					}
					opts.StatusID = intPtr(sel.ID)

				case 2: // Assignee
					users, err := client.GetProjectUsers(projectKey)
					if err != nil {
						return err
					}
					items := []tui.SelectItem{{ID: 0, Label: "未設定"}}
					for _, u := range users {
						label := u.Name
						if currentIssue.Assignee != nil && u.ID == currentIssue.Assignee.ID {
							label += " (現在)"
						}
						items = append(items, tui.SelectItem{ID: u.ID, Label: label})
					}
					sel := tui.Select("担当者を選択", items)
					if sel == nil {
						return nil
					}
					opts.AssigneeID = intPtr(sel.ID)

				case 3: // Due date
					current := ""
					if currentIssue.DueDate != "" {
						current = currentIssue.DueDate
					}
					val, ok := tui.Input(fmt.Sprintf("期日 (現在: %s): ", current), "yyyy-MM-dd")
					if !ok {
						return nil
					}
					opts.DueDate = strPtr(val)

				case 4: // Priority
					priorities, err := client.GetPriorities()
					if err != nil {
						return err
					}
					items := make([]tui.SelectItem, len(priorities))
					for i, p := range priorities {
						label := p.Name
						if currentIssue.Priority != nil && p.ID == currentIssue.Priority.ID {
							label += " (現在)"
						}
						items[i] = tui.SelectItem{ID: p.ID, Label: label}
					}
					sel := tui.Select("優先度を選択", items)
					if sel == nil {
						return nil
					}
					opts.PriorityID = intPtr(sel.ID)

				case 5: // Milestone
					milestones, err := client.GetMilestones(projectKey)
					if err != nil {
						return err
					}
					items := []tui.SelectItem{{ID: 0, Label: "未設定"}}
					for _, m := range milestones {
						items = append(items, tui.SelectItem{ID: m.ID, Label: m.Name})
					}
					sel := tui.Select("マイルストーンを選択", items)
					if sel == nil {
						return nil
					}
					if sel.ID > 0 {
						opts.MilestoneIDs = []int{sel.ID}
					} else {
						opts.MilestoneIDs = []int{}
					}

				case 6: // Start date
					current := currentIssue.StartDate
					val, ok := tui.Input(fmt.Sprintf("開始日 (現在: %s): ", current), "yyyy-MM-dd")
					if !ok {
						return nil
					}
					if val != "" {
						opts.StartDate = strPtr(val)
					}
				}

				if !tui.Confirm("この内容で更新しますか？") {
					fmt.Println("キャンセルしました")
					return nil
				}
			}

			_, err = client.UpdateIssue(issueKey, opts)
			if err != nil {
				return err
			}

			fmt.Println(successStyle.Render("✔ " + issueKey + " を更新しました"))
			return nil
		},
	}

	cmd.Flags().StringVar(&status, "status", "", "ステータス名")
	cmd.Flags().StringVarP(&assignee, "assignee", "a", "", "担当者名")
	cmd.Flags().StringVar(&startDate, "start-date", "", "開始日（yyyy-MM-dd）")
	cmd.Flags().StringVar(&dueDate, "due-date", "", "期日（yyyy-MM-dd）")
	cmd.Flags().StringVar(&priority, "priority", "", "優先度名")
	cmd.Flags().StringVarP(&milestone, "milestone", "m", "", "マイルストーン名")
	cmd.Flags().StringArrayVar(&categories, "category", nil, "カテゴリー名（複数指定はフラグを繰り返す。指定したものに置き換わる）")
	addDescriptionFlags(cmd, &description, &descFile)
	cmd.Flags().StringVar(&comment, "comment", "", "更新時コメント")
	addMentionFlags(cmd, &mentions, &honorific)
	cmd.Flags().StringVar(&summary, "summary", "", "タイトル")
	cmd.Flags().StringVarP(&issueType, "type", "t", "", "課題種別名")
	cmd.Flags().StringVar(&resolution, "resolution", "", "完了理由名（\"\" で解除）")
	cmd.Flags().StringVar(&estimated, "estimated-hours", "", "予定時間（例: 2.5。\"\" で解除）")
	cmd.Flags().StringVar(&actual, "actual-hours", "", "実績時間（例: 2.5。\"\" で解除）")
	cmd.Flags().StringArrayVar(&attach, "attach", nil, "添付するファイルのパス（1つだけ）")

	return cmd
}

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"nuvora/users"
)

func init() {
	usersCmd.AddCommand(users2faResetCmd)
}

var users2faResetCmd = &cobra.Command{
	Use:   "2fa-reset <id|username>",
	Short: "Turn off two-factor authentication for a user",
	Long: `Turn off two-factor authentication for a user who lost both the
authenticator app and the recovery codes. The password does not change.`,
	Args: cobra.ExactArgs(1),
	RunE: withStore(func(_ *cobra.Command, args []string, st *store) error {
		username, id := parseUsernameOrID(args[0])
		var (
			user *users.User
			err  error
		)
		if username != "" {
			user, err = st.Users.Get("", false, username)
		} else {
			user, err = st.Users.Get("", false, id)
		}
		if err != nil {
			return err
		}
		if err := st.TwoFactor.Remove(user.ID); err != nil {
			return err
		}
		fmt.Printf("two-factor authentication turned off for %s\n", user.Username)
		return nil
	}, storeOptions{}),
}

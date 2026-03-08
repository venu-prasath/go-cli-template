package cmd

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/yourusername/projectname/pkg/greeter"
)

var greetCmd = &cobra.Command{
	Use:   "greet",
	Short: "Greet someone",
	Long:  `An example subcommand that greets someone by name.`,
	Run: func(cmd *cobra.Command, args []string) {
		name := viper.GetString("greet.name")
		slog.Debug("greeting", "name", name)
		fmt.Println(greeter.Greet(name))
	},
}

func init() {
	rootCmd.AddCommand(greetCmd)

	greetCmd.Flags().String("name", "World", "name of the person to greet")
	_ = viper.BindPFlag("greet.name", greetCmd.Flags().Lookup("name"))
}

package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/lumiere/openbd-cli/internal/client"
)

const (
	ExitOK      = 0
	ExitGeneral = 1
	ExitInput   = 2
	ExitNetwork = 4
)

var (
	flagPretty  bool
	flagQuiet   bool
	flagTimeout time.Duration
)

var rootCmd = &cobra.Command{
	Use:   "openbd-cli",
	Short: "CLI for OpenBD API",
	Long: `openbd-cli wraps the OpenBD API (openbd.jp).
Output is always JSON on stdout; status messages go to stderr.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(ExitGeneral)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagPretty, "pretty", false, "Pretty-print JSON output")
	rootCmd.PersistentFlags().BoolVar(&flagQuiet, "quiet", false, "Suppress stderr log output")
	rootCmd.PersistentFlags().DurationVar(&flagTimeout, "timeout", 30*time.Second, "HTTP request timeout")
}

func AddCommand(cmds ...*cobra.Command) {
	rootCmd.AddCommand(cmds...)
}

// LoadClient returns an OpenBD API Client.
func LoadClient() *client.Client {
	return client.New(flagTimeout)
}

func HandleError(err error) {
	if err == nil {
		return
	}
	var apiErr *client.APIError
	switch {
	case errors.As(err, &apiErr):
		logErr("%v", err)
		os.Exit(ExitNetwork)
	default:
		logErr("%v", err)
		os.Exit(ExitGeneral)
	}
}

func Logf(format string, args ...any) {
	logErr(format, args...)
}

func logErr(format string, args ...any) {
	if !flagQuiet {
		fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	}
}

func Pretty() bool { return flagPretty }
func Quiet() bool  { return flagQuiet }

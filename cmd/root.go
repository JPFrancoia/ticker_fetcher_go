package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(fundCmd)
	rootCmd.AddCommand(stockCmd)
	rootCmd.AddCommand(cryptoCmd)
	rootCmd.AddCommand(fiatCmd)
	rootCmd.AddCommand(indexCmd)
}

func coloredPercentage(value float64) string {
	color := "${color2}"
	if value < 0 {
		color = "${color5}"
	} else if value > 0 {
		color = "${color4}"
	}
	return fmt.Sprintf("%s%.2f %%${color2}", color, value)
}

var rootCmd = &cobra.Command{
  Use:   "ticker_fetcher",
  Short: "Fetch financial information.",
  Long: "Fetch financial information like stock tickers, funds, cryptos, etc.",
}

func Execute() {
  if err := rootCmd.Execute(); err != nil {
    fmt.Println(err)
    os.Exit(1)
  }
}

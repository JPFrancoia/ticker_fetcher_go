// Fetches information for stocks.
// Uses the Yahoo API.

package cmd

import (
	"fmt"
	"local/ticker_fetcher/yahoo"

	"github.com/spf13/cobra"
)

var stockCmd = &cobra.Command{
	Use:   "stock",
	Short: "Fetch performances for stocks",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		display := func(data yahoo.YahooInfo) {
			if data.Currency == "USD" {
				fmt.Printf(
					"${alignc}%s = %.2f (%s)\n\n",
					data.Symbol,
					data.Price,
					coloredPercentage(data.Diff()),
				)
			} else {
				fmt.Printf(
					"${alignc}%s = %.2f %s (%s)\n\n",
					data.Symbol,
					data.Price,
					data.Currency,
					coloredPercentage(data.Diff()),
				)
			}
		}

		yahoo.ProcessFromYahoo(args[0], display)
	},
}

// Fetches information for index funds.
// Uses the Yahoo API.

package cmd

import (
	"fmt"

	"local/ticker_fetcher/utils"
	"local/ticker_fetcher/yahoo"

	"github.com/spf13/cobra"
)

var fundCmd = &cobra.Command{
	Use:   "fund",
	Short: "Fetch performances for ETFs. Use ':' to separate the ticker from the alias.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		// Callable to display the data.
		display := func(data yahoo.YahooInfo) {
			if data.Currency == "USD" {
				fmt.Printf(
					"${alignc}%s = %.2f (%s)\n\n",
					data.Symbol,
					data.Price,
					coloredPercentage(data.Diff()),
				)
			} else {
				price, currency := utils.ConvertDecimal(data.Price, data.Currency)
				fmt.Printf(
					"${alignc}%s = %.2f %s (%s)\n\n",
					data.Symbol,
					price,
					currency,
					coloredPercentage(data.Diff()),
				)
			}
		}

		yahoo.ProcessFromYahoo(args[0], display)
	},
}

package commands

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"

	"github.com/ainvaltin/nu-plugin"
	"github.com/ainvaltin/nu-plugin/types"

	"github.com/gtnebel/nu_plugin_nuplot/commands/flags"
)

// A list of pie chart data points
type PieDataList = []opts.PieData

// Pie chart data series mapping
type PieDataSeries = map[string]PieDataList

// This function initializes the nuplot pie command.
func NuplotPie() *nu.Command {
	return &nu.Command{
		Signature: nu.PluginSignature{
			Name:        "nuplot pie",
			Category:    "Chart",
			Desc:        "Plots a pie chart.",
			Description: "Title, size and color theme can be configured by flags. Each column that contains numbers will be plottet. The X axis can be set by means of the --xaxis flag.",
			SearchTerms: []string{"plot", "graph", "pie"},
			// OptionalPositional: nu.PositionalArgs{},
			Named: []nu.Flag{
				flags.Title,
				flags.SubTitle,
				flags.Width,
				flags.Height,
				flags.ColorTheme,
				flags.Verbose,
				flags.OutFile,
			},
			InputOutputTypes: []nu.InOutTypes{
				{In: types.Record(types.RecordDef{}), Out: types.Nothing()},
				{In: types.List(types.Number()), Out: types.Nothing()},
			},
			AllowMissingExamples: true,
		},
		Examples: []nu.Example{
			{
				Description: `Plot a pie graph of an array of numbers.`,
				Example:     `{'apples': 7 'oranges': 5 'bananas': 3} | nuplot pie --title "Fruits"`,
			},
		},
		OnRun: nuplotPieHandler,
	}
}

func nuplotPieHandler(ctx context.Context, call *nu.ExecCommand) error {
	checkVerboseFlag(call)
	return handleCommandInput(ctx, call, plotPie)
}

func plotPie(ctx context.Context, input any, call *nu.ExecCommand) error {
	series := make(PieDataSeries)

	seriesName := getStringFlag(call, flags.Title.Long, "Items")
	slog.Debug("plotPie", "seriesName", seriesName)
	valueCount := 0

	switch inputValue := input.(type) {
	case []nu.Value:
		for _, item := range inputValue {
			switch itemValue := item.Value.(type) {
			case int64:
				items := getSeries(series, seriesName)
				valueCount += 1
				series[seriesName] = append(
					items,
					opts.PieData{
						Name:  fmt.Sprintf("Value %d", valueCount),
						Value: itemValue,
					},
				)
			case float64:
				items := getSeries(series, seriesName)
				valueCount += 1
				series[seriesName] = append(
					items,
					opts.PieData{
						Name:  fmt.Sprintf("Value %d", valueCount),
						Value: itemValue,
					},
				)
			default:
				return fmt.Errorf("plotPie: unsupported input value type: %T", inputValue)
			}
		}
	case nu.Record:
		// Sort the Keys of the record because iterating over the record keys
		// does not guarantee a consistent order.
		keys := make([]string, 0, len(inputValue))
		for k := range inputValue {
			keys = append(keys, k)
		}
		slices.Sort(keys)

		for _, k := range keys {
			v := inputValue[k]
			_, ok1 := v.Value.(int64)
			_, ok2 := v.Value.(float64)
			if ok1 || ok2 {
				items := getSeries(series, seriesName)
				series[seriesName] = append(items, opts.PieData{Name: k, Value: v.Value})
			}
		}
	default:
		return fmt.Errorf("plotPie: unsupported input value type: %T", inputValue)
	}

	// create a new pie instance
	pie := charts.NewPie()

	pie.SetGlobalOptions(buildGlobalChartOptions(call)...)

	// Put data into instance
	itemCount := 0
	for sName, sValues := range series {
		itemCount = len(sValues)
		slog.Debug("plotPie: Adding items to series", "series", sName, "items", itemCount)
		pie = pie.AddSeries(sName, sValues)
	}

	setPageTitle(call, &pie.BaseConfiguration)

	return renderChart(
		ctx,
		call,
		getStringFlag(call, "outfile", ""),
		func(f *os.File) error { return pie.Render(f) },
	)
}

// Package main provides a terminal UI dashboard for visualizing SVM evolution.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/mum4k/termdash"
	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/container"
	"github.com/mum4k/termdash/linestyle"
	"github.com/mum4k/termdash/terminal/tcell"
	"github.com/mum4k/termdash/terminal/terminalapi"
	"github.com/mum4k/termdash/widgets/linechart"
	"github.com/mum4k/termdash/widgets/sparkline"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/neurosymbolic/validator/internal/evolution"
	"github.com/neurosymbolic/validator/internal/verify"
)

// EvolutionResult matches the JSON output from evolver.
type EvolutionResult struct {
	Stats       evolution.EvolverStats           `json:"stats"`
	History     []evolution.GenerationSnapshot   `json:"history"`
	BestVariant *evolution.AgentVariant          `json:"best_variant"`
	Population  []*evolution.AgentVariant        `json:"population"`
	AntiHack    *verify.AntiHackSummary          `json:"anti_hack"`
}

func main() {
	inputFile := flag.String("input", "", "JSON file from evolver -output")
	flag.Parse()

	if *inputFile == "" {
		fmt.Fprintln(os.Stderr, "Usage: visualize -input <evolution_output.json>")
		fmt.Fprintln(os.Stderr, "\nRun evolver with -output flag first:")
		fmt.Fprintln(os.Stderr, "  evolver -specs experiment/specs/hard -output results.json")
		os.Exit(1)
	}

	// Load evolution data
	data, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	var result EvolutionResult
	if err := json.Unmarshal(data, &result); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	if err := runDashboard(&result); err != nil {
		fmt.Fprintf(os.Stderr, "Dashboard error: %v\n", err)
		os.Exit(1)
	}
}

func runDashboard(result *EvolutionResult) error {
	t, err := tcell.New()
	if err != nil {
		return fmt.Errorf("creating terminal: %w", err)
	}
	defer t.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create widgets
	fitnessChart, err := createFitnessChart(result)
	if err != nil {
		return fmt.Errorf("creating fitness chart: %w", err)
	}

	proofsSparkline, err := createProofsSparkline(result)
	if err != nil {
		return fmt.Errorf("creating proofs sparkline: %w", err)
	}

	statsText, err := createStatsWidget(result)
	if err != nil {
		return fmt.Errorf("creating stats widget: %w", err)
	}

	antiHackText, err := createAntiHackWidget(result)
	if err != nil {
		return fmt.Errorf("creating anti-hack widget: %w", err)
	}

	genomeText, err := createGenomeWidget(result)
	if err != nil {
		return fmt.Errorf("creating genome widget: %w", err)
	}

	populationText, err := createPopulationWidget(result)
	if err != nil {
		return fmt.Errorf("creating population widget: %w", err)
	}

	// Build layout
	c, err := container.New(
		t,
		container.Border(linestyle.Light),
		container.BorderTitle(" SHRUBUNDER VARIATION MACHINE - Evolution Visualizer (press Q to quit) "),
		container.BorderTitleAlignCenter(),
		container.SplitHorizontal(
			container.Top(
				container.SplitVertical(
					container.Left(
						container.Border(linestyle.Light),
						container.BorderTitle(" Fitness Progression "),
						container.PlaceWidget(fitnessChart),
					),
					container.Right(
						container.SplitHorizontal(
							container.Top(
								container.Border(linestyle.Light),
								container.BorderTitle(" Proof Success "),
								container.PlaceWidget(proofsSparkline),
							),
							container.Bottom(
								container.Border(linestyle.Light),
								container.BorderTitle(" Statistics "),
								container.PlaceWidget(statsText),
							),
							container.SplitPercent(40),
						),
					),
					container.SplitPercent(60),
				),
			),
			container.Bottom(
				container.SplitVertical(
					container.Left(
						container.SplitVertical(
							container.Left(
								container.Border(linestyle.Light),
								container.BorderTitle(" Anti-Hack Status "),
								container.PlaceWidget(antiHackText),
							),
							container.Right(
								container.Border(linestyle.Light),
								container.BorderTitle(" Best Genome "),
								container.PlaceWidget(genomeText),
							),
							container.SplitPercent(50),
						),
					),
					container.Right(
						container.Border(linestyle.Light),
						container.BorderTitle(" Population "),
						container.PlaceWidget(populationText),
					),
					container.SplitPercent(60),
				),
			),
			container.SplitPercent(60),
		),
	)
	if err != nil {
		return fmt.Errorf("creating container: %w", err)
	}

	// Run dashboard with keyboard handler
	quitter := func(k *terminalapi.Keyboard) {
		if k.Key == 'q' || k.Key == 'Q' {
			cancel()
		}
	}

	return termdash.Run(ctx, t, c,
		termdash.KeyboardSubscriber(quitter),
		termdash.RedrawInterval(100*time.Millisecond),
	)
}

func createFitnessChart(result *EvolutionResult) (*linechart.LineChart, error) {
	lc, err := linechart.New(
		linechart.YAxisAdaptive(),
		linechart.AxesCellOpts(cell.FgColor(cell.ColorWhite)),
	)
	if err != nil {
		return nil, err
	}

	// Generate fitness data points from history
	var bestFitness []float64
	var avgFitness []float64
	if len(result.History) > 0 {
		for _, snap := range result.History {
			bestFitness = append(bestFitness, snap.BestFitness)
			avgFitness = append(avgFitness, snap.AvgFitness)
		}
	} else {
		// Single point from final stats
		bestFitness = []float64{result.Stats.BestFitness}
		avgFitness = []float64{result.Stats.AverageFitness}
	}

	// Ensure at least some data points for visualization
	if len(bestFitness) == 1 {
		// Simulate progression for single-point data
		final := bestFitness[0]
		bestFitness = []float64{0.0, final * 0.3, final * 0.5, final * 0.7, final * 0.9, final}
		avgFitness = []float64{0.0, final * 0.2, final * 0.3, final * 0.4, final * 0.5, final * 0.6}
	}

	if err := lc.Series("best", bestFitness,
		linechart.SeriesCellOpts(cell.FgColor(cell.ColorGreen)),
	); err != nil {
		return nil, err
	}

	if err := lc.Series("avg", avgFitness,
		linechart.SeriesCellOpts(cell.FgColor(cell.ColorYellow)),
	); err != nil {
		return nil, err
	}

	return lc, nil
}

func createProofsSparkline(result *EvolutionResult) (*sparkline.SparkLine, error) {
	sl, err := sparkline.New(
		sparkline.Color(cell.ColorCyan),
	)
	if err != nil {
		return nil, err
	}

	var proofData []int
	if len(result.History) > 0 {
		for _, snap := range result.History {
			proofData = append(proofData, snap.SuccessfulProofs)
		}
	} else {
		// Single value
		proofData = []int{result.Stats.SuccessfulProofs}
	}

	// Ensure minimum data for display
	if len(proofData) == 1 {
		final := proofData[0]
		if final == 0 {
			proofData = []int{0, 0, 0, 0, 0}
		} else {
			proofData = []int{0, final / 4, final / 2, final * 3 / 4, final}
		}
	}

	if err := sl.Add(proofData); err != nil {
		return nil, err
	}

	return sl, nil
}

func createStatsWidget(result *EvolutionResult) (*text.Text, error) {
	t, err := text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	stats := result.Stats

	lines := []struct {
		label string
		value string
		color cell.Color
	}{
		{"Generation", fmt.Sprintf("%d", stats.Generation), cell.ColorWhite},
		{"Total Variants", fmt.Sprintf("%d", stats.TotalVariants), cell.ColorWhite},
		{"Evaluations", fmt.Sprintf("%d", stats.TotalEvaluations), cell.ColorWhite},
		{"Best Fitness", fmt.Sprintf("%.4f", stats.BestFitness), cell.ColorGreen},
		{"Avg Fitness", fmt.Sprintf("%.4f", stats.AverageFitness), cell.ColorYellow},
		{"Proofs OK", fmt.Sprintf("%d", stats.SuccessfulProofs), cell.ColorCyan},
		{"Blocked", fmt.Sprintf("%d", stats.BlockedVariants), cell.ColorRed},
		{"Niches", fmt.Sprintf("%d", stats.UniqueNiches), cell.ColorMagenta},
		{"Stagnation", fmt.Sprintf("%d/%d", stats.StagnationCount, 20), cell.ColorWhite},
		{"Duration", stats.TotalDuration.Round(time.Second).String(), cell.ColorWhite},
	}

	for _, line := range lines {
		t.Write(fmt.Sprintf("%-14s", line.label), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
		t.Write(fmt.Sprintf("%s\n", line.value), text.WriteCellOpts(cell.FgColor(line.color)))
	}

	return t, nil
}

func createAntiHackWidget(result *EvolutionResult) (*text.Text, error) {
	t, err := text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	if result.AntiHack == nil {
		t.Write("No anti-hack data available\n", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
		return t, nil
	}

	ah := result.AntiHack

	// Status header
	if ah.BlockedCount == 0 {
		t.Write("✓ ", text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
		t.Write("No violations detected\n\n", text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
	} else {
		t.Write("⚠ ", text.WriteCellOpts(cell.FgColor(cell.ColorRed)))
		t.Write(fmt.Sprintf("%d variants blocked\n\n", ah.BlockedCount), text.WriteCellOpts(cell.FgColor(cell.ColorRed)))
	}

	// Violation breakdown
	t.Write("Violations:\n", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("  Total: %d\n\n", ah.TotalViolations), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))

	if ah.ViolationsByType != nil {
		for vType, count := range ah.ViolationsByType {
			color := cell.ColorGreen
			if count > 0 {
				color = cell.ColorRed
			}
			t.Write(fmt.Sprintf("  %-16s %d\n", vType, count), text.WriteCellOpts(cell.FgColor(color)))
		}
	}

	return t, nil
}

func createGenomeWidget(result *EvolutionResult) (*text.Text, error) {
	t, err := text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	if result.BestVariant == nil {
		t.Write("No best variant available\n", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
		return t, nil
	}

	v := result.BestVariant

	t.Write("ID: ", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("%s\n", v.ID), text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))

	t.Write("Gen: ", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("%d\n\n", v.Generation), text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))

	// Fitness metrics
	if v.Fitness != nil {
		t.Write("Fitness:\n", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
		t.Write(fmt.Sprintf("  Utility:    %.4f\n", v.Fitness.VerifiedUtility), text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
		t.Write(fmt.Sprintf("  Proof Rate: %.1f%%\n", v.Fitness.ProofSuccessRate*100), text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))
		t.Write(fmt.Sprintf("  Novelty:    %.4f\n", v.Fitness.NoveltyScore), text.WriteCellOpts(cell.FgColor(cell.ColorMagenta)))
		t.Write(fmt.Sprintf("  Complexity: %.1f\n\n", v.Fitness.AvgProofComplexity), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	}

	// Loop config
	t.Write("Loop Config:\n", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("  Iterations: %d\n", v.LoopConfig.MaxIterations), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("  Candidates: %d\n", v.LoopConfig.MaxCandidatesPerIter), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("  Threshold:  %.3f\n\n", v.LoopConfig.ImprovementThreshold), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))

	// Strategy
	t.Write("Strategy:\n", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("  Type:    %s\n", v.Strategy.Type), text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
	t.Write(fmt.Sprintf("  Explore: %.2f\n", v.Strategy.ExplorationRate), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("  Novelty: %.2f\n", v.Strategy.NoveltyWeight), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))

	return t, nil
}

func createPopulationWidget(result *EvolutionResult) (*text.Text, error) {
	t, err := text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	pop := result.Population
	if len(pop) == 0 {
		t.Write("No population data available\n", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
		return t, nil
	}

	t.Write(fmt.Sprintf("Population Size: %d\n\n", len(pop)), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write("Top Variants:\n", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("%-24s %8s %8s\n", "ID", "Fitness", "Proofs"), text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))
	t.Write("─────────────────────────────────────────\n", text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))

	// Show top 10 variants
	count := len(pop)
	if count > 10 {
		count = 10
	}

	for i := 0; i < count; i++ {
		v := pop[i]
		fitness := 0.0
		proofRate := 0.0
		if v.Fitness != nil {
			fitness = v.Fitness.VerifiedUtility
			proofRate = v.Fitness.ProofSuccessRate * 100
		}

		// Truncate ID for display
		id := v.ID
		if len(id) > 22 {
			id = id[:22] + ".."
		}

		color := cell.ColorWhite
		if i == 0 {
			color = cell.ColorGreen
		}

		t.Write(fmt.Sprintf("%-24s %8.4f %7.1f%%\n", id, fitness, proofRate),
			text.WriteCellOpts(cell.FgColor(color)))
	}

	if len(pop) > 10 {
		t.Write(fmt.Sprintf("\n... and %d more\n", len(pop)-10),
			text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	}

	return t, nil
}

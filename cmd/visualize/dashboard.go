package main

import (
	"context"
	"fmt"
	"sync"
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

// Dashboard provides a live-updating TUI for evolution visualization.
type Dashboard struct {
	term     *tcell.Terminal
	ctx      context.Context
	cancel   context.CancelFunc
	updateCh chan *EvolutionResult

	// Widgets
	fitnessChart    *linechart.LineChart
	proofsSparkline *sparkline.SparkLine
	statsText       *text.Text
	antiHackText    *text.Text
	genomeText      *text.Text
	populationText  *text.Text

	// Data
	history []evolution.GenerationSnapshot
	result  *EvolutionResult
	mu      sync.RWMutex
}

// NewDashboard creates a new dashboard instance.
func NewDashboard() (*Dashboard, error) {
	t, err := tcell.New()
	if err != nil {
		return nil, fmt.Errorf("creating terminal: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	d := &Dashboard{
		term:     t,
		ctx:      ctx,
		cancel:   cancel,
		updateCh: make(chan *EvolutionResult, 10),
		history:  make([]evolution.GenerationSnapshot, 0),
		result: &EvolutionResult{
			Stats:    evolution.EvolverStats{},
			History:  make([]evolution.GenerationSnapshot, 0),
			AntiHack: &verify.AntiHackSummary{},
		},
	}

	// Initialize widgets
	if err := d.initWidgets(); err != nil {
		t.Close()
		return nil, err
	}

	return d, nil
}

func (d *Dashboard) initWidgets() error {
	var err error

	d.fitnessChart, err = linechart.New(
		linechart.YAxisAdaptive(),
		linechart.AxesCellOpts(cell.FgColor(cell.ColorWhite)),
	)
	if err != nil {
		return err
	}

	d.proofsSparkline, err = sparkline.New(
		sparkline.Color(cell.ColorCyan),
	)
	if err != nil {
		return err
	}

	d.statsText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return err
	}

	d.antiHackText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return err
	}

	d.genomeText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return err
	}

	d.populationText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return err
	}

	// Initialize with placeholder data
	d.updateWidgets()

	return nil
}

// Run starts the dashboard and blocks until closed.
func (d *Dashboard) Run() error {
	// Build container
	c, err := d.buildContainer()
	if err != nil {
		return err
	}

	// Start update goroutine
	go d.updateLoop()

	// Keyboard handler
	quitter := func(k *terminalapi.Keyboard) {
		if k.Key == 'q' || k.Key == 'Q' {
			d.cancel()
		}
	}

	return termdash.Run(d.ctx, d.term, c,
		termdash.KeyboardSubscriber(quitter),
		termdash.RedrawInterval(100*time.Millisecond),
	)
}

// Close shuts down the dashboard.
func (d *Dashboard) Close() {
	d.cancel()
	d.term.Close()
}

// Update sends new data to the dashboard.
func (d *Dashboard) Update(result *EvolutionResult) {
	select {
	case d.updateCh <- result:
	default:
		// Drop update if channel is full
	}
}

// UpdateSnapshot adds a generation snapshot.
func (d *Dashboard) UpdateSnapshot(snap evolution.GenerationSnapshot, stats evolution.EvolverStats, best *evolution.AgentVariant, hackSummary *verify.AntiHackSummary) {
	d.mu.Lock()
	d.history = append(d.history, snap)
	d.result = &EvolutionResult{
		Stats:       stats,
		History:     d.history,
		BestVariant: best,
		AntiHack:    hackSummary,
	}
	d.mu.Unlock()

	d.Update(d.result)
}

func (d *Dashboard) updateLoop() {
	for {
		select {
		case <-d.ctx.Done():
			return
		case result := <-d.updateCh:
			d.mu.Lock()
			d.result = result
			d.history = result.History
			d.mu.Unlock()
			d.updateWidgets()
		}
	}
}

func (d *Dashboard) updateWidgets() {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Update fitness chart
	if len(d.history) > 0 {
		var bestData, avgData []float64
		for _, snap := range d.history {
			bestData = append(bestData, snap.BestFitness)
			avgData = append(avgData, snap.AvgFitness)
		}
		d.fitnessChart.Series("best", bestData, linechart.SeriesCellOpts(cell.FgColor(cell.ColorGreen)))
		d.fitnessChart.Series("avg", avgData, linechart.SeriesCellOpts(cell.FgColor(cell.ColorYellow)))
	}

	// Update proofs sparkline
	if len(d.history) > 0 {
		var proofData []int
		for _, snap := range d.history {
			proofData = append(proofData, snap.SuccessfulProofs)
		}
		d.proofsSparkline.Add(proofData)
	}

	// Update stats
	d.statsText.Reset()
	stats := d.result.Stats
	d.writeStatLine(d.statsText, "Generation", fmt.Sprintf("%d", stats.Generation), cell.ColorWhite)
	d.writeStatLine(d.statsText, "Variants", fmt.Sprintf("%d", stats.TotalVariants), cell.ColorWhite)
	d.writeStatLine(d.statsText, "Evaluations", fmt.Sprintf("%d", stats.TotalEvaluations), cell.ColorWhite)
	d.writeStatLine(d.statsText, "Best Fitness", fmt.Sprintf("%.4f", stats.BestFitness), cell.ColorGreen)
	d.writeStatLine(d.statsText, "Avg Fitness", fmt.Sprintf("%.4f", stats.AverageFitness), cell.ColorYellow)
	d.writeStatLine(d.statsText, "Proofs OK", fmt.Sprintf("%d", stats.SuccessfulProofs), cell.ColorCyan)
	d.writeStatLine(d.statsText, "Blocked", fmt.Sprintf("%d", stats.BlockedVariants), cell.ColorRed)
	d.writeStatLine(d.statsText, "Niches", fmt.Sprintf("%d", stats.UniqueNiches), cell.ColorMagenta)

	// Update anti-hack
	d.antiHackText.Reset()
	if d.result.AntiHack != nil {
		ah := d.result.AntiHack
		if ah.BlockedCount == 0 {
			d.antiHackText.Write("✓ No violations\n", text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
		} else {
			d.antiHackText.Write(fmt.Sprintf("⚠ %d blocked\n", ah.BlockedCount), text.WriteCellOpts(cell.FgColor(cell.ColorRed)))
		}
		d.antiHackText.Write(fmt.Sprintf("\nTotal: %d\n", ah.TotalViolations), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	}

	// Update genome
	d.genomeText.Reset()
	if d.result.BestVariant != nil {
		v := d.result.BestVariant
		d.genomeText.Write(fmt.Sprintf("ID: %s\n", v.ID), text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))
		d.genomeText.Write(fmt.Sprintf("Gen: %d\n", v.Generation), text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
		if v.Fitness != nil {
			d.genomeText.Write(fmt.Sprintf("Utility: %.4f\n", v.Fitness.VerifiedUtility), text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
		}
		d.genomeText.Write(fmt.Sprintf("Strategy: %s\n", v.Strategy.Type), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	}

	// Update population
	d.populationText.Reset()
	if len(d.result.Population) > 0 {
		d.populationText.Write(fmt.Sprintf("Size: %d\n\n", len(d.result.Population)), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
		count := len(d.result.Population)
		if count > 5 {
			count = 5
		}
		for i := 0; i < count; i++ {
			v := d.result.Population[i]
			fitness := 0.0
			if v.Fitness != nil {
				fitness = v.Fitness.VerifiedUtility
			}
			d.populationText.Write(fmt.Sprintf("%.4f %s\n", fitness, truncateID(v.ID, 20)),
				text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
		}
	}
}

func (d *Dashboard) writeStatLine(t *text.Text, label, value string, color cell.Color) {
	t.Write(fmt.Sprintf("%-12s", label), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("%s\n", value), text.WriteCellOpts(cell.FgColor(color)))
}

func truncateID(id string, maxLen int) string {
	if len(id) <= maxLen {
		return id
	}
	return id[:maxLen-2] + ".."
}

func (d *Dashboard) buildContainer() (*container.Container, error) {
	return container.New(
		d.term,
		container.Border(linestyle.Light),
		container.BorderTitle(" SHRUBUNDER VARIATION MACHINE - Live Dashboard (Q to quit) "),
		container.BorderTitleAlignCenter(),
		container.SplitHorizontal(
			container.Top(
				container.SplitVertical(
					container.Left(
						container.Border(linestyle.Light),
						container.BorderTitle(" Fitness (green=best, yellow=avg) "),
						container.PlaceWidget(d.fitnessChart),
					),
					container.Right(
						container.SplitHorizontal(
							container.Top(
								container.Border(linestyle.Light),
								container.BorderTitle(" Proofs "),
								container.PlaceWidget(d.proofsSparkline),
							),
							container.Bottom(
								container.Border(linestyle.Light),
								container.BorderTitle(" Stats "),
								container.PlaceWidget(d.statsText),
							),
							container.SplitPercent(35),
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
								container.BorderTitle(" Anti-Hack "),
								container.PlaceWidget(d.antiHackText),
							),
							container.Right(
								container.Border(linestyle.Light),
								container.BorderTitle(" Best Genome "),
								container.PlaceWidget(d.genomeText),
							),
							container.SplitPercent(45),
						),
					),
					container.Right(
						container.Border(linestyle.Light),
						container.BorderTitle(" Population "),
						container.PlaceWidget(d.populationText),
					),
					container.SplitPercent(55),
				),
			),
			container.SplitPercent(60),
		),
	)
}

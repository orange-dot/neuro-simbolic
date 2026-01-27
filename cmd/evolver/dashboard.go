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

// LiveDashboard provides real-time visualization during evolution.
type LiveDashboard struct {
	term   *tcell.Terminal
	ctx    context.Context
	cancel context.CancelFunc

	// Widgets
	fitnessChart    *linechart.LineChart
	proofsSparkline *sparkline.SparkLine
	statsText       *text.Text
	antiHackText    *text.Text
	genomeText      *text.Text
	statusText      *text.Text

	// Data
	history   []evolution.GenerationSnapshot
	stats     evolution.EvolverStats
	best      *evolution.AgentVariant
	antiHack  *verify.AntiHackSummary
	isRunning bool
	mu        sync.RWMutex

	// Update channel
	updateCh chan struct{}
}

// NewLiveDashboard creates a dashboard for real-time evolution visualization.
func NewLiveDashboard() (*LiveDashboard, error) {
	t, err := tcell.New()
	if err != nil {
		return nil, fmt.Errorf("creating terminal: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	d := &LiveDashboard{
		term:      t,
		ctx:       ctx,
		cancel:    cancel,
		history:   make([]evolution.GenerationSnapshot, 0),
		isRunning: true,
		updateCh:  make(chan struct{}, 100),
	}

	if err := d.initWidgets(); err != nil {
		t.Close()
		return nil, err
	}

	return d, nil
}

func (d *LiveDashboard) initWidgets() error {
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

	d.statusText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return err
	}

	d.statusText.Write("Starting evolution...\n", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))

	return nil
}

// Run starts the dashboard UI loop.
func (d *LiveDashboard) Run() error {
	c, err := d.buildContainer()
	if err != nil {
		return err
	}

	// Update loop
	go d.updateLoop()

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

// Stop signals the dashboard to stop.
func (d *LiveDashboard) Stop() {
	d.mu.Lock()
	d.isRunning = false
	d.mu.Unlock()
	d.triggerUpdate()
}

// Close cleans up resources.
func (d *LiveDashboard) Close() {
	d.cancel()
	d.term.Close()
}

// Context returns the dashboard's context for cancellation.
func (d *LiveDashboard) Context() context.Context {
	return d.ctx
}

// OnGeneration handles generation completion events.
func (d *LiveDashboard) OnGeneration(gen int, stats evolution.EvolverStats, pop []*evolution.AgentVariant) {
	d.mu.Lock()
	d.stats = stats
	snap := evolution.SnapshotFromStats(stats, len(pop))
	d.history = append(d.history, snap)
	d.mu.Unlock()
	d.triggerUpdate()
}

// OnNewBest handles new best variant events.
func (d *LiveDashboard) OnNewBest(variant *evolution.AgentVariant) {
	d.mu.Lock()
	d.best = variant
	d.mu.Unlock()
	d.triggerUpdate()
}

// OnAntiHackUpdate updates anti-hack status.
func (d *LiveDashboard) OnAntiHackUpdate(summary *verify.AntiHackSummary) {
	d.mu.Lock()
	d.antiHack = summary
	d.mu.Unlock()
	d.triggerUpdate()
}

func (d *LiveDashboard) triggerUpdate() {
	select {
	case d.updateCh <- struct{}{}:
	default:
	}
}

func (d *LiveDashboard) updateLoop() {
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-d.updateCh:
			d.updateWidgets()
		}
	}
}

func (d *LiveDashboard) updateWidgets() {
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
	d.writeStatLine(d.statsText, "Generation", fmt.Sprintf("%d", d.stats.Generation), cell.ColorWhite)
	d.writeStatLine(d.statsText, "Variants", fmt.Sprintf("%d", d.stats.TotalVariants), cell.ColorWhite)
	d.writeStatLine(d.statsText, "Evaluations", fmt.Sprintf("%d", d.stats.TotalEvaluations), cell.ColorWhite)
	d.writeStatLine(d.statsText, "Best Fitness", fmt.Sprintf("%.4f", d.stats.BestFitness), cell.ColorGreen)
	d.writeStatLine(d.statsText, "Avg Fitness", fmt.Sprintf("%.4f", d.stats.AverageFitness), cell.ColorYellow)
	d.writeStatLine(d.statsText, "Proofs OK", fmt.Sprintf("%d", d.stats.SuccessfulProofs), cell.ColorCyan)
	d.writeStatLine(d.statsText, "Blocked", fmt.Sprintf("%d", d.stats.BlockedVariants), cell.ColorRed)
	d.writeStatLine(d.statsText, "Niches", fmt.Sprintf("%d", d.stats.UniqueNiches), cell.ColorMagenta)
	d.writeStatLine(d.statsText, "Stagnation", fmt.Sprintf("%d", d.stats.StagnationCount), cell.ColorWhite)

	// Update anti-hack
	d.antiHackText.Reset()
	if d.antiHack != nil {
		if d.antiHack.BlockedCount == 0 {
			d.antiHackText.Write("✓ No violations\n", text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
		} else {
			d.antiHackText.Write(fmt.Sprintf("⚠ %d blocked\n", d.antiHack.BlockedCount), text.WriteCellOpts(cell.FgColor(cell.ColorRed)))
		}
		d.antiHackText.Write(fmt.Sprintf("Total: %d\n", d.antiHack.TotalViolations), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	} else {
		d.antiHackText.Write("No data yet\n", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
	}

	// Update genome
	d.genomeText.Reset()
	if d.best != nil {
		id := d.best.ID
		if len(id) > 25 {
			id = id[:25] + ".."
		}
		d.genomeText.Write(fmt.Sprintf("ID: %s\n", id), text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))
		d.genomeText.Write(fmt.Sprintf("Gen: %d\n", d.best.Generation), text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
		if d.best.Fitness != nil {
			d.genomeText.Write(fmt.Sprintf("Utility: %.4f\n", d.best.Fitness.VerifiedUtility), text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
			d.genomeText.Write(fmt.Sprintf("Proofs: %.1f%%\n", d.best.Fitness.ProofSuccessRate*100), text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))
		}
		d.genomeText.Write(fmt.Sprintf("Strategy: %s\n", d.best.Strategy.Type), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	} else {
		d.genomeText.Write("No best variant yet\n", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
	}

	// Update status
	d.statusText.Reset()
	if d.isRunning {
		d.statusText.Write("● RUNNING\n", text.WriteCellOpts(cell.FgColor(cell.ColorGreen)))
		d.statusText.Write(fmt.Sprintf("Time: %v\n", d.stats.TotalDuration.Round(time.Second)), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	} else {
		d.statusText.Write("■ COMPLETE\n", text.WriteCellOpts(cell.FgColor(cell.ColorCyan)))
		d.statusText.Write(fmt.Sprintf("Total: %v\n", d.stats.TotalDuration.Round(time.Second)), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
		d.statusText.Write("\nPress Q to exit", text.WriteCellOpts(cell.FgColor(cell.ColorYellow)))
	}
}

func (d *LiveDashboard) writeStatLine(t *text.Text, label, value string, color cell.Color) {
	t.Write(fmt.Sprintf("%-12s", label), text.WriteCellOpts(cell.FgColor(cell.ColorWhite)))
	t.Write(fmt.Sprintf("%s\n", value), text.WriteCellOpts(cell.FgColor(color)))
}

func (d *LiveDashboard) buildContainer() (*container.Container, error) {
	return container.New(
		d.term,
		container.Border(linestyle.Light),
		container.BorderTitle(" SHRUBUNDER VARIATION MACHINE - Live (Q to quit) "),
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
								container.BorderTitle(" Proof Success "),
								container.PlaceWidget(d.proofsSparkline),
							),
							container.Bottom(
								container.Border(linestyle.Light),
								container.BorderTitle(" Statistics "),
								container.PlaceWidget(d.statsText),
							),
							container.SplitPercent(30),
						),
					),
					container.SplitPercent(55),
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
							container.SplitPercent(40),
						),
					),
					container.Right(
						container.Border(linestyle.Light),
						container.BorderTitle(" Status "),
						container.PlaceWidget(d.statusText),
					),
					container.SplitPercent(70),
				),
			),
			container.SplitPercent(65),
		),
	)
}

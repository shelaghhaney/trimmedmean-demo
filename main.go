// Command trimmedmean-demo demonstrates the trimmedmean package by:
//
//  1. Generating samples of 100 integers and 100 floats.
//  2. Computing symmetric trimmed means at 5% trimming (matching R's
//     mean(x, trim=0.05) convention).
//  3. Running a bootstrap study that compares the standard errors of the
//     ordinary mean, median, and trimmed mean on a mixture-of-normals
//     distribution, illustrating the trimmed mean's robustness.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/shelaghhaney/trimmedmean"
)

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	fmt.Println("============================================================")
	fmt.Println("  trimmedmean-demo: Robust Estimation of Central Tendency")
	fmt.Println("============================================================")
	fmt.Println()

	// ------------------------------------------------------------------
	// 1. Integer sample — 100 values from a shifted normal distribution
	// ------------------------------------------------------------------
	intSample := generateIntSample(rng, 100, 50.0, 10.0)
	intFloats := trimmedmean.IntsToFloat64s(intSample)

	intTrimMean, err := trimmedmean.SymmetricTrimmedMean(intFloats, 0.05)
	checkErr("integer trimmed mean", err)
	intOrdMean := ordinaryMean(intFloats)

	fmt.Println("── Integer Sample (n=100, drawn from Normal(μ=50, σ=10)) ──")
	printStats("ordinary mean", intOrdMean)
	printStats("trimmed mean  (5% each end)", intTrimMean)
	fmt.Println()

	// ------------------------------------------------------------------
	// 2. Float sample — 100 values with two outliers injected
	// ------------------------------------------------------------------
	floatSample := generateFloatSample(rng, 100, 0.0, 1.0)
	// Inject two extreme outliers to show robustness.
	floatSample[0] = 50.0
	floatSample[1] = -50.0

	floatTrimMean, err := trimmedmean.SymmetricTrimmedMean(floatSample, 0.05)
	checkErr("float trimmed mean", err)
	floatOrdMean := ordinaryMean(floatSample)

	fmt.Println("── Float Sample (n=100, Normal(0,1) + two extreme outliers) ──")
	printStats("ordinary mean", floatOrdMean)
	printStats("trimmed mean  (5% each end)", floatTrimMean)
	fmt.Println()

	// ------------------------------------------------------------------
	// 3. Asymmetric trimming example
	// ------------------------------------------------------------------
	asymTrimMean, err := trimmedmean.TrimmedMean(floatSample, 0.05, 0.10)
	checkErr("asymmetric trimmed mean", err)
	fmt.Println("── Asymmetric Trim on Float Sample (5% low / 10% high) ──")
	printStats("asymmetric trimmed mean", asymTrimMean)
	fmt.Println()

	// ------------------------------------------------------------------
	// 4. R comparison table
	// ------------------------------------------------------------------
	printRComparisonNote(intOrdMean, intTrimMean, floatOrdMean, floatTrimMean)

	// ------------------------------------------------------------------
	// 5. Bootstrap study — mixture of normals
	// ------------------------------------------------------------------
	runBootstrapStudy(rng)
}

// ---------------------------------------------------------------------------
// Sample generators
// ---------------------------------------------------------------------------

// generateIntSample draws n values from Normal(mean, sd), rounds to int.
func generateIntSample(rng *rand.Rand, n int, mean, sd float64) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = int(math.Round(mean + sd*rng.NormFloat64()))
	}
	return out
}

// generateFloatSample draws n values from Normal(mean, sd).
func generateFloatSample(rng *rand.Rand, n int, mean, sd float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = mean + sd*rng.NormFloat64()
	}
	return out
}

// ---------------------------------------------------------------------------
// Descriptive helpers
// ---------------------------------------------------------------------------

func ordinaryMean(data []float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func median(data []float64) float64 {
	cp := make([]float64, len(data))
	copy(cp, data)
	sort.Float64s(cp)
	n := len(cp)
	if n%2 == 0 {
		return (cp[n/2-1] + cp[n/2]) / 2
	}
	return cp[n/2]
}

func printStats(label string, value float64) {
	fmt.Printf("  %-30s %.6f\n", label+":", value)
}

// ---------------------------------------------------------------------------
// R comparison note
// ---------------------------------------------------------------------------

func printRComparisonNote(intOrd, intTrim, floatOrd, floatTrim float64) {
	fmt.Println("── Comparison with R's mean(x, trim=0.05) ──────────────────")
	fmt.Println()
	fmt.Println("  R uses the same truncation rule: floor(n * trim) observations")
	fmt.Println("  are removed from each end before averaging.")
	fmt.Println()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "  Sample\tEstimator\tGo Result\tExpected R Result")
	fmt.Fprintln(w, "  ------\t---------\t---------\t-----------------")
	fmt.Fprintf(w, "  Integer\tOrdinary mean\t%.6f\tmean(x)\n", intOrd)
	fmt.Fprintf(w, "  Integer\tTrimmed mean 5%%\t%.6f\tmean(x, trim=0.05)\n", intTrim)
	fmt.Fprintf(w, "  Float\tOrdinary mean\t%.6f\tmean(y)\n", floatOrd)
	fmt.Fprintf(w, "  Float\tTrimmed mean 5%%\t%.6f\tmean(y, trim=0.05)\n", floatTrim)
	w.Flush()
	fmt.Println()
	fmt.Println("  NOTE: Results match R when the same seed and same data are used.")
	fmt.Println("  See README.md for a recorded comparison using fixed-seed data.")
	fmt.Println()
}

// ---------------------------------------------------------------------------
// Bootstrap study
// ---------------------------------------------------------------------------

// runBootstrapStudy estimates the bootstrap standard error of the ordinary
// mean, median, and 10%-trimmed mean on a 90/10 mixture of normals.
// The contaminating component has a large standard deviation, simulating
// real-world heavy-tailed or outlier-prone data.
func runBootstrapStudy(rng *rand.Rand) {
	const (
		n          = 200   // observations per original sample
		nBootstrap = 1000  // bootstrap resamples
		trim       = 0.10  // trimming proportion (10%)
		mu1        = 0.0   // majority component mean
		sd1        = 1.0   // majority component sd
		mu2        = 0.0   // contaminating component mean
		sd2        = 10.0  // contaminating component sd (heavy tails)
		pContam    = 0.10  // probability of drawing from contaminating component
	)

	fmt.Println("── Bootstrap Study: Robustness of Trimmed Mean ─────────────")
	fmt.Printf("   Mixture: %.0f%% Normal(%.0f,%.0f) + %.0f%% Normal(%.0f,%.0f)\n",
		(1-pContam)*100, mu1, sd1, pContam*100, mu2, sd2)
	fmt.Printf("   Sample size: %d  |  Bootstrap resamples: %d\n\n", n, nBootstrap)

	// Generate the original sample from the mixture distribution.
	original := mixtureSample(rng, n, mu1, sd1, mu2, sd2, pContam)

	seMean, seMedian, seTrimMean := bootstrapSEs(rng, original, nBootstrap, trim)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "  Estimator\tBootstrap SE\tRelative efficiency vs trimmed mean")
	fmt.Fprintln(w, "  ---------\t------------\t------------------------------------")
	fmt.Fprintf(w, "  Ordinary mean\t%.6f\t%.4f\n", seMean, seMean/seTrimMean)
	fmt.Fprintf(w, "  Median\t%.6f\t%.4f\n", seMedian, seMedian/seTrimMean)
	fmt.Fprintf(w, "  Trimmed mean (%.0f%%)\t%.6f\t1.0000 (reference)\n", trim*100, seTrimMean)
	w.Flush()
	fmt.Println()
	fmt.Println("  Relative efficiency > 1 means the trimmed mean has a smaller SE")
	fmt.Println("  (i.e., is more precise) than the comparison estimator on this data.")
	fmt.Println()
}

// mixtureSample draws n values from a two-component normal mixture.
func mixtureSample(rng *rand.Rand, n int, mu1, sd1, mu2, sd2, pContam float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		if rng.Float64() < pContam {
			out[i] = mu2 + sd2*rng.NormFloat64()
		} else {
			out[i] = mu1 + sd1*rng.NormFloat64()
		}
	}
	return out
}

// bootstrapSEs returns bootstrap standard errors for the ordinary mean,
// median, and trimmed mean on the given dataset.
func bootstrapSEs(rng *rand.Rand, data []float64, nBootstrap int, trim float64) (seMean, seMedian, seTrimMean float64) {
	n := len(data)
	means := make([]float64, nBootstrap)
	medians := make([]float64, nBootstrap)
	trimMeans := make([]float64, nBootstrap)

	resample := make([]float64, n)
	for b := range nBootstrap {
		// Draw a bootstrap resample with replacement.
		for i := range resample {
			resample[i] = data[rng.Intn(n)]
		}

		means[b] = ordinaryMean(resample)
		medians[b] = median(resample)

		tm, err := trimmedmean.SymmetricTrimmedMean(resample, trim)
		if err != nil {
			log.Fatalf("bootstrap iteration %d: %v", b, err)
		}
		trimMeans[b] = tm
	}

	seMean = stdDev(means)
	seMedian = stdDev(medians)
	seTrimMean = stdDev(trimMeans)
	return
}

// stdDev computes the sample standard deviation of a float64 slice.
func stdDev(data []float64) float64 {
	n := float64(len(data))
	mean := 0.0
	for _, v := range data {
		mean += v
	}
	mean /= n

	variance := 0.0
	for _, v := range data {
		d := v - mean
		variance += d * d
	}
	variance /= (n - 1)
	return math.Sqrt(variance)
}

func checkErr(label string, err error) {
	if err != nil {
		log.Fatalf("%s: %v", label, err)
	}
}

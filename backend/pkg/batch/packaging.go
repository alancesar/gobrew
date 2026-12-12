package batch

import (
	"errors"
	"strings"
	"time"

	"gobrew/pkg/measure/volume"
)

const (
	// volumeEpsilon absorbs float error when deriving packaging losses.
	volumeEpsilon = 1e-9
)

type (
	// Packaging records how a batch was packaged: keg volume, bottles, losses
	// and batch label. A batch has at most one packaging record. The packaging
	// date lives on [Batch.PackagedOn].
	Packaging struct {
		// KegVolume is the volume filled into a keg; nil when none was kegged.
		KegVolume *volume.Volume
		// BottleCount is the number of bottles filled; zero when none were
		// bottled. Must be given together with BottleSize.
		BottleCount int
		// BottleSize is the volume of each bottle; nil when none were bottled.
		// Must be given together with BottleCount.
		BottleSize *volume.Volume
		// Losses is the packaging loss volume; nil falls back in the report to
		// the fermenter measurement minus the total packaged volume when
		// available and non-negative.
		Losses *volume.Volume
		// Label is the batch label or code (e.g. "PQ-07"); empty when not
		// given.
		Label string
	}

	// PackagingReport is the packaging of a batch, derived by [NewReport].
	PackagingReport struct {
		// PackagedOn is [Batch.PackagedOn]; zero while not packaged.
		PackagedOn time.Time
		// Day is n in "Dn", from the brew day (D0) to PackagedOn; nil when
		// either date is zero.
		Day *int
		// Packaging is the recorded packaging step; nil while not recorded.
		Packaging *Packaging
		// BottleVolume is BottleCount × BottleSize; nil when no bottles were
		// recorded.
		BottleVolume *volume.Volume
		// TotalVolume is KegVolume + BottleVolume; nil while neither was
		// recorded.
		TotalVolume *volume.Volume
		// Losses is Packaging.Losses when recorded, else the fermenter
		// measurement minus TotalVolume when a fermenter measurement exists
		// and is at least TotalVolume; nil otherwise.
		Losses *volume.Volume
	}
)

// newPackagingReport derives the packaging of b from its log.
func newPackagingReport(b Batch, log Log) PackagingReport {
	report := PackagingReport{
		PackagedOn: b.PackagedOn,
		Day:        eventDay(b, b.PackagedOn),
	}
	if log.Packaging == nil {
		return report
	}

	p := *log.Packaging
	report.Packaging = &p

	var totalLiters float64

	if p.KegVolume != nil {
		totalLiters += p.KegVolume.InLiters()
	}

	if p.BottleCount > 0 && p.BottleSize != nil {
		bv := volume.NewInLiter(float64(p.BottleCount) * p.BottleSize.InLiters())
		report.BottleVolume = &bv
		totalLiters += bv.InLiters()
	}

	if totalLiters > 0 {
		total := volume.NewInLiter(totalLiters)
		report.TotalVolume = &total
	}

	report.Losses = packagingLosses(p, report.TotalVolume, log.volume(FermenterPoint))

	return report
}

// Validate returns every problem in the packaging, joined, each wrapping
// [ErrInvalidLog]. Keg volume and bottle size, when given, must be positive;
// bottle count and bottle size must be given together; losses, when given,
// must not be negative; and at least one of keg volume, bottles, losses or
// label must be set.
func (p Packaging) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if p.KegVolume != nil && !positive(p.KegVolume.Amount()) {
		invalid("keg volume must be positive, got %v", *p.KegVolume)
	}

	p.validateBottles(invalid)

	if p.Losses != nil && (!finite(p.Losses.Amount()) || p.Losses.Amount() < 0) {
		invalid("losses must not be negative, got %v", *p.Losses)
	}

	if p.KegVolume == nil && p.BottleCount <= 0 && p.BottleSize == nil &&
		p.Losses == nil && strings.TrimSpace(p.Label) == "" {
		invalid("packaging has no volume, losses or label")
	}

	return errors.Join(errs...)
}

// validateBottles reports invalid bottle count or size, or only one of them
// being set.
func (p Packaging) validateBottles(invalid func(format string, args ...any)) {
	if p.BottleCount < 0 {
		invalid("bottle count must not be negative, got %d", p.BottleCount)
	}

	if p.BottleSize != nil && !positive(p.BottleSize.Amount()) {
		invalid("bottle size must be positive, got %v", *p.BottleSize)
	}

	if p.BottleCount > 0 && p.BottleSize == nil {
		invalid("bottles need a bottle size")
	}

	if p.BottleCount == 0 && p.BottleSize != nil {
		invalid("bottle size needs a positive bottle count")
	}
}

// packagingLosses returns the recorded losses of p, or derives fermenter minus
// total packaged volume when both are available and non-negative.
func packagingLosses(p Packaging, total, fermenter *volume.Volume) *volume.Volume {
	if p.Losses != nil {
		l := *p.Losses

		return &l
	}

	if total == nil || fermenter == nil {
		return nil
	}

	diff := fermenter.InLiters() - total.InLiters()
	if diff < -volumeEpsilon {
		return nil
	}

	l := volume.NewInLiter(max(diff, 0))

	return &l
}

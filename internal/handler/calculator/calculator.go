package calculator

import (
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/alcohol"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/hop"
)

type (
	// Handler serves the calculator endpoints. It holds no state.
	Handler struct {
		responder *handler.Responder
	}
)

// NewHandler returns a Handler that answers through responder.
func NewHandler(responder *handler.Responder) *Handler {
	return &Handler{
		responder: responder,
	}
}

// Routes returns the calculator routes, to be mounted at /calculators.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/alcohol", h.Alcohol)
	r.Post("/refractometer", h.Refractometer)
	r.Post("/carbonation/forced", h.ForcedCarbonation)
	r.Post("/carbonation/priming", h.Priming)
	r.Post("/ibu", h.Bitterness)
	r.Post("/color", h.Color)
	r.Post("/efficiency", h.Efficiency)

	return r
}

// Alcohol serves the ABV, ABW and apparent attenuation of an original and a
// final gravity, in SG or Brix.
func (h Handler) Alcohol(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q alcoholRequest) (presenter.AlcoholResult, error) {
		og, fg, err := q.densities()
		if err != nil {
			return presenter.AlcoholResult{}, err
		}

		return presenter.NewAlcoholResult(alcohol.CalculateStrength(og, fg)), nil
	})
}

// Refractometer serves the SG of a refractometer reading: the original
// gravity corrected by the wort correction factor and, when a final reading
// is given, the final gravity corrected for alcohol.
func (h Handler) Refractometer(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q refractometerRequest) (presenter.RefractometerResult, error) {
		if err := q.validate(); err != nil {
			return presenter.RefractometerResult{}, err
		}

		wcf := q.wortCorrection()
		result := presenter.RefractometerResult{OG: density.FromRefractometer(q.OGBrix, wcf).InSG()}

		if q.FGBrix != nil {
			fg := density.RefractometerCorrection(density.NewInBrix(q.OGBrix), density.NewInBrix(*q.FGBrix), wcf).InSG()
			result.FG = &fg
		}

		return result, nil
	})
}

// ForcedCarbonation serves the volumes of CO₂ a keg holds at equilibrium.
func (h Handler) ForcedCarbonation(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q forcedCarbonationRequest) (presenter.ForcedCarbonationResult, error) {
		if err := q.validate(); err != nil {
			return presenter.ForcedCarbonationResult{}, err
		}

		volumes := pressure.VolumesOfCarbonationAtElevation(
			pressure.NewInBar(q.PressureBar), temperature.NewInCelsius(q.TemperatureC), q.ElevationM)

		return presenter.ForcedCarbonationResult{VolumesCO2: volumes}, nil
	})
}

// Priming serves the mass of sugar that carbonates a volume of beer in the
// bottle to a target of volumes of CO₂.
func (h Handler) Priming(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q primingRequest) (presenter.PrimingResult, error) {
		if err := q.validate(); err != nil {
			return presenter.PrimingResult{}, err
		}

		sugar, err := carbonation.ParseSugar(q.Sugar)
		if err != nil {
			return presenter.PrimingResult{}, err
		}

		highest := temperature.NewInCelsius(q.TemperatureC)
		grams := carbonation.PrimingSugar(q.TargetVolumes, highest, volume.NewInLiter(q.VolumeL), sugar)

		return presenter.PrimingResult{
			ResidualCO2: carbonation.ResidualCO2(highest),
			Sugar:       sugar.String(),
			SugarG:      grams.InGrams(),
		}, nil
	})
}

// Bitterness serves the IBU of a hop schedule, in total and per hop, and its
// BU:GU ratio against the boil gravity.
func (h Handler) Bitterness(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q bitternessRequest) (presenter.BitternessResult, error) {
		if err := q.validate(); err != nil {
			return presenter.BitternessResult{}, err
		}

		req := q.request()

		bitterness, err := q.hops().ExpectedBitterness(req)
		if err != nil {
			return presenter.BitternessResult{}, err
		}

		return presenter.BitternessResult{
			IBU:    bitterness.Total(),
			PerHop: bitterness.Additions,
			BUGU:   hop.BUGU(bitterness.Total(), req.WortGravity),
		}, nil
	})
}

// Color serves the SRM, EBC and shade of the beer a grist makes in a batch.
func (h Handler) Color(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q colorRequest) (presenter.ColorResult, error) {
		if err := q.validate(); err != nil {
			return presenter.ColorResult{}, err
		}

		return presenter.NewColorResult(toFermentables(q.Fermentables).ExpectedColor(volume.NewInLiter(q.BatchSizeL))), nil
	})
}

// Efficiency serves the brewhouse efficiency into the kettle that a gravity
// reading implies, for the pre-boil wort or the wort at the end of the boil.
func (h Handler) Efficiency(w http.ResponseWriter, r *http.Request) {
	calculate(h, w, r, func(q efficiencyRequest) (presenter.EfficiencyResult, error) {
		if err := q.validate(); err != nil {
			return presenter.EfficiencyResult{}, err
		}

		list := toFermentables(q.Fermentables)
		measured, wort := density.NewInSG(q.MeasuredGravity), volume.NewInLiter(q.VolumeL)

		efficiency := list.Efficiency(measured, wort)
		if q.PreBoil {
			efficiency = list.PreBoilEfficiency(measured, wort)
		}

		if math.IsNaN(efficiency) || math.IsInf(efficiency, 0) {
			return presenter.EfficiencyResult{}, invalid("fermentables must include a mashed grain or adjunct")
		}

		return presenter.EfficiencyResult{Efficiency: efficiency}, nil
	})
}

// calculate decodes the body into a Req, runs compute and renders its result,
// or the error that maps to a 400.
func calculate[Req, Res any](h Handler, w http.ResponseWriter, r *http.Request, compute func(Req) (Res, error)) {
	req, err := handler.Decode[Req](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	result, err := compute(req)

	h.responder.Respond(w, r, result, err)
}

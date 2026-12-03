package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-playground/validator/v10"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/presenter"
	"gobrew/pkg/recipe/hop"
	"net/http"
)

type (
	Calculate struct{}
)

func NewCalculate() *Calculate {
	return &Calculate{}
}

func (c Calculate) Bitterness(w http.ResponseWriter, r *http.Request) {
	var payload presenter.CalculateBitternessRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	v := validator.New()
	err := v.Struct(payload)
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, validationError := range validationErrors {
			fmt.Println(validationError.Error())
		}
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	hops := make(hop.Hops, len(payload.Hops), len(payload.Hops))
	for i, h := range payload.Hops {
		hops[i] = h.ToDomain()
	}

	// sg after the boiling
	wortGravity := payload.WortGravity.ToDomain()
	// volume after the boiling
	wortVolume := payload.WortVolume.ToDomain()
	// final volume; if some water is added after the boiling, this amount should increase. if empty, use the wort volume
	var batchSize volume.Volume
	if payload.BatchSize != nil {
		batchSize = payload.BatchSize.ToDomain()
	} else {
		batchSize = wortVolume
	}

	method := hop.Method(payload.Method)
	ibu := hops.ExpectedBitterness(wortGravity, wortVolume, batchSize, method)

	w.Header().Add("Content-Type", "application/json")
	_, _ = w.Write([]byte(fmt.Sprintf(`{"method":"%s","ibu":%f}`, method, ibu)))
}

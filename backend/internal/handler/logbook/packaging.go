package logbook

import (
	"net/http"

	"gobrew/internal/handler"
)

// SaveCarbonation records how the batch was carbonated, replacing the one already
// recorded.
func (h Handler) SaveCarbonation(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[carbonationRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	v, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveCarbonation(r.Context(), id, v))
}

// DeleteCarbonation removes the carbonation of the batch.
func (h Handler) DeleteCarbonation(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteCarbonation(r.Context(), id))
}

// SavePackaging records how the batch was packaged, replacing the one already
// recorded.
func (h Handler) SavePackaging(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[packagingRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SavePackaging(r.Context(), id, req.toDomain()))
}

// DeletePackaging removes the packaging of the batch.
func (h Handler) DeletePackaging(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeletePackaging(r.Context(), id))
}

// SaveConditioning records the conditioning of the batch, replacing the one already
// recorded.
func (h Handler) SaveConditioning(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[conditioningRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	v, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveConditioning(r.Context(), id, v))
}

// DeleteConditioning removes the conditioning of the batch.
func (h Handler) DeleteConditioning(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteConditioning(r.Context(), id))
}

// SaveTasting records the tasting of the batch, replacing the one already
// recorded.
func (h Handler) SaveTasting(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[tastingRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	v, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveTasting(r.Context(), id, v))
}

// DeleteTasting removes the tasting of the batch.
func (h Handler) DeleteTasting(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteTasting(r.Context(), id))
}

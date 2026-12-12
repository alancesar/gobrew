package logbook

import (
	"net/http"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
)

// AddEvent stores the event in the body and serves it with its ID.
func (h Handler) AddEvent(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[eventRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	e, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	created, err := h.logbook.AddEvent(r.Context(), id, e)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewEvent(created), nil)
}

// UpdateEvent replaces the event with the ID in the URL by the one in the
// body and serves it.
func (h Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, eventID, err := batchResource(r, eventParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[eventRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	e, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	e.ID = eventID

	if err := h.logbook.UpdateEvent(r.Context(), id, e); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewEvent(e), nil)
}

// DeleteEvent removes the event with the ID in the URL.
func (h Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, eventID, err := batchResource(r, eventParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteEvent(r.Context(), id, eventID))
}

// SaveMaturation records the maturation of the batch, replacing the one
// already recorded.
func (h Handler) SaveMaturation(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[maturationRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveMaturation(r.Context(), id, m))
}

// DeleteMaturation removes the maturation of the batch.
func (h Handler) DeleteMaturation(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteMaturation(r.Context(), id))
}

// AddMaturationAddition stores the addition in the body and serves it with
// its ID.
func (h Handler) AddMaturationAddition(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[maturationAdditionRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	a, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	created, err := h.logbook.AddMaturationAddition(r.Context(), id, a)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewMaturationAddition(created), nil)
}

// UpdateMaturationAddition replaces the addition with the ID in the URL by
// the one in the body and serves it.
func (h Handler) UpdateMaturationAddition(w http.ResponseWriter, r *http.Request) {
	id, additionID, err := batchResource(r, additionParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[maturationAdditionRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	a, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	a.ID = additionID

	if err := h.logbook.UpdateMaturationAddition(r.Context(), id, a); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewMaturationAddition(a), nil)
}

// DeleteMaturationAddition removes the addition with the ID in the URL.
func (h Handler) DeleteMaturationAddition(w http.ResponseWriter, r *http.Request) {
	id, additionID, err := batchResource(r, additionParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteMaturationAddition(r.Context(), id, additionID))
}

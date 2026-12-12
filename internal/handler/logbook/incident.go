package logbook

import (
	"net/http"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
)

// AddIncident stores the incident in the body, without photos, and serves it
// with its ID.
func (h Handler) AddIncident(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[incidentRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	i, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	created, err := h.logbook.AddIncident(r.Context(), id, i)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewIncident(created), nil)
}

// UpdateIncident replaces the incident with the ID in the URL by the one in
// the body, keeping its photos, and serves it.
func (h Handler) UpdateIncident(w http.ResponseWriter, r *http.Request) {
	id, incidentID, err := batchResource(r, incidentParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[incidentRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	i, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	i.ID = incidentID

	if err := h.logbook.UpdateIncident(r.Context(), id, i); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewIncident(i), nil)
}

// DeleteIncident removes the incident with the ID in the URL, with its
// photos.
func (h Handler) DeleteIncident(w http.ResponseWriter, r *http.Request) {
	id, incidentID, err := batchResource(r, incidentParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteIncident(r.Context(), id, incidentID))
}

// RequestPhotoUpload serves where the app sends a photo of the incident: a
// signed request and the key to record it with afterwards.
func (h Handler) RequestPhotoUpload(w http.ResponseWriter, r *http.Request) {
	id, incidentID, err := batchResource(r, incidentParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[photoUploadRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	upload, err := h.logbook.RequestPhotoUpload(r.Context(), id, incidentID, req.ContentType)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewPhotoUpload(upload), nil)
}

// AddPhoto records the photo uploaded at the key in the body and serves it
// with its ID.
func (h Handler) AddPhoto(w http.ResponseWriter, r *http.Request) {
	id, incidentID, err := batchResource(r, incidentParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[photoRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	photo, err := h.logbook.AddPhoto(r.Context(), id, incidentID, req.Key)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewPhoto(photo), nil)
}

// DeletePhoto removes the photo with the ID in the URL from the incident.
func (h Handler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	id, incidentID, err := batchResource(r, incidentParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	photoID, err := handler.URLInt64(r, photoParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeletePhoto(r.Context(), id, incidentID, photoID))
}

// Photos serves the signed requests that read every photo of the batch.
func (h Handler) Photos(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	urls, err := h.logbook.PhotoURLs(r.Context(), id)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewPhotoURLs(urls), nil)
}

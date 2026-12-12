package main

import (
	"github.com/abhinavxd/libredesk/internal/autoresolve"
	"github.com/abhinavxd/libredesk/internal/envelope"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// handleGetAutoResolve returns the setting that resolves inactive conversations on its own.
func handleGetAutoResolve(r *fastglue.Request) error {
	app := r.Context.(*App)
	config, err := app.autoResolve.Get()
	if err != nil {
		return sendErrorEnvelope(r, err)
	}
	return r.SendEnvelope(config)
}

// handleUpdateAutoResolve saves the setting that resolves inactive conversations on its own.
func handleUpdateAutoResolve(r *fastglue.Request) error {
	var (
		app    = r.Context.(*App)
		config autoresolve.Config
	)
	if err := r.Decode(&config, "json"); err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.T("errors.parsingRequest"), nil, envelope.InputError)
	}
	saved, err := app.autoResolve.Save(config)
	if err != nil {
		return sendErrorEnvelope(r, err)
	}
	return r.SendEnvelope(saved)
}

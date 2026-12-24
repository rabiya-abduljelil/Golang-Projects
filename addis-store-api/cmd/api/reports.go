package main

import "net/http"

func (app *application) handleGetReportSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := app.reports.GetSummary(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": summary}, nil)
}

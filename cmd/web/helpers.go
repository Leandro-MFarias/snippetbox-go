package main

import (
	"net/http"
	"runtime/debug"
)

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()

		// Use debug.Stack() para obter o rastreamento da pilha. Isso retorna uma fatia de bytes,
		// que precisamos converter para uma string para que fique legível na entrada de log.
		trace = string(debug.Stack())
	)

	// Incluir o trace no log entry
	app.logger.Error(err.Error(), "method", method, "url", uri, "trace", trace)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

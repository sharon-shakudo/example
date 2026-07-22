// Package ui implements the server-side rendered HTML UI for the phone book.
//
// Design decisions (see plans/phone-book-backend-implementation-plan.md):
//   - D7:  SSR from Go structs with JSON tags (store.Entry).
//   - D6:  no go:embed -- the template is a Go string constant.
//   - D10: no inline JS/CSS; styles live in go/static/style.css.
package ui

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/sharon-shakudo/example/store"
)

// Handler renders the server-side UI.
type Handler struct {
	store *store.Store
	tmpl  *template.Template
}

// New creates a UI Handler backed by the given store. The HTML template is
// compiled once at startup (D6: no go:embed, defined as a Go constant).
func New(s *store.Store) (*Handler, error) {
	tmpl, err := template.New("index").Parse(indexHTML)
	if err != nil {
		return nil, fmt.Errorf("parse index template: %w", err)
	}
	return &Handler{store: s, tmpl: tmpl}, nil
}

// indexData is the template model. Entries are []*store.Entry (D7: Go structs
// with JSON tags rendered server-side).
type indexData struct {
	Entries []*store.Entry
}

// Index handles GET / -> 200 text/html with the entry list and forms.
func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	entries, err := h.store.List()
	if err != nil {
		// D9: JSON error envelope, no HTML error page.
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"error":{"code":"internal_server_error","message":"failed to list entries"}}`)
		return
	}
	if entries == nil {
		entries = []*store.Entry{}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.Execute(w, indexData{Entries: entries}); err != nil {
		// Best-effort: headers already sent, cannot change status code.
		_, _ = fmt.Fprint(w, "\n<!-- render error -->")
	}
}

// indexHTML is the SSR template. No inline JS or CSS (D10); styling is in
// go/static/style.css served via /static/. Forms use _method override for
// PUT (edit) and DELETE since HTML forms only support GET/POST natively.
const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Phone Book</title>
  <link rel="stylesheet" href="/static/style.css">
</head>
<body>
  <main>
    <h1>Phone Book</h1>

    <section class="card">
      <h2>Add Entry</h2>
      <form method="post" action="/entries" class="entry-form">
        <input type="text" name="name" placeholder="Name" required>
        <input type="text" name="phone_number" placeholder="Phone number" required>
        <button type="submit">Add</button>
      </form>
    </section>

    <section class="card">
      <h2>Entries</h2>
      {{if not .Entries}}
        <p class="empty">No entries yet.</p>
      {{else}}
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Phone</th>
            <th>Created</th>
            <th class="actions-col">Actions</th>
          </tr>
        </thead>
        <tbody>
          {{range .Entries}}
          <tr>
            <td class="name-cell">{{.Name}}</td>
            <td class="phone-cell">{{.Phone}}</td>
            <td class="time-cell">{{.CreatedAt.Format "2006-01-02 15:04"}}</td>
            <td class="actions-col">
              <form method="post" action="/entries/{{.ID}}" class="inline-form">
                <input type="hidden" name="_method" value="put">
                <input type="text" name="name" value="{{.Name}}" required>
                <input type="text" name="phone_number" value="{{.Phone}}" required>
                <button type="submit" class="btn-update">Update</button>
              </form>
              <form method="post" action="/entries/{{.ID}}" class="inline-form">
                <input type="hidden" name="_method" value="delete">
                <button type="submit" class="btn-delete">Delete</button>
              </form>
            </td>
          </tr>
          {{end}}
        </tbody>
      </table>
      {{end}}
    </section>
  </main>
</body>
</html>`

package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "modernc.org/sqlite"
)

const defaultDBPath = "/storage/wiki.db"

var wikiLinkPattern = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

type Page struct {
	Title string
	Body  string
}

type App struct {
	db        *sql.DB
	templates *template.Template
}

type viewData struct {
	Title string
	Path  string
	Body  template.HTML
}

type editData struct {
	Title string
	Path  string
	Body  string
}

func main() {
	dbPath := envOrDefault("DB_PATH", defaultDBPath)
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("create storage dir: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := initDB(db); err != nil {
		log.Fatalf("init db: %v", err)
	}

	app := &App{db: db, templates: mustTemplates()}

	mux := http.NewServeMux()
	mux.HandleFunc("/up", app.handleUp)
	mux.HandleFunc("/", app.handleRoot)
	mux.HandleFunc("/page/", app.handleView)
	mux.HandleFunc("/edit/", app.handleEdit)
	mux.HandleFunc("/save/", app.handleSave)

	addr := envOrDefault("ADDR", ":8080")
	log.Printf("wiki listening on %s using %s", addr, dbPath)
	if err := http.ListenAndServe(addr, logging(mux)); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func initDB(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS pages (
			title TEXT PRIMARY KEY,
			body TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

func mustTemplates() *template.Template {
	return template.Must(template.New("all").Parse(`
		{{define "view"}}
		<!doctype html>
		<html lang="en">
		<head>
		  <meta charset="utf-8">
		  <meta name="viewport" content="width=device-width, initial-scale=1">
		  <title>{{.Title}} - wikiwiki</title>
		  <style>
		    :root {
		      --bg: #f7f2e8;
		      --panel: #fffdf8;
		      --ink: #1f2933;
		      --accent: #a33b20;
		      --accent-soft: #f4d7c8;
		      --line: #dfd2bf;
		    }
		    * { box-sizing: border-box; }
		    body {
		      margin: 0;
		      font-family: Georgia, "Times New Roman", serif;
		      color: var(--ink);
		      background:
		        radial-gradient(circle at top left, #fff7eb 0, transparent 30%),
		        linear-gradient(180deg, #efe3cf 0%, var(--bg) 100%);
		      min-height: 100vh;
		    }
		    main {
		      max-width: 860px;
		      margin: 0 auto;
		      padding: 2rem 1rem 4rem;
		    }
		    .card {
		      background: color-mix(in srgb, var(--panel) 92%, white);
		      border: 1px solid var(--line);
		      border-radius: 20px;
		      padding: 1.5rem;
		      box-shadow: 0 18px 50px rgba(94, 63, 30, 0.08);
		    }
		    h1 { margin-top: 0; font-size: clamp(2rem, 5vw, 3.5rem); }
		    .actions, .crumbs {
		      display: flex;
		      gap: 0.75rem;
		      flex-wrap: wrap;
		      margin-bottom: 1rem;
		    }
		    a {
		      color: var(--accent);
		      text-decoration-thickness: 2px;
		      text-underline-offset: 0.15em;
		    }
		    .button {
		      display: inline-block;
		      text-decoration: none;
		      background: var(--accent);
		      color: white;
		      padding: 0.7rem 1rem;
		      border-radius: 999px;
		    }
		    .body {
		      line-height: 1.7;
		      font-size: 1.1rem;
		      word-break: break-word;
		    }
		    .hint { color: #5f6c7b; }
		    textarea {
		      width: 100%;
		      min-height: 55vh;
		      border: 1px solid var(--line);
		      border-radius: 18px;
		      padding: 1rem;
		      font: inherit;
		      background: #fffdfa;
		    }
		    button {
		      border: 0;
		      border-radius: 999px;
		      background: var(--accent);
		      color: white;
		      padding: 0.8rem 1.1rem;
		      font: inherit;
		      cursor: pointer;
		    }
		  </style>
		</head>
		<body>
		  <main>
		    <div class="card">
		      <div class="crumbs"><a href="/page/Home">Home</a></div>
		      <h1>{{.Title}}</h1>
		      <div class="actions"><a class="button" href="/edit/{{.Path}}">Edit page</a></div>
		      <div class="body">{{.Body}}</div>
		    </div>
		  </main>
		</body>
		</html>
		{{end}}

		{{define "edit"}}
		<!doctype html>
		<html lang="en">
		<head>
		  <meta charset="utf-8">
		  <meta name="viewport" content="width=device-width, initial-scale=1">
		  <title>Edit {{.Title}} - wikiwiki</title>
		  <style>
		    :root {
		      --bg: #f3efe6;
		      --panel: #fffdf8;
		      --ink: #1f2933;
		      --accent: #0f766e;
		      --line: #d9d2c4;
		    }
		    * { box-sizing: border-box; }
		    body {
		      margin: 0;
		      background:
		        linear-gradient(135deg, rgba(15,118,110,0.08), transparent 40%),
		        linear-gradient(180deg, #ece5d5 0%, var(--bg) 100%);
		      color: var(--ink);
		      font-family: Georgia, "Times New Roman", serif;
		    }
		    main {
		      max-width: 860px;
		      margin: 0 auto;
		      padding: 2rem 1rem 4rem;
		    }
		    .card {
		      background: var(--panel);
		      border: 1px solid var(--line);
		      border-radius: 20px;
		      padding: 1.5rem;
		      box-shadow: 0 18px 50px rgba(31, 41, 51, 0.08);
		    }
		    h1 { margin-top: 0; font-size: clamp(2rem, 5vw, 3.2rem); }
		    a { color: var(--accent); }
		    p { color: #52606d; }
		    textarea {
		      width: 100%;
		      min-height: 55vh;
		      border: 1px solid var(--line);
		      border-radius: 18px;
		      padding: 1rem;
		      font: inherit;
		      background: #fffdfa;
		    }
		    button {
		      border: 0;
		      border-radius: 999px;
		      background: var(--accent);
		      color: white;
		      padding: 0.8rem 1.1rem;
		      font: inherit;
		      cursor: pointer;
		      margin-top: 1rem;
		    }
		  </style>
		</head>
		<body>
		  <main>
		    <div class="card">
		      <a href="/page/{{.Path}}">Back to page</a>
		      <h1>Edit {{.Title}}</h1>
		      <p>Use <code>[[Page Name]]</code> anywhere in the text to link to another page.</p>
		      <form action="/save/{{.Path}}" method="post">
		        <textarea name="body">{{.Body}}</textarea>
		        <div><button type="submit">Save page</button></div>
		      </form>
		    </div>
		  </main>
		</body>
		</html>
		{{end}}
	`))
}

func (a *App) handleUp(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/up" {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (a *App) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/page/Home", http.StatusFound)
}

func (a *App) handleView(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	title, ok := pageTitleFromPath(r.URL.Path, "/page/")
	if !ok {
		http.NotFound(w, r)
		return
	}

	page, err := a.loadPage(title)
	if errors.Is(err, sql.ErrNoRows) {
		page = Page{Title: title, Body: fmt.Sprintf("This page does not exist yet. Create it and start linking with [[Home]].")}
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := viewData{Title: page.Title, Path: url.PathEscape(page.Title), Body: renderBody(page.Body)}
	if err := a.templates.ExecuteTemplate(w, "view", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *App) handleEdit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	title, ok := pageTitleFromPath(r.URL.Path, "/edit/")
	if !ok {
		http.NotFound(w, r)
		return
	}

	page, err := a.loadPage(title)
	if errors.Is(err, sql.ErrNoRows) {
		page = Page{Title: title}
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := a.templates.ExecuteTemplate(w, "edit", editData{Title: page.Title, Path: url.PathEscape(page.Title), Body: page.Body}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *App) handleSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	title, ok := pageTitleFromPath(r.URL.Path, "/save/")
	if !ok {
		http.NotFound(w, r)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	body := strings.TrimSpace(r.FormValue("body"))
	if _, err := a.db.Exec(`
		INSERT INTO pages(title, body, updated_at)
		VALUES(?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(title) DO UPDATE SET body=excluded.body, updated_at=CURRENT_TIMESTAMP
	`, title, body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/page/"+url.PathEscape(title), http.StatusFound)
}

func (a *App) loadPage(title string) (Page, error) {
	var page Page
	err := a.db.QueryRow(`SELECT title, body FROM pages WHERE title = ?`, title).Scan(&page.Title, &page.Body)
	return page, err
}

func pageTitleFromPath(path, prefix string) (string, bool) {
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	raw := strings.TrimPrefix(path, prefix)
	raw = strings.Trim(raw, "/")
	if raw == "" {
		return "", false
	}
	title, err := url.PathUnescape(raw)
	if err != nil || strings.TrimSpace(title) == "" {
		return "", false
	}
	return title, true
}

func renderBody(body string) template.HTML {
	escaped := html.EscapeString(body)
	linked := wikiLinkPattern.ReplaceAllStringFunc(escaped, func(match string) string {
		parts := wikiLinkPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return match
		}
		title := strings.TrimSpace(html.UnescapeString(parts[1]))
		if title == "" {
			return match
		}
		label := html.EscapeString(title)
		href := "/page/" + url.PathEscape(title)
		return fmt.Sprintf(`<a href="%s">%s</a>`, href, label)
	})
	withBreaks := strings.ReplaceAll(linked, "\n", "<br>\n")
	return template.HTML(withBreaks)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

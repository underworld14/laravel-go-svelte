package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// embeddedPublic serves the public directory that the binary embeds, so a
// deploy needs only the binary. Laravel serves public files and reads the
// Vite manifest from disk, so a file on disk always wins: `npm run dev` and a
// fresh `npm run build` behave as they do without the embedded copy.
type embeddedPublic struct {
	files    fs.FS
	manifest map[string]viteChunk
	hash     string
}

type viteChunk struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

// newEmbeddedPublic returns nil when files is nil, such as in tests.
func newEmbeddedPublic(files fs.FS) (*embeddedPublic, error) {
	if files == nil {
		return nil, nil
	}

	public := &embeddedPublic{files: files}
	raw, err := fs.ReadFile(files, "build/manifest.json")
	if err != nil {
		// A binary built before `npm run build` still serves the other files.
		return public, nil
	}
	if err := json.Unmarshal(raw, &public.manifest); err != nil {
		return nil, fmt.Errorf("embedded Vite manifest: %w", err)
	}
	hash := fnv.New64a()
	hash.Write(raw)
	public.hash = fmt.Sprintf("%016x", hash.Sum64())

	return public, nil
}

// Handle serves an embedded file when the public directory on disk lacks it.
func (p *embeddedPublic) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return next(r)
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "hot" || !fs.ValidPath(name) {
		return next(r)
	}
	if info, err := fs.Stat(p.files, name); err != nil || !info.Mode().IsRegular() {
		return next(r)
	}
	if _, err := os.Stat(config.From(r).App.PublicPath(name)); err == nil {
		return next(r)
	}

	return web.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, hr *http.Request) {
		if strings.HasPrefix(name, "build/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFileFS(w, hr, p.files, name)
	}))(r)
}

// onDisk reports whether Laravel's own Vite helpers should answer: while the
// development server runs, or when public/build holds a manifest.
func (p *embeddedPublic) onDisk(ctx context.Context) bool {
	assets := vite.From(ctx)
	if _, hot := assets.HotURL(); hot {
		return true
	}
	_, err := assets.ManifestHash()

	return err == nil || p.manifest == nil
}

// viewFuncs replaces the vite and viteAsset view helpers with versions that
// fall back to the embedded build.
func (p *embeddedPublic) viewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"vite": func(entries ...string) (template.HTML, error) {
			if p.onDisk(ctx) {
				return view.Funcs(ctx)["vite"].(func(...string) (template.HTML, error))(entries...)
			}

			return p.tags(ctx, entries)
		},
		"viteAsset": func(file string) (string, error) {
			if p.onDisk(ctx) {
				return view.Funcs(ctx)["viteAsset"].(func(string) (string, error))(file)
			}
			chunk, ok := p.manifest[strings.TrimPrefix(file, "/")]
			if !ok {
				return "", fmt.Errorf("vite: %s isn't in the embedded manifest: add it to the plugin's assets and build again", file)
			}

			return "/build/" + chunk.File, nil
		},
	}
}

// version is the Inertia asset version, which changes with each build.
func (p *embeddedPublic) version(r *web.Request) string {
	if p.onDisk(r) {
		hash, _ := vite.From(r).ManifestHash()

		return hash
	}

	return p.hash
}

// tags writes the stylesheet, preload and script tags for entries, in the
// same order as Laravel's vite helper.
func (p *embeddedPublic) tags(ctx context.Context, entries []string) (template.HTML, error) {
	var stylesheets, preloads, scripts []string
	for _, entry := range entries {
		chunk, ok := p.manifest[entry]
		if !ok {
			return "", fmt.Errorf("vite: %s isn't in the embedded manifest: add it to the plugin's input and build again", entry)
		}
		p.collect(entry, map[string]bool{}, &stylesheets, &preloads)
		if strings.HasSuffix(chunk.File, ".css") {
			stylesheets = appendUnique(stylesheets, chunk.File)
		} else {
			scripts = appendUnique(scripts, chunk.File)
		}
	}

	nonce := ""
	if value := vite.CSPNonce(ctx); value != "" {
		nonce = ` nonce="` + html.EscapeString(value) + `"`
	}
	var tags []string
	for _, file := range stylesheets {
		tags = append(tags, `<link rel="stylesheet" href="/build/`+html.EscapeString(file)+`"`+nonce+`>`)
	}
	for _, file := range preloads {
		if !slices.Contains(scripts, file) {
			tags = append(tags, `<link rel="modulepreload" href="/build/`+html.EscapeString(file)+`"`+nonce+`>`)
		}
	}
	for _, file := range scripts {
		tags = append(tags, `<script type="module" src="/build/`+html.EscapeString(file)+`"`+nonce+`></script>`)
	}

	return template.HTML(strings.Join(tags, "\n")), nil
}

// collect gathers the stylesheets and modules that key imports, imported
// stylesheets first, so a chunk's own styles win the cascade.
func (p *embeddedPublic) collect(key string, visited map[string]bool, stylesheets, preloads *[]string) {
	if visited[key] {
		return
	}
	visited[key] = true

	chunk, ok := p.manifest[key]
	if !ok {
		return
	}
	for _, imported := range chunk.Imports {
		if dependency, ok := p.manifest[imported]; ok {
			*preloads = appendUnique(*preloads, dependency.File)
		}
		p.collect(imported, visited, stylesheets, preloads)
	}
	for _, css := range chunk.CSS {
		*stylesheets = appendUnique(*stylesheets, css)
	}
}

func appendUnique(list []string, value string) []string {
	if slices.Contains(list, value) {
		return list
	}

	return append(list, value)
}

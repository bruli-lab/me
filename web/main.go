// Command portfolio builds the static site: one page per content/<lang>.json.
//
//	go run . -out dist
//
// English goes to dist/index.html and any other language to dist/<lang>/index.html.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultLang = "en"
	baseURL     = "https://me.bru-li.me/"
)

type link struct {
	Code, Name, Href, URL string
	Current               bool
}

func main() {
	out := flag.String("out", "dist", "output directory")
	flag.Parse()
	if err := build(*out); err != nil {
		log.Fatal(err)
	}
}

func build(out string) error {
	tpl, err := template.New("page.html").Option("missingkey=error").ParseFiles("page.html")
	if err != nil {
		return err
	}
	files, err := filepath.Glob("content/*.json")
	if err != nil {
		return err
	}
	pages := map[string]map[string]any{}
	var langs []string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var page map[string]any
		if err := json.Unmarshal(raw, &page); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		lang := strings.TrimSuffix(filepath.Base(f), ".json")
		pages[lang] = page
		langs = append(langs, lang)
	}
	for _, lang := range langs {
		page := pages[lang]
		page["lang"] = lang
		page["root"] = baseURL
		page["url"] = pageURL(lang)
		page["shareImage"] = baseURL + "share/" + lang + ".png"
		page["person"] = person(lang, page)
		page["languages"] = switcher(lang, langs, pages)
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, page); err != nil {
			return fmt.Errorf("%s: %w", lang, err)
		}
		dir := out
		if lang != defaultLang {
			dir = filepath.Join(out, lang)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), buf.Bytes(), 0o644); err != nil {
			return err
		}
	}
	static := []string{"favicon.svg"}
	for _, lang := range langs {
		static = append(static, "share/"+lang+".png")
	}
	for _, f := range static {
		if err := copyFile(f, filepath.Join(out, f)); err != nil {
			return err
		}
	}
	robots := "User-agent: *\nAllow: /\n\nSitemap: " + baseURL + "sitemap.xml\n"
	if err := os.WriteFile(filepath.Join(out, "robots.txt"), []byte(robots), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "sitemap.xml"), []byte(sitemap(langs)), 0o644)
}

func copyFile(from, to string) error {
	raw, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, raw, 0o644)
}

// sitemap lists every language, each with links to its translations.
func sitemap(langs []string) string {
	var alternates, b strings.Builder
	for _, l := range langs {
		fmt.Fprintf(&alternates, "    <xhtml:link rel=\"alternate\" hreflang=%q href=%q/>\n", l, pageURL(l))
	}
	fmt.Fprintf(&alternates, "    <xhtml:link rel=\"alternate\" hreflang=\"x-default\" href=%q/>\n", baseURL)
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
`)
	for _, l := range langs {
		fmt.Fprintf(&b, "  <url>\n    <loc>%s</loc>\n%s  </url>\n", pageURL(l), alternates.String())
	}
	b.WriteString("</urlset>\n")
	return b.String()
}

// person is the structured data (schema.org) that tells search engines who the site is about.
func person(lang string, page map[string]any) map[string]any {
	return map[string]any{
		"@context":    "https://schema.org",
		"@type":       "ProfilePage",
		"url":         pageURL(lang),
		"inLanguage":  lang,
		"name":        page["title"],
		"description": page["description"],
		"mainEntity": map[string]any{
			"@type":         "Person",
			"@id":           baseURL + "#person",
			"name":          page["name"],
			"alternateName": "Pablo Braulio",
			"url":           baseURL,
			"jobTitle":      "Senior Backend Go Developer",
			"worksFor":      map[string]any{"@type": "Organization", "name": "Schwarz IT Barcelona"},
			"address": map[string]any{
				"@type":           "PostalAddress",
				"addressLocality": "Sabadell",
				"addressRegion":   "Barcelona",
				"addressCountry":  "ES",
			},
			"knowsAbout":    []string{"Go", "Distributed systems", "Microservices", "Kubernetes", "Domain-driven design", "Hexagonal architecture", "Event-driven architecture", "PostgreSQL", "NATS", "gRPC"},
			"knowsLanguage": []string{"es", "ca", "en"},
			"sameAs": []string{
				"https://www.linkedin.com/in/pablobraulio",
				"https://github.com/bruli",
				"https://github.com/bruli-lab",
			},
		},
	}
}

// pageURL is the public address of a language.
func pageURL(lang string) string {
	if lang == defaultLang {
		return baseURL
	}
	return baseURL + lang + "/"
}

// switcher lists the languages for the menu, English first. With a single language it is empty.
func switcher(current string, langs []string, pages map[string]map[string]any) []link {
	if len(langs) < 2 {
		return nil
	}
	root := ""
	if current != defaultLang {
		root = "../"
	}
	var links []link
	for _, l := range langs {
		item := link{l, fmt.Sprint(pages[l]["languageName"]), root + l + "/index.html", pageURL(l), l == current}
		if l == defaultLang {
			item.Href = root + "index.html"
			links = append([]link{item}, links...)
			continue
		}
		links = append(links, item)
	}
	return links
}

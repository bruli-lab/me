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
	icon, err := os.ReadFile("favicon.svg")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "favicon.svg"), icon, 0o644)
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

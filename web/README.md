# Portfolio

Source of [me.bru-li.me](https://me.bru-li.me): a static site generated with Go, with no dependencies.

    go run . -out dist

- `content/<lang>.json`: all the texts, in English, Spanish and Catalan. English is the default, in `dist/index.html`. The others go to `dist/<lang>/index.html`.
- `page.html`: layout, styles and illustrations, shared by every language.
- `share/<lang>.png`: the image that LinkedIn and others show with the link, 1200 × 630. The title is drawn in it, so it needs a new image if the title changes.
- `main.go`: also writes the structured data, `sitemap.xml` and `robots.txt`.

To change a text, edit it in the three files. To add a language, copy `content/en.json` to `content/<lang>.json` and
translate the values, and add its `share/<lang>.png`. The language links in the menu are generated.

The `Portfolio` workflow builds the site in every pull request and publishes it to GitHub Pages from `master`.

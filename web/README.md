# Portfolio

Source of [me.bru-li.me](https://me.bru-li.me): a static site generated with Go, with no dependencies.

    go run . -out dist

- `content/<lang>.json`: all the texts, in English, Spanish and Catalan. English is the default, in `dist/index.html`. The others go to `dist/<lang>/index.html`.
- `page.html`: layout, styles and illustrations, shared by every language.

To change a text, edit it in the three files. To add a language, copy `content/en.json` to `content/<lang>.json` and
translate the values. The language links in the menu are generated.

The `Portfolio` workflow builds the site in every pull request and publishes it to GitHub Pages from `master`.

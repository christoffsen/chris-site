# chris-site

The source of Chris Elder's personal website. See it live at
[celder.ca](https://celder.ca).

The site is static HTML and CSS made by a small generator written in Go,
using only the standard library. There is no framework and no package
manager. Two small scripts handle the colours menu and the contact
details.

## Building

You need Go 1.22 or later. Nothing is downloaded.

```sh
go run ./cmd/build
python3 -m http.server -d dist
```

Then open http://localhost:8000. The build writes to `dist/`, which isn't
committed.

The build fails if any of these checks fail:

- a colour pair in `static/css/schemes.css` is below its contrast target
- a page has inline CSS or JavaScript (`<style>`, `style=`, `on…=`, or a
  `<script>` without `src`), which the site's Content Security Policy
  would block
- a page is missing `lang`, has an image without `alt`, has more or fewer
  than one `h1`, skips a heading level, repeats an id, has a form control
  without a label, or has a link or button with no name
- a link points to a page or `#id` that isn't built

`go test ./...` runs the same checks, plus tests of the checks themselves.

## Layout

- `cmd/build/`: the generator's entry point
- `internal/build/`: content loading and templating
- `internal/check/`: the build's checks
- `content/`: site settings and the CV, as JSON
- `templates/`: HTML templates
- `static/css/`: the stylesheets, joined in cascade-layer order (reset,
  tokens, schemes, layout, components)
- `static/fonts/`: IBM Plex Mono Bold, used for the title

## Conventions

Code and file names use American spelling ("color") and underscores.
Documentation uses Canadian English. Commit subjects start with the branch
name and say why the change was made.

## Copyright

Copyright © 2026 Chris Elder. All rights reserved.

IBM Plex Mono is copyright © 2017 IBM Corp., used under the SIL Open Font
License 1.1. Its licence is in `static/fonts/OFL.txt`.

package web

import "embed"

//go:embed templates/index.html static/css/app.css static/js/app.js static/js/cards.js static/js/vendor/*.mjs
var Assets embed.FS

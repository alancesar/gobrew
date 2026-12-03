swagger:
	mkdir -p docs/dist
	redocly build-docs docs/specs/gobrew.yaml -t docs/template.hbs --output docs/dist/index.html

# Everything that a change needs before it is ready. "make check" is what runs on every pull request.

.PHONY: check test quick lint fmt app start demo live pack images

check: lint test app
	cd app && npm run typecheck && npm test && npm run e2e

# All the tests of the engine. They talk to a real server, the teahouse.
test:
	go test -race ./...

quick:
	go test ./...

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

app: app/node_modules
	cd app && npm run build

app/node_modules: app/package-lock.json
	cd app && npm ci
	touch app/node_modules

start: app/node_modules
	cd app && npm start

# Opens the app with the teahouse, a small server that has one of each thing.
demo: app/node_modules
	cd app && npm run demo

# The tests of the app, slowly, one window at a time, with a line that says what happens.
live: app
	cd app && npm run live

# An app for this computer, in app/release.
pack: app/node_modules
	cd app && npm run pack

# Draws docs/assets again, from the real app.
images: app
	go run ./tools/brand
	cd app && npm run shots

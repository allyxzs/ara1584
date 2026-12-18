.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1584-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1584 demo
grafico:
	./bin/ara1584 grafico assets/grafico.svg
serve:
	./bin/ara1584 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1584 grafico /tmp/ara1584-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1584-grafico-check.svg
	./bin/ara1584 demo > /dev/null
	./bin/ara1584 review exemplo/bookings.json > /dev/null
clean:
	rm -rf target __pycache__ node_modules dist bin/.ara1584-bin
	find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true

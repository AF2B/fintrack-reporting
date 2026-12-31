# The service draws with Typst. The Makefile includes this file.

export TYPST_BINARY ?= $(CURDIR)/bin/typst
export FONTS_DIR    ?= $(CURDIR)/fonts

.PHONY: run

run: bin/typst ## Start the service on http://127.0.0.1:8083
	cabal run --verbose=1 fintrack-reporting -- serve

test bench: bin/typst

bin/typst: scripts/install-typst.sh
	scripts/install-typst.sh bin
	touch bin/typst

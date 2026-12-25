# Targets that only a service needs; the Makefile includes this file.

# `make run` starts the service; any other command: make run ARGS="version"
ARGS  ?= serve
IMAGE ?= $(APP):local

# The report is typeset by a pinned Typst, never by the one of the machine.
export TYPST_BINARY ?= $(CURDIR)/$(BUILD_DIR)/typst
export FONTS_DIR    ?= $(CURDIR)/fonts

.PHONY: image typst

run test fuzz bench: typst

typst: $(BUILD_DIR)/typst ## Install the pinned Typst

$(BUILD_DIR)/typst: scripts/install-typst.sh
	scripts/install-typst.sh $(BUILD_DIR)
	touch $@

image: ## Build the container image
	docker build --tag $(IMAGE) .

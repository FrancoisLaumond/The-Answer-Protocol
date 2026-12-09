SERVER_DIR = ./cmd/server
CLI_DIR = ./cmd/cli
GUI_DIR = ./cmd/gui
BIN_DIR = bin

HOST = localhost
PORT = 4242
ARGS=

# ---------- Go in goinfre ----------
GO_VERSION ?= 1.23.4
GOINFRE    ?= /goinfre/$(shell whoami)
GO_HOME    := $(GOINFRE)/go
GO_OS      := $(shell uname -s | tr '[:upper:]' '[:lower:]')
GO_ARCH    := $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
GO_URL     := https://go.dev/dl/go$(GO_VERSION).$(GO_OS)-$(GO_ARCH).tar.gz

export GOPATH     := $(GOINFRE)/go-path
export GOCACHE    := $(GOINFRE)/go-cache
export GOMODCACHE := $(GOPATH)/pkg/mod
export PATH       := $(GO_HOME)/bin:$(GOPATH)/bin:$(PATH)

# ---------- GUI (Fyne / GLFW, X11 only) ----------
GO_TAGS  = -tags x11
STUB_DIR = $(GOINFRE)/stub-libs
X11_LIBS = Xrandr Xxf86vm Xi Xcursor Xinerama
export CGO_LDFLAGS := -O2 -g -L$(STUB_DIR) -Wl,--as-needed

# ---------- Colors ----------
ESC = $(shell printf '\033')
BOLD = $(ESC)[1m
PURPLE = $(ESC)[35m
GREEN = $(ESC)[32m
RED = $(ESC)[31m
GREY = $(ESC)[90m
CYAN = $(ESC)[36m
RESET = $(ESC)[0m

STEP = $(BOLD)$(PURPLE)➜
OK = $(BOLD)$(GREEN)✔
KO = $(BOLD)$(RED)✘

help: logo
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "help" "show this help"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "install" "download go into $(GOINFRE) + dependencies (fyne, ...)"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "build" "compile server, cli and gui into $(BIN_DIR)/"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "run-server" "start the server on port $(PORT)"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "run-client" "start the cli client ($(HOST):$(PORT))"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "run-client-gui" "start the gui client"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "demo" "start server in background + gui"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "lint" "check formatting (gofmt) and code (go vet)"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "clean" "remove $(BIN_DIR)/"
	@printf "  $(CYAN)%-16s$(RESET) %s\n" "fclean" "clean + remove go build cache"

logo:
	@printf "$(BOLD)$(PURPLE)%s\n" '  _____  _    ____  '
	@printf "%s\n" ' |_   _|/ \  |  _ \ '
	@printf "%s\n" '   | | / _ \ | |_) |'
	@printf "%s\n" '   | |/ ___ \|  __/ '
	@printf "%s$(RESET)\n" '   |_/_/   \_\_|    '
	@printf "$(GREY)   The Answer Protocol$(RESET)\n\n"

install:
	@if [ ! -x "$(GO_HOME)/bin/go" ]; then \
		echo "$(STEP) Downloading Go $(GO_VERSION) into $(GOINFRE)$(RESET) $(GREY)($(GO_OS)-$(GO_ARCH))$(RESET)"; \
		mkdir -p "$(GOINFRE)" && curl -fsSL "$(GO_URL)" | tar -xz -C "$(GOINFRE)" \
			|| { echo "$(KO) Go download failed$(RESET)"; rm -rf "$(GO_HOME)"; exit 1; }; \
	else \
		echo "$(OK) Go already in $(GO_HOME)$(RESET)"; \
	fi
	@echo "$(STEP) Installing dependencies$(RESET) $(GREY)($$(go version))$(RESET)"
	@go mod download && echo "$(OK) Install done !$(RESET)" || (echo "$(KO) Install failed$(RESET)"; exit 1)

stub-libs:
	@mkdir -p $(STUB_DIR)
	@for lib in $(X11_LIBS); do \
		if ! echo 'int main(void){return 0;}' | gcc -x c - -o /dev/null -l$$lib 2>/dev/null \
			&& [ ! -e $(STUB_DIR)/lib$$lib.so ]; then \
			printf '' | gcc -shared -x c - -o $(STUB_DIR)/lib$$lib.so \
				&& echo "$(GREY)(missing lib$$lib.so: stub created in $(STUB_DIR))$(RESET)"; \
		fi; \
	done

build: logo stub-libs
	@start=$$(date +%s); \
	echo "$(GREY)(first GUI build compiles GLFW with cgo: can take a few minutes)$(RESET)"; \
	for p in server:$(SERVER_DIR) cli:$(CLI_DIR) gui:$(GUI_DIR); do \
		name=$${p%%:*}; dir=$${p#*:}; \
		echo "$(STEP) Building $$name$(RESET) $(GREY)($$dir)$(RESET)"; \
		go build $(GO_TAGS) -o $(BIN_DIR)/tap-$$name $$dir || { echo "$(KO) Build of $$name failed$(RESET)"; exit 1; }; \
	done; \
	end=$$(date +%s); \
	echo "$(OK) Build done in $$((end - start))s !$(RESET) $(GREY)-> $(BIN_DIR)/$(RESET)"

run-server:
	@echo "$(STEP) Running server ... $(ARGS)$(RESET)"
	@go run $(SERVER_DIR) $(ARGS)

run-client:
	@echo "$(STEP) Running cli client on $(HOST):$(PORT) ... $(ARGS)$(RESET)"
	@go run $(CLI_DIR) -host $(HOST) -port $(PORT) $(ARGS)

run-client-gui: stub-libs
	@echo "$(STEP) Running gui client ... $(ARGS)$(RESET)"
	@go run $(GO_TAGS) $(GUI_DIR) $(ARGS)

lint:
	@echo "$(STEP) running gofmt ...$(RESET)"; out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then echo "$(RED)  not formatted:$(RESET)"; echo "$$out" | sed 's/^/    /'; f=1; else f=0; fi; \
	echo "$(STEP) running go vet ...$(RESET)"; go vet $(GO_TAGS) ./...; v=$$?; \
	if [ $$f -eq 0 ] && [ $$v -eq 0 ]; then echo "$(OK) Lint OK !$(RESET)"; \
	else echo "$(KO) Lint failed$(RESET) $(GREY)(fix with: gofmt -w .)$(RESET)"; exit 1; fi

clean:
	@rm -rf $(BIN_DIR)
	@echo "$(OK) Cleaned !$(RESET)"

fclean: clean
	@go clean -cache
	@echo "$(OK) Go cache cleaned !$(RESET)"

demo: build
	@echo "$(STEP) Starting server in background ...$(RESET)"
	@./$(BIN_DIR)/tap-server & pid=$$!; \
	trap "kill $$pid 2>/dev/null; echo '$(OK) Server stopped$(RESET)'" EXIT INT; \
	sleep 1; \
	echo "$(STEP) Opening gui ...$(RESET)"; \
	./$(BIN_DIR)/tap-gui

.PHONY: help logo install stub-libs build run-server run-client run-client-gui lint clean fclean demo
PROJECT_NAME := webchecker
GO := go
GOBUILD := $(GO) build
GOCLEAN := $(GO) clean

CMD_DIR := cmd/$(PROJECT_NAME)
MAIN_FILE := $(CMD_DIR)/main.go

OUTPUT_DIR := bin
OUTPUT_FILE := $(OUTPUT_DIR)/$(PROJECT_NAME).exe
CORES := 8

all: build

build: $(MAIN_FILE) $(OUTPUT_DIR)
	$(GOBUILD) -o $(OUTPUT_FILE) -p $(CORES) $(MAIN_FILE)

# Release版本编译选项
release: $(MAIN_FILE) $(OUTPUT_DIR)
	$(GOBUILD) -o $(OUTPUT_FILE) -p $(CORES) -ldflags "-s -w" $(MAIN_FILE)

$(OUTPUT_DIR):
	mkdir $(OUTPUT_DIR)

clean:
	$(GOCLEAN)
	rmdir /s /q $(OUTPUT_DIR)

run: build
	$(OUTPUT_FILE)

.PHONY: all build release clean run
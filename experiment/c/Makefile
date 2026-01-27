# Neuro-symbolic validator - C port
# Experimental implementation

CC = gcc
CFLAGS = -Wall -Wextra -std=c11 -g -I include -I deps/cjson
LDFLAGS = -lm

# Directories
SRC_DIR = src
INC_DIR = include
OBJ_DIR = obj
BIN_DIR = bin
TEST_DIR = tests
DEPS_DIR = deps

# Source files
SRCS = $(wildcard $(SRC_DIR)/*.c)
OBJS = $(SRCS:$(SRC_DIR)/%.c=$(OBJ_DIR)/%.o)

# cJSON (embedded dependency)
CJSON_SRC = $(DEPS_DIR)/cjson/cJSON.c
CJSON_OBJ = $(OBJ_DIR)/cJSON.o

# Test files
TEST_SRCS = $(wildcard $(TEST_DIR)/*.c)
TEST_BINS = $(TEST_SRCS:$(TEST_DIR)/%.c=$(BIN_DIR)/%)

# Library
LIB = $(BIN_DIR)/libneuro.a

.PHONY: all clean test dirs deps

all: dirs deps $(LIB)

dirs:
	@mkdir -p $(OBJ_DIR) $(BIN_DIR)

deps:
	@if [ ! -f $(CJSON_SRC) ]; then \
		mkdir -p $(DEPS_DIR)/cjson && \
		echo "Downloading cJSON..." && \
		curl -sL https://raw.githubusercontent.com/DaveGamble/cJSON/master/cJSON.c -o $(CJSON_SRC) && \
		curl -sL https://raw.githubusercontent.com/DaveGamble/cJSON/master/cJSON.h -o $(DEPS_DIR)/cjson/cJSON.h; \
	fi

$(LIB): $(OBJS) $(CJSON_OBJ)
	ar rcs $@ $^

$(OBJ_DIR)/%.o: $(SRC_DIR)/%.c
	$(CC) $(CFLAGS) -c $< -o $@

$(OBJ_DIR)/cJSON.o: $(CJSON_SRC)
	$(CC) $(CFLAGS) -c $< -o $@

# Tests
test: $(LIB) $(TEST_BINS)
	@for test in $(TEST_BINS); do \
		echo "Running $$test..."; \
		$$test || exit 1; \
	done
	@echo "All tests passed!"

$(BIN_DIR)/%: $(TEST_DIR)/%.c $(LIB)
	$(CC) $(CFLAGS) $< -L$(BIN_DIR) -lneuro $(LDFLAGS) -o $@

clean:
	rm -rf $(OBJ_DIR) $(BIN_DIR)

# Show structure
info:
	@echo "Sources: $(SRCS)"
	@echo "Objects: $(OBJS)"
	@echo "Library: $(LIB)"

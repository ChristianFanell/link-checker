# For protobufs. Upcoming job.

PROTO_SRC_DIR := protos

OUT_DIR := gen/go

PROTO_FILES := $(shell find $(PROTO_SRC_DIR) -name "*.proto")

PROTOC := protoc

.PHONY: gen-proto
gen-proto:
	@echo "Generating Go code from .proto files..."
	
	# Run protoc
	# -I tells it where to look for imports
	# --go_out tells it where to put the Go files
	# --go_opt=paths=source_relative tells it to use a simple file structure
	$(PROTOC) -I=$(PROTO_SRC_DIR) \
		--go_out=$(OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_FILES)
	
	@echo "Done."
# 本项目由 brick new 生成：这里只有业务代码。
# 基础库（xdao / xhttp / xresp / xerr / xgen ...）是已发布的 Go module，
# 各服务的 go.mod 里 require 它们，不复制源码。
#
# 自动发现所有模块：new-api.sh 建完服务之后不用回来改这里。
MODULES := $(shell find . -name go.mod -not -path './.git/*' \
	| sed -e 's|/go.mod$$||' -e 's|^\./||' | sort)

# 需要 brick CLI 才有的能力（gen）
BRICK ?= brick

.PHONY: help all build vet fmt tidy test gen clean

help:
	@echo "make all      # 所有模块 build + vet"
	@echo "make build    # 逐个模块 go build ./..."
	@echo "make vet      # 逐个模块 go vet ./..."
	@echo "make fmt      # gofmt -w 全仓 .go"
	@echo "make tidy     # 逐个模块 go mod tidy（拉 brick pkg 依赖）"
	@echo "make test     # 逐个模块 go test"
	@echo "make gen      # 扫描各服务 internal/model，生成 query / dao / repo / svc"

all: build vet

build:
	@set -e; for d in $(MODULES); do printf "build %-24s" $$d; ( cd $$d && go build ./... ) && echo " ok"; done

vet:
	@set -e; for d in $(MODULES); do printf "vet   %-24s" $$d; ( cd $$d && go vet ./... ) && echo " ok"; done

fmt:
	@gofmt -w $$(find . -name '*.go' -not -path './.git/*')
	@echo "gofmt done"

tidy:
	@set -e; for d in $(MODULES); do printf "tidy  %-24s" $$d; ( cd $$d && GOWORK=off go mod tidy ) && echo " ok"; done

test:
	@set -e; for d in $(MODULES); do ( cd $$d && go test ./... ); done

gen:
	@command -v $(BRICK) >/dev/null 2>&1 || { \
		echo "缺少 brick CLI，先装：go install github.com/291700351/brick-go/cmd/brick@latest"; exit 1; }
	@$(BRICK) gen

clean:
	@rm -rf bin apps/*/*/bin

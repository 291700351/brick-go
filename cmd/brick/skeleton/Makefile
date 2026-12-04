# 本项目由 brick new 生成：这里只有业务代码。
# 基础库（xdao / xhttp / xresp / xerr ...）是已发布的 Go module，
# 各服务的 go.mod 里 require 它们，不复制源码。
#
# 没有代码生成：api/rpc 用 goctl + template/，repo/dao 手写（xdao.DB(ctx)）。
#
# 自动发现所有模块：new-api.sh 建完服务之后不用回来改这里。
MODULES := $(shell find . -name go.mod -not -path './.git/*' \
	| sed -e 's|/go.mod$$||' -e 's|^\./||' | sort)

# ---- lint ---------------------------------------------------------------------
# 不要直接信任 PATH 里的 staticcheck：老版本（用 go1.22 编的）读不了新工具链的导出数据，
# 会刷一屏 "unsupported version: 5" / "Staticcheck was built with go1.22.6"。
# 这里固定版本、装到项目 bin/ 下，并用 go.work 声明的 toolchain 编译，第一次 make lint 自动装。
# 想换版本：改 STATICCHECK_VERSION 后先 rm bin/staticcheck（文件存在就不会重装）。
STATICCHECK_VERSION ?= v0.8.2
LOCALBIN            ?= $(CURDIR)/bin
STATICCHECK         ?= $(LOCALBIN)/staticcheck
GO_TOOLCHAIN        ?= go$(shell awk '/^go /{print $$2; exit}' go.work 2>/dev/null)
LINT_GOTOOLCHAIN    ?= $(if $(GO_TOOLCHAIN),GOTOOLCHAIN=$(GO_TOOLCHAIN),)

$(STATICCHECK):
	@mkdir -p $(LOCALBIN)
	@printf "install staticcheck %s (%s)\n" "$(STATICCHECK_VERSION)" "$(if $(GO_TOOLCHAIN),$(GO_TOOLCHAIN),local toolchain)"
	@$(LINT_GOTOOLCHAIN) GOBIN=$(LOCALBIN) go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)

.PHONY: help all build vet lint fmt tidy test clean

help:
	@echo "make all      # 所有模块 build + vet"
	@echo "make build    # 逐个模块 go build ./..."
	@echo "make vet      # 逐个模块 go vet ./..."
	@echo "make lint     # 逐个模块 staticcheck（首次自动装到 bin/）"
	@echo "make fmt      # gofmt -w 全仓 .go"
	@echo "make tidy     # 逐个模块 go mod tidy（拉 brick pkg 依赖）"
	@echo "make test     # 逐个模块 go test"

all: build vet

build:
	@set -e; for d in $(MODULES); do printf "build %-24s" $$d; ( cd $$d && go build ./... ) && echo " ok"; done

vet:
	@set -e; for d in $(MODULES); do printf "vet   %-24s" $$d; ( cd $$d && go vet ./... ) && echo " ok"; done

lint: $(STATICCHECK)
	@set -e; for d in $(MODULES); do printf "lint  %-18s" $$d; ( cd $$d && $(STATICCHECK) ./... ) && echo " ok"; done

fmt:
	@gofmt -w $$(find . -name '*.go' -not -path './.git/*')
	@echo "gofmt done"

tidy:
	@set -e; for d in $(MODULES); do printf "tidy  %-24s" $$d; ( cd $$d && GOWORK=off go mod tidy ) && echo " ok"; done

test:
	@set -e; for d in $(MODULES); do ( cd $$d && go test ./... ); done

clean:
	@rm -rf bin apps/*/*/bin

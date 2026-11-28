# 自动发现所有模块：新建服务之后不用再来改这一行
MODULES := $(shell find . -name go.mod -not -path './.git/*' -not -path './goctl/*' \
	| xargs -n1 dirname | sed 's|^\./||' | sort)

.PHONY: help all build vet fmt tidy test gen example clean

help:
	@echo "make all      # 所有模块 build + vet"
	@echo "make build    # 逐个模块 go build ./..."
	@echo "make vet      # 逐个模块 go vet ./..."
	@echo "make fmt      # gofmt -w 全仓 .go"
	@echo "make tidy     # 逐个模块 go mod tidy"
	@echo "make gen      # 仓库根 tools/gen：扫描各服务 model，生成 dao / repo / svc"
	@echo "make example  # 起 apps/user/api（需 MySQL）"
	@echo "make release m=pkg/xerr v=v0.1.1   # 打子模块 tag"

all: build vet

build:
	@set -e; for d in $(MODULES); do printf "build %-18s" $$d; ( cd $$d && go build ./... ) && echo " ok"; done

vet:
	@set -e; for d in $(MODULES); do printf "vet   %-18s" $$d; ( cd $$d && go vet ./... ) && echo " ok"; done

fmt:
	@gofmt -w $$(find . -name '*.go' -not -path './.git/*')
	@echo "gofmt done"

tidy:
	@set -e; for d in $(MODULES); do printf "tidy  %-18s" $$d; ( cd $$d && go mod tidy ) && echo " ok"; done

test:
	@set -e; for d in $(MODULES); do ( cd $$d && go test ./... ); done

gen:
	go run ./tools/gen

example:
	cd apps/user/api && go run . -f etc/user-api.yaml

clean:
	@rm -rf apps/user/api/bin

release:
	./script/release.sh $(m) $(v)

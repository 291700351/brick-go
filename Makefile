# 自动发现所有模块：新建服务之后不用再来改这一行
MODULES := $(shell find . -name go.mod -not -path './.git/*' \
	| sed -e 's|/go.mod$$||' -e 's|^\./||' | sort)

.PHONY: help all build vet lint fmt tidy test example cli clean

help:
	@echo "make all      # 所有模块 build + vet"
	@echo "make build    # 逐个模块 go build ./..."
	@echo "make vet      # 逐个模块 go vet ./..."
	@echo "make lint     # 逐个模块 staticcheck（没装会提示安装命令）"
	@echo "make fmt      # gofmt -w 全仓 .go"
	@echo "make tidy     # 逐个模块 go mod tidy"
	@echo "make example  # 起 apps/user/api（需 MySQL）"
	@echo "make cli      # 构建 cmd/brick（脚手架 CLI）到 bin/brick"
	@echo "make release m=pkg/xerr v=v0.1.1   # 打子模块 tag"

all: build vet

build:
	@set -e; for d in $(MODULES); do printf "build %-18s" $$d; ( cd $$d && go build ./... ) && echo " ok"; done

lint:
	@command -v staticcheck >/dev/null 2>&1 || { \
		echo "缺少 staticcheck，先装：go install honnef.co/go/tools/cmd/staticcheck@latest"; exit 1; }
	@set -e; for d in $(MODULES); do printf "lint  %-18s" $$d; ( cd $$d && staticcheck ./... ) && echo " ok"; done

vet:
	@set -e; for d in $(MODULES); do printf "vet   %-18s" $$d; ( cd $$d && go vet ./... ) && echo " ok"; done

fmt:
	@gofmt -w $$(find . -name '*.go' -not -path './.git/*')
	@echo "gofmt done"

# go mod tidy 只认当前模块，不看 go.work：对 apps 跑会把它 import 的 pkg/* 当成公网模块去解析
# （报 "could not read Username for github.com"）。apps 的依赖由 workspace 提供，跳过即可。
tidy:
	@set -e; for d in $(MODULES); do case "$$d" in apps/*) continue;; esac; \
		printf "tidy  %-18s" $$d; ( cd $$d && go mod tidy ) && echo " ok"; done
	@echo "apps/* 跳过：go mod tidy 不支持 workspace，无谓地去公网找 pkg/*"

test:
	@set -e; for d in $(MODULES); do ( cd $$d && go test ./... ); done


example:
	cd apps/user/api && go run . -f etc/user-api.yaml

cli:
	@cd cmd/brick && go build -o ../../bin/brick .
	@echo "built bin/brick: brick new ~/Projects/myapp github.com/you/myapp"

clean:
	@rm -rf apps/user/api/bin

# 统一版本发布：所有 pkg/* 与 cmd/brick 打同一个 tag
#   make release v=v0.2.0                 # 本机打 tag
#   make release v=v0.2.0 ARGS="--reset --push"
release:
	./script/release.sh $(v) $(ARGS)

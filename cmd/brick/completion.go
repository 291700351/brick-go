// brick 的命令清单与 shell 补全脚本。手写 parser 没有 cobra 的自动补全，
// 所以这里用一份命令/参数表同时驱动 usage 与 bash/zsh/fish 补全。
package main

import (
	"fmt"
	"sort"
	"strings"
)

type command struct {
	name  string
	desc  string
	flags []string
}

var commands = []command{
	{name: "new", desc: "建新项目（骨架 + 模板）", flags: []string{"--git", "-g", "--force", "-f"}},
	{name: "api", desc: "建 api 服务并跑 goctl api go", flags: []string{"--api", "--root", "--force", "--no-tidy", "--template"}},
	{name: "rpc", desc: "建 contract + rpc 并跑 goctl rpc protoc", flags: []string{"--proto", "--root", "--force", "--no-tidy", "--template"}},
	{name: "gen", desc: "生成 query/dao/repo/svc", flags: []string{"-root", "-dir"}},
	{name: "deps", desc: "钉住 pkg 版本并 tidy", flags: []string{"-root"}},
	{name: "completion", desc: "输出 shell 补全脚本", flags: []string{}},
	{name: "version", desc: "打印版本号", flags: []string{}},
	{name: "help", desc: "打印帮助", flags: []string{}},
}

func runCompletion(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("用法: brick completion bash|zsh|fish")
	}
	switch args[0] {
	case "bash":
		fmt.Print(bashCompletion())
	case "zsh":
		fmt.Print(zshCompletion())
	case "fish":
		fmt.Print(fishCompletion())
	default:
		return fmt.Errorf("不支持的 shell: %s（可选 bash|zsh|fish）", args[0])
	}
	return nil
}

func allWords() []string {
	words := make([]string, 0, 16)
	for _, c := range commands {
		words = append(words, c.name)
	}
	// 补全只列子命令和第一层参数；子命令自己的参数由各自的 -h 说明。
	var flags []string
	for _, c := range commands {
		flags = append(flags, c.flags...)
	}
	sort.Strings(flags)
	flags = dedupe(flags)
	return append(words, flags...)
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func bashCompletion() string {
	words := strings.Join(allWords(), " ")
	return fmt.Sprintf(`# brick bash 补全：source <(brick completion bash)
_brick() {
    local cur prev
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    if [ "$COMP_CWORD" -eq 1 ]; then
        COMPREPLY=( $(compgen -W "%s" -- "$cur") )
        return 0
    fi
    case "$prev" in
        --api|--proto|--template)
            COMPREPLY=( $(compgen -f -- "$cur") )
            return 0 ;;
        --root|-root|-dir)
            COMPREPLY=( $(compgen -d -- "$cur") )
            return 0 ;;
    esac
    COMPREPLY=( $(compgen -W "%s" -- "$cur") )
}
complete -F _brick brick
`, strings.Join(subcommandNames(), " "), words)
}

func zshCompletion() string {
	words := strings.Join(allWords(), " ")
	return fmt.Sprintf(`#compdef brick
# brick zsh 补全：brick completion zsh > "${fpath[1]}/_brick"
_brick() {
    local -a cmds
    cmds=(%s)
    if (( CURRENT == 2 )); then
        _describe 'command' cmds
        return
    fi
    compadd -- %s
}
_brick "$@"
`, strings.Join(quoteAll(subcommandNames()), " "), words)
}

func fishCompletion() string {
	var b strings.Builder
	b.WriteString("# brick fish 补全：brick completion fish > ~/.config/fish/completions/brick.fish\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "complete -c brick -f -n '__fish_use_subcommand' -a %q -d %q\n", c.name, c.desc)
	}
	return b.String()
}

func subcommandNames() []string {
	out := make([]string, 0, len(commands))
	for _, c := range commands {
		out = append(out, c.name)
	}
	return out
}

func quoteAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = "'" + s + "'"
	}
	return out
}

// shellInitHint 在 usage 末尾提示怎么装补全。
func shellInitHint() string {
	return `shell 补全:
  bash:  source <(brick completion bash)          # 或写进 ~/.bashrc
  zsh:   brick completion zsh > "${fpath[1]}/_brick"
  fish:  brick completion fish > ~/.config/fish/completions/brick.fish
`
}

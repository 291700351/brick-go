package main

import (
	"strings"
	"testing"
)

func TestAllWords_HasSubcommands(t *testing.T) {
	words := strings.Join(allWords(), " ")
	for _, want := range []string{"new", "gen", "deps", "completion", "-root", "-dir", "--git"} {
		if !strings.Contains(words, want) {
			t.Errorf("补全候选缺 %q: %s", want, words)
		}
	}
}

func TestCompletionScripts(t *testing.T) {
	for name, script := range map[string]string{
		"bash": bashCompletion(),
		"zsh":  zshCompletion(),
		"fish": fishCompletion(),
	} {
		if !strings.Contains(script, "brick") {
			t.Errorf("%s 脚本没提到 brick", name)
		}
		if !strings.Contains(script, "gen") || !strings.Contains(script, "deps") {
			t.Errorf("%s 脚本漏了子命令", name)
		}
	}
}

func TestRunCompletion_BadShell(t *testing.T) {
	if err := runCompletion([]string{"tcsh"}); err == nil {
		t.Fatal("不支持的 shell 应该报错")
	}
	if err := runCompletion(nil); err == nil {
		t.Fatal("不带参数应该报错")
	}
}

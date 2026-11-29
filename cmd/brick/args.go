// Go 的 flag 包遇到第一个位置参数就停止解析，`brick api user --test` 这种写法会被
// 当成两个位置参数。这里先把"带值的 flag + 值"挪到前面，位置参数放最后。
package main

// reorderFlags 把 args 重排成 [flags..., positionals...]。
// valueFlags 里列出的 flag 需要后面跟一个值（值是下一个 token，允许为空则写在 = 后）。
func reorderFlags(args []string, valueFlags map[string]bool) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "" {
			pos = append(pos, a)
			continue
		}
		if a[0] != '-' {
			pos = append(pos, a)
			continue
		}
		name := a
		if j := indexByte(a, '='); j >= 0 {
			name = a[:j]
		}
		flags = append(flags, a)
		if valueFlags[name] && !containsByte(a, '=') && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return append(flags, pos...)
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func containsByte(s string, b byte) bool { return indexByte(s, b) >= 0 }

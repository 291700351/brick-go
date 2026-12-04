package main

import (
	"fmt"
	"os"
)

// CLI 的所有面向人的输出都走这几个函数，别在业务逻辑里直接 fmt.Fprint*。
//
// 两个原因：
//  1. 写失败的 error 没法补救（终端被关、管道提前退出），但直接忽略返回值会触发
//     IDE / errcheck 的 "unhandled error" 告警——一百多条全在 fmt 上，淹掉真问题。
//     这里显式 `_, _ =` 吞掉，意图明确，告警也干净。
//  2. stdout 留给"可以被管道消费的正式输出"（version / completion / deps 的进度），
//     stderr 走进度与警告，`brick deps > log` 时人看到的提示不会被吞掉。
func infof(format string, a ...any) { _, _ = fmt.Fprintf(os.Stderr, format, a...) }

func infoln(a ...any) { _, _ = fmt.Fprintln(os.Stderr, a...) }

func infoRaw(s string) { _, _ = fmt.Fprint(os.Stderr, s) }

func outf(format string, a ...any) { _, _ = fmt.Fprintf(os.Stdout, format, a...) }

func outln(a ...any) { _, _ = fmt.Fprintln(os.Stdout, a...) }

func outRaw(s string) { _, _ = fmt.Fprint(os.Stdout, s) }

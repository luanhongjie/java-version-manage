package main

import (
	"os"

	"java-version-manage/cmd"
	"java-version-manage/internal/log"
)

func main() {
	// 检查是否有 --quiet 参数
	quiet := false
	for _, arg := range os.Args[1:] {
		if arg == "--quiet" || arg == "-q" {
			quiet = true
			break
		}
	}

	if err := log.Init(quiet); err != nil {
		panic(err)
	}
	defer log.Shutdown()

	cmd.Execute()
}

//go:build wasip1

package main

import plugin "github.com/InterstormPRO/plugin-sdk-go"

func init() {
	plugin.Run(&timeLoggingPlugin{})
}

func main() {}

// SeparateProcessGroup() exists so that Ctrl-C in your terminal doesn't also hit ffmpeg.
// Does the ffmpeg process end up in its own process group?
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"syscall"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

func build() *ffmpeg.Stream {
	return ffmpeg.Input("testsrc2=duration=1", ffmpeg.KwArgs{"f": "lavfi"}).
		Output("-", ffmpeg.KwArgs{"f": "null"})
}

// report starts cmd and says whether it landed in a process group of its own.
func report(label string, cmd *exec.Cmd) {
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	child, _ := syscall.Getpgid(cmd.Process.Pid)
	us, _ := syscall.Getpgid(os.Getpid())
	fmt.Printf("%-34s own process group: %v\n", label, child != us)
	_ = cmd.Wait()
}

func main() {
	ffmpeg.LogCompiledCommand = false

	viaOption := build().Compile(ffmpeg.SeparateProcessGroup())
	fmt.Println("SysProcAttr after the option:     ", viaOption.SysProcAttr)
	report("Compile(SeparateProcessGroup())", viaOption)

	byHand := build().Compile()
	byHand.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	report("Setpgid set by hand", byHand)
}

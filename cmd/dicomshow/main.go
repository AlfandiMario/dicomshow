package main

import (
	"flag"
	"fmt"
	"os"

	"dicomshow/internal/dump"
	"dicomshow/internal/parse"
	"dicomshow/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	noColor := flag.Bool("no-color", false, "disable colorized output")
	raw := flag.Bool("raw", false, "print raw dcmdump output and exit")
	flag.Parse()

	if flag.NArg() != 1 {
		fail("usage: dicomshow [--no-color] [--raw] <path-to-dicom-file>")
	}
	filePath := flag.Arg(0)
	if err := dump.ValidateFile(filePath); err != nil {
		fail(err.Error())
	}

	bin, err := dump.FindDCMDump()
	if err != nil {
		fail(err.Error())
	}
	res, err := dump.Run(bin, filePath)
	if err != nil {
		if res.Stderr != "" {
			fail(fmt.Sprintf("%v\n%s", err, res.Stderr))
		}
		fail(err.Error())
	}
	if *raw {
		fmt.Print(res.Stdout)
		return
	}

	rows, summary := parse.Dump(res.Stdout, filePath)
	p := tea.NewProgram(ui.New(rows, summary, *noColor), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fail(err.Error())
	}
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "dicomshow:", msg)
	os.Exit(1)
}

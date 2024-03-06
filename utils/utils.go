package utils

import (
	"bufio"
	"io"
	"os"
	"strings"
)

func ReadAndPop(filename string, split string) string {
	f, err := os.OpenFile(filename, os.O_RDWR, 0)
	ExitOnError(err)
	defer f.Close()

	r := bufio.NewReader(f)

	done := false
	var bdContent, bdRest strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			ExitOnError(err)
		}
		if !done {
			if strings.TrimSpace(line) == split {
				done = true
			} else {
				bdContent.WriteString(line)
			}
		} else {
			bdRest.WriteString(line)
		}
	}

	content := bdContent.String()
	rest := bdRest.String()

	Must(f.Seek(0, 0))
	Must(f.WriteString(rest))
	Must0(f.Truncate(int64(len(rest))))

	return content
}

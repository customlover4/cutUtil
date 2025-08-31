package datareader

import (
	"bufio"
	"errors"
	"os"
)

var (
	ErrNotFindFile        = errors.New("can't find file via this path")
	ErrWrongColumnForSort = errors.New("wrong column for sort")
)

func GetScanner(filePath string) (*bufio.Scanner, error) {
	var sc *bufio.Scanner

	if filePath != "-" {
		f, err := os.Open(filePath)
		if err != nil {
			return nil, ErrNotFindFile
		}

		sc = bufio.NewScanner(f)
	} else {
		sc = bufio.NewScanner(os.Stdin)
	}

	return sc, nil
}

func ParseLogs(sc *bufio.Scanner) ([]string, error) {
	logs := make([]string, 0, 50)

	for sc.Scan() {
		logs = append(logs, sc.Text())
	}

	return logs, nil
}

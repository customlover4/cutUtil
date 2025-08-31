package main

import (
	datareader "cutUtil/dataReader"
	"cutUtil/process"
	"fmt"
	"os"
	"sort"

	"github.com/spf13/pflag"
)

var (
	filePathFlag  = pflag.StringP("file", "F", "-", "path to file with data")
	fieldsFlag    = pflag.StringP("fields", "f", "-", "fields to output")
	delimeterFlag = pflag.StringP("delimeter", "d", "\t", "delimeter for cut strings")
	separatedFlag = pflag.BoolP("separated", "s", false, "if set, we will ignore strings without delim")
)

func main() {
	pflag.Parse()

	sc, err := datareader.GetScanner(*filePathFlag)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	data, err := datareader.ParseLogs(sc)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fields, err := process.ParseFieldsFlag(*fieldsFlag)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	// sort need for correct output strings, in correct order
	sort.Slice(fields, func(i, j int) bool {
		return fields[i] < fields[j]
	})

	for _, l := range process.ProcessData(data, fields, *delimeterFlag, *separatedFlag) {
		fmt.Println(l)
	}
}
